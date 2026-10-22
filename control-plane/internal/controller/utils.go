package controller

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
)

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

// serviceForDigitalTwin returns a ClusterIP Service exposing the DT WebSocket endpoint of the
// Deployment named component. The Service is named after the DigitalTwin itself, so the twin is
// reachable at <twin>.<ns>.svc.
func serviceForDigitalTwin(dt *dsddtv1.DigitalTwin, component string) *corev1.Service {
	selector := map[string]string{
		"app":       "digitaltwin",
		"component": component,
	}
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      dt.Name,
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
