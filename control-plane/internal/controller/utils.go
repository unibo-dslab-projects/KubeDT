package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/client"

	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
)

// conflictError reports an object that already exists under the name a resource needs, but is not
// controlled by that resource.
type conflictError struct {
	kind, name string
}

func (e *conflictError) Error() string {
	return fmt.Sprintf("%s %s already exists and is not managed by this resource", e.kind, e.name)
}

// checkOwnership refuses to take over an existing object: when desired has a controller, the
// existing object must already be controlled by it. Otherwise a resource could overwrite an
// unrelated object that happens to have the same name (e.g. a DigitalTwin named "vernemq"
// rewriting the broker's Service).
func checkOwnership(kind string, desired, existing metav1.Object) error {
	owner := metav1.GetControllerOf(desired)
	if owner == nil {
		return nil
	}
	if current := metav1.GetControllerOf(existing); current == nil || current.UID != owner.UID {
		return &conflictError{kind: kind, name: existing.GetName()}
	}
	return nil
}

// upsertDeployment creates the Deployment if it does not exist, or updates it if it does.
func upsertDeployment(ctx context.Context, c client.Client, desired *appsv1.Deployment) error {
	var existing appsv1.Deployment
	err := c.Get(ctx, types.NamespacedName{Name: desired.Name, Namespace: desired.Namespace}, &existing)
	if apierrors.IsNotFound(err) {
		return c.Create(ctx, desired)
	}
	if err != nil {
		return err
	}
	if err := checkOwnership("Deployment", desired, &existing); err != nil {
		return err
	}
	existing.Spec = desired.Spec
	return c.Update(ctx, &existing)
}

// upsertService creates the Service if it does not exist, or updates it if it does.
func upsertService(ctx context.Context, c client.Client, desired *corev1.Service) error {
	var existing corev1.Service
	err := c.Get(ctx, types.NamespacedName{Name: desired.Name, Namespace: desired.Namespace}, &existing)
	if apierrors.IsNotFound(err) {
		return c.Create(ctx, desired)
	}
	if err != nil {
		return err
	}
	if err := checkOwnership("Service", desired, &existing); err != nil {
		return err
	}
	existing.Spec.Selector = desired.Spec.Selector
	existing.Spec.Ports = desired.Spec.Ports
	return c.Update(ctx, &existing)
}

// upsertCronJob creates the CronJob if it does not exist, or updates it if it does.
func upsertCronJob(ctx context.Context, c client.Client, desired *batchv1.CronJob) error {
	var existing batchv1.CronJob
	err := c.Get(ctx, types.NamespacedName{Name: desired.Name, Namespace: desired.Namespace}, &existing)
	if apierrors.IsNotFound(err) {
		return c.Create(ctx, desired)
	}
	if err != nil {
		return err
	}
	if err := checkOwnership("CronJob", desired, &existing); err != nil {
		return err
	}
	existing.Spec = desired.Spec
	return c.Update(ctx, &existing)
}

// markUnavailable sets the Available condition to false: once a resource has been Available, it
// must not keep reporting it after its workload stops being available or it fails to render.
func markUnavailable(conditions *[]metav1.Condition, reason, message string) {
	meta.SetStatusCondition(conditions, metav1.Condition{
		Type:    typeAvailable,
		Status:  metav1.ConditionFalse,
		Reason:  reason,
		Message: message,
	})
}

// isDeploymentAvailable reports whether the Deployment has the Available condition set to true.
func isDeploymentAvailable(deployment *appsv1.Deployment) bool {
	for _, cond := range deployment.Status.Conditions {
		if cond.Type == appsv1.DeploymentAvailable && cond.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

// digitalTwinPort is the port the digital twin's WebSocket endpoint listens on. It is fixed by the
// data plane (data-plane/digitaltwin/.../Main.kt), so the Service exposes the same port.
const digitalTwinPort = 1234

var nonServiceNameChars = regexp.MustCompile(`[^a-z0-9-]+`)

// serviceNameFor returns the name of the Service of a DigitalTwin: the twin's own name, so that it
// is reachable at <twin>.<ns>.svc, when that is a valid Service name (a DNS-1035 label). DigitalTwin
// names are DNS-1123 subdomains, which may start with a digit or contain dots: those get a valid
// name derived from the twin's, made unique by a hash of it.
func serviceNameFor(dt *kubedtv1.DigitalTwin) string {
	if len(validation.IsDNS1035Label(dt.Name)) == 0 {
		return dt.Name
	}
	sum := sha256.Sum256([]byte(dt.Name))
	hash := hex.EncodeToString(sum[:])[:6]
	name := strings.Trim(nonServiceNameChars.ReplaceAllString(strings.ToLower(dt.Name), "-"), "-")
	if limit := validation.DNS1035LabelMaxLength - len("dt--") - len(hash); len(name) > limit {
		name = strings.TrimRight(name[:limit], "-")
	}
	return "dt-" + name + "-" + hash
}

// serviceForDigitalTwin returns a ClusterIP Service exposing the DT WebSocket endpoint of the
// Deployment named component, named by serviceNameFor.
func serviceForDigitalTwin(dt *kubedtv1.DigitalTwin, component string) *corev1.Service {
	selector := map[string]string{
		"app":       "digitaltwin",
		"component": component,
	}
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      serviceNameFor(dt),
			Namespace: dt.Namespace,
			Labels:    map[string]string{"app": "digitaltwin", "digitaltwin": dt.Name},
		},
		Spec: corev1.ServiceSpec{
			Selector: selector,
			Type:     corev1.ServiceTypeClusterIP,
			Ports: []corev1.ServicePort{{
				Name:       "ws",
				Port:       digitalTwinPort,
				TargetPort: intstr.FromInt(digitalTwinPort),
				Protocol:   corev1.ProtocolTCP,
			}},
		},
	}
}
