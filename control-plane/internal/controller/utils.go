package controller

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/client"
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

// isDeploymentAvailable reports whether the Deployment has the Available condition set to true.
func isDeploymentAvailable(deployment *appsv1.Deployment) bool {
	for _, cond := range deployment.Status.Conditions {
		if cond.Type == appsv1.DeploymentAvailable && cond.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

// serviceForDigitalTwin returns a ClusterIP Service exposing the DT WebSocket endpoint.
// The Service name must match the name the benchmark harness uses to reach the DT (bdt-<i>).
func serviceForDigitalTwin(namespace, name string) *corev1.Service {
	labels := map[string]string{
		"app":       "digitaltwin",
		"component": name,
	}
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Selector: labels,
			Type:     corev1.ServiceTypeClusterIP,
			Ports: []corev1.ServicePort{{
				Name:       "ws",
				Port:       1234,
				TargetPort: intstr.FromInt(1234),
				Protocol:   corev1.ProtocolTCP,
			}},
		},
	}
}

// dtServiceName derives the Service name for a DigitalTwin's "digitaltwin" container deployment.
// Mirrors the naming convention in deploymentForDigitalTwin.
func dtServiceName(dtName string) string {
	return fmt.Sprintf("%s-digitaltwin", dtName)
}
