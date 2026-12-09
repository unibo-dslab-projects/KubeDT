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
	batchv1 "k8s.io/api/batch/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
	"unibo-dslab-projects.github.io/kubedt/common/builder"
)

// SourceReconciler reconciles a Source object
type SourceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	// BrokerAddress is the host:port of the shared MQTT broker.
	BrokerAddress string
	// APIReader reads Secrets without the cache (see K8sConfigProvider.WithSecretReader).
	APIReader client.Reader
}

// +kubebuilder:rbac:groups=kubedt.unibo-dslab-projects.github.io,resources=sources,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=kubedt.unibo-dslab-projects.github.io,resources=sources/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=kubedt.unibo-dslab-projects.github.io,resources=sources/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments/status,verbs=get
// +kubebuilder:rbac:groups=core,resources=secrets,verbs=get
// +kubebuilder:rbac:groups=batch,resources=cronjobs,verbs=get;list;watch;create;update;patch;delete

func (r *SourceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)
	var source kubedtv1.Source

	if err := r.Get(ctx, req.NamespacedName, &source); err != nil {
		if apierrors.IsNotFound(err) {
			log.Info("Source resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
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
		if err := r.Get(ctx, req.NamespacedName, &source); err != nil {
			log.Error(err, "Failed to re-fetch DigitalTwin")
			return ctrl.Result{}, err
		}
	}
	provider := NewK8sConfigProvider(ctx, r.Client, req.Namespace, r.BrokerAddress)
	if r.APIReader != nil {
		provider = provider.WithSecretReader(r.APIReader)
	}

	if err := builder.ValidateSource(&source); err != nil {
		// Retrying won't help until the user fixes the spec, so don't return an error
		log.Error(err, "Invalid Source")
		meta.SetStatusCondition(&source.Status.Conditions, metav1.Condition{
			Type:    typeDegraded,
			Status:  metav1.ConditionTrue,
			Reason:  "InvalidConnectionOptions",
			Message: err.Error(),
		})
		markUnavailable(&source.Status.Conditions, "InvalidConnectionOptions", err.Error())
		if err := r.Status().Update(ctx, &source); err != nil {
			log.Error(err, "Failed to update Source status after validation failure")
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	// A Source runs either a Deployment (streaming) or a CronJob (batch): when its protocol switches
	// between the two, the workload of the other kind must go, or both would publish.
	if source.Spec.Protocol.IsBatch() {
		if err := r.deleteIfControlled(ctx, &appsv1.Deployment{}, source.Name+"-deployment", &source); err != nil {
			log.Error(err, "Failed to delete the Deployment of the Source's previous protocol")
			return ctrl.Result{}, err
		}
		return r.reconcileCronJob(ctx, req, log, provider, source)
	}
	if err := r.deleteIfControlled(ctx, &batchv1.CronJob{}, source.Name+"-cronjob", &source); err != nil {
		log.Error(err, "Failed to delete the CronJob of the Source's previous protocol")
		return ctrl.Result{}, err
	}
	return r.reconcileDeployment(ctx, req, log, provider, source)
}

// deleteIfControlled deletes the named object, of obj's kind, if it exists and source controls it.
func (r *SourceReconciler) deleteIfControlled(ctx context.Context, obj client.Object, name string, source *kubedtv1.Source) error {
	if err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: source.Namespace}, obj); err != nil {
		return client.IgnoreNotFound(err)
	}
	if !metav1.IsControlledBy(obj, source) {
		return nil
	}
	return client.IgnoreNotFound(r.Delete(ctx, obj, client.PropagationPolicy(metav1.DeletePropagationBackground)))
}

// SetupWithManager sets up the controller with the Manager.
func (r *SourceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if err := mgr.GetFieldIndexer().IndexField(context.Background(), &appsv1.Deployment{}, jobOwnerKey, func(rawObj client.Object) []string {
		deployment := rawObj.(*appsv1.Deployment)
		owner := metav1.GetControllerOf(deployment)
		if owner == nil {
			return nil
		}
		if owner.APIVersion != apiGVStr || owner.Kind != "Source" {
			return nil
		}
		return []string{owner.Name}
	}); err != nil {
		return err
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubedtv1.Source{}).
		Owns(&appsv1.Deployment{}).
		Owns(&batchv1.CronJob{}).
		Named("source").
		Complete(r)
}
