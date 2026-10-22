package controller

import (
	"context"
	"fmt"
	"os"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	verneMQName  = "vernemq"
	verneMQImage = "erlio/vernemq:latest"
	verneMQPort  = 1883

	serviceAccountNamespaceFile = "/var/run/secrets/kubernetes.io/serviceaccount/namespace"
)

// ControllerNamespace returns the namespace the controller is running in, read from the
// service account namespace file. It falls back to "default" when running outside the cluster.
func ControllerNamespace() string {
	if data, err := os.ReadFile(serviceAccountNamespaceFile); err == nil {
		if ns := strings.TrimSpace(string(data)); ns != "" {
			return ns
		}
	}
	return "default"
}

// BrokerAddress returns the in-cluster host:port of the VerneMQ Service in the given namespace.
func BrokerAddress(namespace string) string {
	return fmt.Sprintf("%s.%s.svc.cluster.local:%d", verneMQName, namespace, verneMQPort)
}

// EnsureBroker creates or updates the VerneMQ Deployment and Service in the given namespace.
func EnsureBroker(ctx context.Context, c client.Client, namespace string) error {
	if err := upsertDeployment(ctx, c, verneMQDeployment(namespace)); err != nil {
		return fmt.Errorf("upserting VerneMQ Deployment: %w", err)
	}
	if err := upsertService(ctx, c, verneMQService(namespace)); err != nil {
		return fmt.Errorf("upserting VerneMQ Service: %w", err)
	}
	return nil
}

// verneMQDeployment returns the desired VerneMQ Deployment for the given namespace.
func verneMQDeployment(namespace string) *appsv1.Deployment {
	labels := map[string]string{"app": verneMQName}
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      verneMQName,
			Namespace: namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To(int32(1)),
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  verneMQName,
						Image: verneMQImage,
						Ports: []corev1.ContainerPort{
							{Name: "mqtt", ContainerPort: verneMQPort, Protocol: corev1.ProtocolTCP},
							{Name: "mqtts", ContainerPort: 8883, Protocol: corev1.ProtocolTCP},
						},
						Env: []corev1.EnvVar{
							// Allow anonymous connections; tighten for production.
							{Name: "DOCKER_VERNEMQ_ALLOW_ANONYMOUS", Value: "on"},
							{Name: "DOCKER_VERNEMQ_ACCEPT_EULA", Value: "yes"},
						},
					}},
				},
			},
		},
	}
}

// verneMQService returns the desired ClusterIP Service exposing VerneMQ.
func verneMQService(namespace string) *corev1.Service {
	labels := map[string]string{"app": verneMQName}
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      verneMQName,
			Namespace: namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Selector: labels,
			Type:     corev1.ServiceTypeClusterIP,
			Ports: []corev1.ServicePort{{
				Name:       "mqtt",
				Port:       verneMQPort,
				TargetPort: intstr.FromInt(verneMQPort),
				Protocol:   corev1.ProtocolTCP,
			}},
		},
	}
}
