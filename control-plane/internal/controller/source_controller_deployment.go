package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime"
	protoconfig "unibo-dslab-projects.github.io/dsddt/proto"

	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
)

func (r *SourceReconciler) reconcileDeployment(ctx context.Context, req controllerruntime.Request, log logr.Logger, source dsddtv1.Source) (controllerruntime.Result, error) {
	desired := deploymentForSource(&source)

	if err := controllerruntime.SetControllerReference(&source, desired, r.Scheme); err != nil {
		log.Error(err, "Failed to set owner reference on Deployment")
		return controllerruntime.Result{}, err
	}

	if err := upsertDeployment(ctx, r.Client, desired); err != nil {
		log.Error(err, "Failed to upsert Deployment", "deployment", desired.Name)
		return controllerruntime.Result{}, err
	}

	// Re-fetch to get current status
	var current appsv1.Deployment
	if err := r.Get(ctx, types.NamespacedName{Name: desired.Name, Namespace: desired.Namespace}, &current); err != nil {
		log.Error(err, "Failed to re-fetch Deployment")
		return controllerruntime.Result{}, err
	}

	// If deployment is available, mark Source as ready
	available := false
	for _, cond := range current.Status.Conditions {
		if cond.Type == appsv1.DeploymentAvailable && cond.Status == v1.ConditionTrue {
			available = true
			break
		}
	}
	if available {
		meta.SetStatusCondition(&source.Status.Conditions, metav1.Condition{
			Type:    typeAvailable,
			Status:  metav1.ConditionTrue,
			Reason:  "Ready",
			Message: "Deployment is available",
		})
		// ensure progressing condition is false/complete
		meta.SetStatusCondition(&source.Status.Conditions, metav1.Condition{
			Type:    typeProgressing,
			Status:  metav1.ConditionFalse,
			Reason:  "Ready",
			Message: "Reconciliation completed",
		})
		if err := r.Status().Update(ctx, &source); err != nil {
			log.Error(err, "Failed to update Source status to ready")
			return controllerruntime.Result{}, err
		}
	} else {
		// keep progressing
		meta.SetStatusCondition(&source.Status.Conditions, metav1.Condition{
			Type:    typeProgressing,
			Status:  metav1.ConditionTrue,
			Reason:  "Reconciling",
			Message: "Waiting for Deployment to become available",
		})
		if err := r.Status().Update(ctx, &source); err != nil {
			log.Error(err, "Failed to update Source status waiting for availability")
			return controllerruntime.Result{}, err
		}
		// requeue to check later
		return controllerruntime.Result{RequeueAfter: time.Duration(10 * float64(time.Second))}, nil
	}

	return controllerruntime.Result{}, nil
}

// deploymentForSource builds a Deployment object for a Source.
// Makes reasonable defaults: 1 replica, container image from Source.Spec.Image or "busybox".
func deploymentForSource(src *dsddtv1.Source) *appsv1.Deployment {
	labels := map[string]string{
		"app":    "source",
		"source": src.Name,
	}
	replicas := int32(1)
	image := "busybox:1.36"

	config := protoconfig.SourceConfiguration_builder{}
	config.Host = &src.Spec.ConnectionOptions.Host
	config.Username = src.Spec.ConnectionOptions.Username.Value
	config.Password = src.Spec.ConnectionOptions.Password.Value
	config.Properties = mapSourceConfiguration(src)
	config.ParsingStrategy = mapParsingStrategy(src.Spec.ParsingStrategy)

	if src.Spec.ConnectionOptions.MqttOptions != nil {
		mqttOptions := protoconfig.MqttConnectionOptions_builder{}
		mqttOptions.Topic = &src.Spec.ConnectionOptions.MqttOptions.Topic
		config.MqttOptions = mqttOptions.Build()
		encodedConfig, _ := SerializeForEnvVar(config.Build())
		return &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      src.Name + "-deployment",
				Namespace: src.Namespace,
				Labels:    labels,
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: ptr.To(replicas),
				Selector: &metav1.LabelSelector{
					MatchLabels: labels,
				},
				Strategy: appsv1.DeploymentStrategy{
					Type: appsv1.RollingUpdateDeploymentStrategyType,
				},
				Template: v1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels: labels,
					},
					Spec: v1.PodSpec{
						Containers: []v1.Container{
							{
								Name:  "source",
								Image: image,
								Env: []v1.EnvVar{{
									Name:  DSDDT_CONFIG_KEY,
									Value: encodedConfig,
								}, {
									Name:  DSDDT_TOPIC_KEY,
									Value: sourceBaseTopic(src),
								}},
							},
						},
					},
				},
			},
		}
	} else if src.Spec.ConnectionOptions.CustomPodSpec != nil {
		encodedConfig, _ := SerializeForEnvVar(config.Build())
		deployment := appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      src.Name + "-deployment",
				Namespace: src.Namespace,
				Labels:    labels,
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: ptr.To(replicas),
				Selector: &metav1.LabelSelector{
					MatchLabels: labels,
				},
				Strategy: appsv1.DeploymentStrategy{
					Type: appsv1.RollingUpdateDeploymentStrategyType,
				},
				Template: *src.Spec.ConnectionOptions.CustomPodSpec,
			},
		}
		for _, c := range deployment.Spec.Template.Spec.Containers {
			c.Env = append(c.Env, v1.EnvVar{
				Name:  DSDDT_CONFIG_KEY,
				Value: encodedConfig,
			}, v1.EnvVar{
				Name:  DSDDT_TOPIC_KEY,
				Value: fmt.Sprintf("%s/%s", src.Namespace, src.UID),
			})
		}
		return &deployment
	}

	return nil
}
