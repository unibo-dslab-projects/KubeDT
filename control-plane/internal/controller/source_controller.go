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

	appsv1 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
)

// SourceReconciler reconciles a Source object
type SourceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=dsddt.unibo-dslab-projects.github.io,resources=sources,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=dsddt.unibo-dslab-projects.github.io,resources=sources/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=dsddt.unibo-dslab-projects.github.io,resources=sources/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments/status,verbs=get
// +kubebuilder:rbac:groups=core,resources=secrets,verbs=get
// +kubebuilder:rbac:groups=batch,resources=cronjobs,verbs=get;list;watch;create;update;patch;delete

func (r *SourceReconciler) getSecret(ctx context.Context, name string, namespace string) *v1.Secret {
	var secret v1.Secret
	err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: namespace}, &secret)
	if err != nil {
		return nil
	} else {
		return &secret
	}
}

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Source object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.1/pkg/reconcile
func (r *SourceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)
	var source dsddtv1.Source

	// Fetch the source
	if err := r.Get(ctx, req.NamespacedName, &source); err != nil {
		if apierrors.IsNotFound(err) {
			// If the custom resource is not found then it usually means that it was deleted or not created
			// In this way, we will stop the reconciliation
			log.Info("Source resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		// Error reading the object - requeue the request.
		log.Error(err, "Failed to get DigitalTwin")
		return ctrl.Result{}, err
	}

	if len(source.Status.Conditions) == 0 {
		meta.SetStatusCondition(&source.Status.Conditions, metav1.Condition{
			Type:    typeProgressing,
			Status:  metav1.ConditionUnknown,
			Reason:  "Reconciling",
			Message: "Starting reconciliation",
		})
		if err := r.Status().Update(ctx, &source); err != nil {
			log.Error(err, "Failed to update DigitalTwin status")
			return ctrl.Result{}, err
		}

		// Re-fetch the CronJob after updating the status
		if err := r.Get(ctx, req.NamespacedName, &source); err != nil {
			log.Error(err, "Failed to re-fetch DigitalTwin")
			return ctrl.Result{}, err
		}
	}
	// Resolve secret key refs
	if source.Spec.ConnectionOptions.Username != nil {
		source.Spec.ConnectionOptions.Username.Value = source.Spec.ConnectionOptions.Username.Resolve(func(secretName string) *v1.Secret {
			return r.getSecret(ctx, secretName, req.Namespace)
		})
	}
	if source.Spec.ConnectionOptions.Password != nil {
		source.Spec.ConnectionOptions.Password.Value = source.Spec.ConnectionOptions.Password.Resolve(func(secretName string) *v1.Secret {
			return r.getSecret(ctx, secretName, req.Namespace)
		})
	}

	if source.Spec.Protocol.IsBatch() {
		return r.reconcileCronJob(ctx, req, log, source)
	} else {
		return r.reconcileDeployment(ctx, req, log, source)
	}
}

// SetupWithManager sets up the controller with the Manager.
func (r *SourceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if err := mgr.GetFieldIndexer().IndexField(context.Background(), &appsv1.Deployment{}, jobOwnerKey, func(rawObj client.Object) []string {
		// grab the deployment object, extract the owner...
		deployment := rawObj.(*appsv1.Deployment)
		owner := metav1.GetControllerOf(deployment)
		if owner == nil {
			return nil
		}
		// ...make sure it's a Source...
		if owner.APIVersion != apiGVStr || owner.Kind != "Source" {
			return nil
		}

		// ...and if so, return it
		return []string{owner.Name}
	}); err != nil {
		return err
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&dsddtv1.Source{}).
		Owns(&appsv1.Deployment{}). // Watch the secondary resource (Deployment)
		Named("source").
		Complete(r)
}
