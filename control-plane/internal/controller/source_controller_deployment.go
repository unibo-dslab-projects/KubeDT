package controller

import (
	"context"
	"time"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime"
	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
	"unibo-dslab-projects.github.io/kubedt/common"
	"unibo-dslab-projects.github.io/kubedt/common/builder"
)

func (r *SourceReconciler) reconcileDeployment(ctx context.Context, req controllerruntime.Request, log logr.Logger, provider common.ConfigProvider, source kubedtv1.Source) (controllerruntime.Result, error) {
	desired, err := deploymentForSource(provider, &source)
	if err != nil {
		log.Error(err, "Failed to render Source")
		return controllerruntime.Result{}, err
	}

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
	if isDeploymentAvailable(&current) {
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
		markUnavailable(&source.Status.Conditions, "DeploymentUnavailable", "Waiting for Deployment to become available")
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
// Makes reasonable defaults: 1 replica, container image from Source.Spec.Image or the default digital twin image.
func deploymentForSource(provider common.ConfigProvider, src *kubedtv1.Source) (*appsv1.Deployment, error) {
	pod, err := builder.RenderSource(provider, src)
	if err != nil {
		return nil, err
	}
	labels := map[string]string{
		"app":    "source",
		"source": src.Name,
	}
	replicas := int32(1)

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
				Spec: pod,
			},
		},
	}, nil
}
