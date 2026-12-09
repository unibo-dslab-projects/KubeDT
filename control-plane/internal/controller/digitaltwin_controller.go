/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"errors"
	"maps"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
	"unibo-dslab-projects.github.io/kubedt/common/builder"
)

// DigitalTwinReconciler reconciles a DigitalTwin object
type DigitalTwinReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	// BrokerAddress is the host:port of the shared MQTT broker.
	BrokerAddress string
}

// +kubebuilder:rbac:groups=kubedt.unibo-dslab-projects.github.io,resources=digitaltwins,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=kubedt.unibo-dslab-projects.github.io,resources=digitaltwins/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=kubedt.unibo-dslab-projects.github.io,resources=digitaltwins/finalizers,verbs=update
// +kubebuilder:rbac:groups=kubedt.unibo-dslab-projects.github.io,resources=sources,verbs=get;list;watch
// +kubebuilder:rbac:groups=kubedt.unibo-dslab-projects.github.io,resources=templates,verbs=get;list;watch
// +kubebuilder:rbac:groups=kubedt.unibo-dslab-projects.github.io,resources=sources/status,verbs=get
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments/status,verbs=get
// +kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch;create;update;patch;delete

func (r *DigitalTwinReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)
	provider := NewK8sConfigProvider(ctx, r.Client, req.Namespace, r.BrokerAddress)

	digitalTwin, err := provider.GetDigitalTwin(req.Name)
	if err != nil {
		if apierrors.IsNotFound(err) {
			log.Info("DigitalTwin resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get DigitalTwin")
		return ctrl.Result{}, err
	}

	if len(digitalTwin.Status.Conditions) == 0 {
		meta.SetStatusCondition(&digitalTwin.Status.Conditions, metav1.Condition{
			Type:    typeProgressing,
			Status:  metav1.ConditionUnknown,
			Reason:  "Reconciling",
			Message: "Starting reconciliation",
		})
		if err := r.Status().Update(ctx, digitalTwin); err != nil {
			log.Error(err, "Failed to update DigitalTwin status")
			return ctrl.Result{}, err
		}
		if err := r.Get(ctx, req.NamespacedName, digitalTwin); err != nil {
			log.Error(err, "Failed to re-fetch DigitalTwin")
			return ctrl.Result{}, err
		}
	}

	pods, err := builder.RenderDigitalTwin(provider, *digitalTwin)
	if err != nil {
		log.Error(err, "Failed to render DigitalTwin")
		meta.SetStatusCondition(&digitalTwin.Status.Conditions, metav1.Condition{
			Type:    typeDegraded,
			Status:  metav1.ConditionTrue,
			Reason:  "RenderFailed",
			Message: err.Error(),
		})
		markUnavailable(&digitalTwin.Status.Conditions, "RenderFailed", err.Error())
		if err := r.Status().Update(ctx, digitalTwin); err != nil {
			log.Error(err, "Failed to update DigitalTwin status after render failure")
		}
		return ctrl.Result{}, err
	}

	desiredNames := map[string]bool{}
	allAvailable := len(*pods) > 0
	for _, pod := range *pods {
		desired := deploymentForDigitalTwin(digitalTwin, pod)
		desiredNames[desired.Name] = true

		if err := ctrl.SetControllerReference(digitalTwin, desired, r.Scheme); err != nil {
			log.Error(err, "Failed to set owner reference on Deployment")
			return ctrl.Result{}, err
		}
		if err := upsertDeployment(ctx, r.Client, desired); err != nil {
			log.Error(err, "Failed to upsert Deployment", "deployment", desired.Name)
			return r.failOnConflict(ctx, digitalTwin, err)
		}

		var current appsv1.Deployment
		if err := r.Get(ctx, client.ObjectKeyFromObject(desired), &current); err != nil {
			log.Error(err, "Failed to re-fetch Deployment", "deployment", desired.Name)
			return ctrl.Result{}, err
		}
		if !isDeploymentAvailable(&current) {
			allAvailable = false
		}

		// Create a ClusterIP Service for the "digitaltwin" container so the harness
		// can reach its WebSocket endpoint at <twin>.<ns>.svc.cluster.local:1234.
		if len(pod.Spec.Containers) > 0 && pod.Spec.Containers[0].Name == "digitaltwin" {
			svc := serviceForDigitalTwin(digitalTwin, desired.Name)
			if err := ctrl.SetControllerReference(digitalTwin, svc, r.Scheme); err != nil {
				log.Error(err, "Failed to set owner reference on Service")
				return ctrl.Result{}, err
			}
			if err := upsertService(ctx, r.Client, svc); err != nil {
				log.Error(err, "Failed to upsert Service", "service", svc.Name)
				return r.failOnConflict(ctx, digitalTwin, err)
			}
			digitalTwin.Status.ServiceName = svc.Name
		}
	}

	if err := r.deleteStaleServices(ctx, digitalTwin); err != nil {
		log.Error(err, "Failed to delete stale Services")
		return ctrl.Result{}, err
	}

	if err := r.deleteStaleDeployments(ctx, digitalTwin, desiredNames); err != nil {
		log.Error(err, "Failed to delete stale Deployments")
		return ctrl.Result{}, err
	}

	meta.RemoveStatusCondition(&digitalTwin.Status.Conditions, typeDegraded)
	if allAvailable {
		meta.SetStatusCondition(&digitalTwin.Status.Conditions, metav1.Condition{
			Type:    typeAvailable,
			Status:  metav1.ConditionTrue,
			Reason:  "Ready",
			Message: "All Deployments are available",
		})
		meta.SetStatusCondition(&digitalTwin.Status.Conditions, metav1.Condition{
			Type:    typeProgressing,
			Status:  metav1.ConditionFalse,
			Reason:  "Ready",
			Message: "Reconciliation completed",
		})
		if err := r.Status().Update(ctx, digitalTwin); err != nil {
			log.Error(err, "Failed to update DigitalTwin status to ready")
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	meta.SetStatusCondition(&digitalTwin.Status.Conditions, metav1.Condition{
		Type:    typeProgressing,
		Status:  metav1.ConditionTrue,
		Reason:  "Reconciling",
		Message: "Waiting for Deployments to become available",
	})
	markUnavailable(&digitalTwin.Status.Conditions, "DeploymentsUnavailable", "Waiting for Deployments to become available")
	if err := r.Status().Update(ctx, digitalTwin); err != nil {
		log.Error(err, "Failed to update DigitalTwin status waiting for availability")
		return ctrl.Result{}, err
	}
	return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
}

// SetupWithManager sets up the controller with the Manager.
// Besides its own objects, a twin is re-rendered when its Template, a Source it reads from or a
// twin it includes changes (see digitaltwin_dependencies.go). A change to a twin re-renders the
// twins including it, and their status updates in turn the twins including those.
func (r *DigitalTwinReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if err := indexTwinDependencies(context.Background(), mgr.GetFieldIndexer()); err != nil {
		return err
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubedtv1.DigitalTwin{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Watches(&kubedtv1.Template{}, handler.EnqueueRequestsFromMapFunc(twinsBy(mgr.GetClient(), twinTemplateKey))).
		Watches(&kubedtv1.Source{}, handler.EnqueueRequestsFromMapFunc(twinsBy(mgr.GetClient(), twinSourcesKey))).
		Watches(&kubedtv1.DigitalTwin{}, handler.EnqueueRequestsFromMapFunc(twinsBy(mgr.GetClient(), twinIncludesKey))).
		Named("digitaltwin").
		Complete(r)
}

// failOnConflict marks the twin Degraded when one of its objects could not be created because an
// unrelated object already has its name: the user has to rename or remove one of them. The error
// is returned either way, so the reconcile is retried.
func (r *DigitalTwinReconciler) failOnConflict(ctx context.Context, dt *kubedtv1.DigitalTwin, err error) (ctrl.Result, error) {
	var conflict *conflictError
	if errors.As(err, &conflict) {
		meta.SetStatusCondition(&dt.Status.Conditions, metav1.Condition{
			Type:    typeDegraded,
			Status:  metav1.ConditionTrue,
			Reason:  "NameConflict",
			Message: err.Error(),
		})
		markUnavailable(&dt.Status.Conditions, "NameConflict", err.Error())
		if statusErr := r.Status().Update(ctx, dt); statusErr != nil {
			logf.FromContext(ctx).Error(statusErr, "Failed to update DigitalTwin status after a name conflict")
		}
	}
	return ctrl.Result{}, err
}

// deleteStaleServices removes the Services the twin controls other than its current one, e.g.
// left over from a previous naming scheme.
func (r *DigitalTwinReconciler) deleteStaleServices(ctx context.Context, dt *kubedtv1.DigitalTwin) error {
	var services corev1.ServiceList
	if err := r.List(ctx, &services, client.InNamespace(dt.Namespace), client.MatchingLabels{"app": "digitaltwin"}); err != nil {
		return err
	}
	keep := serviceNameFor(dt)
	for i := range services.Items {
		service := &services.Items[i]
		if service.Name == keep || !metav1.IsControlledBy(service, dt) {
			continue
		}
		if err := r.Delete(ctx, service); client.IgnoreNotFound(err) != nil {
			return err
		}
	}
	return nil
}

func (r *DigitalTwinReconciler) deleteStaleDeployments(ctx context.Context, dt *kubedtv1.DigitalTwin, desiredNames map[string]bool) error {
	var owned appsv1.DeploymentList
	if err := r.List(ctx, &owned, client.InNamespace(dt.Namespace), client.MatchingLabels{"digitaltwin": dt.Name}); err != nil {
		return err
	}
	for i := range owned.Items {
		deployment := &owned.Items[i]
		if desiredNames[deployment.Name] || !metav1.IsControlledBy(deployment, dt) {
			continue
		}
		if err := r.Delete(ctx, deployment); client.IgnoreNotFound(err) != nil {
			return err
		}
	}
	return nil
}

func deploymentForDigitalTwin(dt *kubedtv1.DigitalTwin, tmpl corev1.PodTemplateSpec) *appsv1.Deployment {
	pod := tmpl.Spec
	role := ""
	if len(pod.Containers) > 0 {
		role = pod.Containers[0].Name
	}
	name := builder.WorkloadName(dt.Name, tmpl.Annotations[builder.PropertyAnnotation], role)
	// The selector labels are immutable once the Deployment exists, so rendered labels are only
	// added to the Deployment and pod metadata.
	selector := map[string]string{
		"app":         "digitaltwin",
		"digitaltwin": dt.Name,
		"component":   name,
	}
	labels := maps.Clone(tmpl.Labels)
	if labels == nil {
		labels = map[string]string{}
	}
	maps.Copy(labels, selector)

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: dt.Namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To(int32(1)),
			Selector: &metav1.LabelSelector{
				MatchLabels: selector,
			},
			Strategy: appsv1.DeploymentStrategy{
				Type: appsv1.RollingUpdateDeploymentStrategyType,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: pod,
			},
		},
	}
}
