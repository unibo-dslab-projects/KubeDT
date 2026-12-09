package controller

import (
	"context"

	"github.com/go-logr/logr"
	batchv1 "k8s.io/api/batch/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	controllerruntime "sigs.k8s.io/controller-runtime"
	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
	"unibo-dslab-projects.github.io/kubedt/common"
	"unibo-dslab-projects.github.io/kubedt/common/builder"
)

func (r *SourceReconciler) reconcileCronJob(ctx context.Context, req controllerruntime.Request, log logr.Logger, provider common.ConfigProvider, source kubedtv1.Source) (controllerruntime.Result, error) {
	if source.Spec.ConnectionOptions.JobSpec == nil {
		// Retrying won't help until the user fixes the spec, so don't return an error
		meta.SetStatusCondition(&source.Status.Conditions, metav1.Condition{
			Type:    typeDegraded,
			Status:  metav1.ConditionTrue,
			Reason:  "MissingJobSpec",
			Message: "Batch sources require connectionOptions.jobSpec",
		})
		markUnavailable(&source.Status.Conditions, "MissingJobSpec", "Batch sources require connectionOptions.jobSpec")
		if err := r.Status().Update(ctx, &source); err != nil {
			log.Error(err, "Failed to update Source status after missing jobSpec")
			return controllerruntime.Result{}, err
		}
		return controllerruntime.Result{}, nil
	}
	meta.RemoveStatusCondition(&source.Status.Conditions, typeDegraded)

	desired, err := cronjobForSource(provider, &source)
	if err != nil {
		log.Error(err, "Failed to render Source")
		return controllerruntime.Result{}, err
	}

	if err := controllerruntime.SetControllerReference(&source, desired, r.Scheme); err != nil {
		log.Error(err, "Failed to set owner reference on CronJob")
		return controllerruntime.Result{}, err
	}

	if err := upsertCronJob(ctx, r.Client, desired); err != nil {
		log.Error(err, "Failed to upsert CronJob", "CronJob", desired.Name)
		return controllerruntime.Result{}, err
	}

	meta.SetStatusCondition(&source.Status.Conditions, metav1.Condition{
		Type:    typeProgressing,
		Status:  metav1.ConditionTrue,
		Reason:  "Reconciling",
		Message: "CronJob applied",
	})
	if err := r.Status().Update(ctx, &source); err != nil {
		log.Error(err, "Failed to update Source status after upserting CronJob")
		return controllerruntime.Result{}, err
	}

	return controllerruntime.Result{}, nil
}

func createCronJob(spec *kubedtv1.CronJobSpec, templateSpec batchv1.JobTemplateSpec) batchv1.CronJobSpec {
	return batchv1.CronJobSpec{
		Schedule:                   spec.Schedule,
		TimeZone:                   spec.TimeZone,
		StartingDeadlineSeconds:    spec.StartingDeadlineSeconds,
		ConcurrencyPolicy:          spec.ConcurrencyPolicy,
		Suspend:                    spec.Suspend,
		JobTemplate:                templateSpec,
		SuccessfulJobsHistoryLimit: spec.SuccessfulJobsHistoryLimit,
		FailedJobsHistoryLimit:     spec.FailedJobsHistoryLimit,
	}
}

// deploymentForSource builds a Deployment object for a Source.
// Makes reasonable defaults: 1 replica, container image from Source.Spec.Image or the default digital twin image.
func cronjobForSource(provider common.ConfigProvider, src *kubedtv1.Source) (*batchv1.CronJob, error) {
	job, err := builder.RenderSourceJob(provider, src)
	if err != nil {
		return nil, err
	}
	labels := map[string]string{
		"app":    "source",
		"source": src.Name,
	}

	return &batchv1.CronJob{
		ObjectMeta: metav1.ObjectMeta{
			Name:      src.Name + "-cronjob",
			Namespace: src.Namespace,
			Labels:    labels,
		},
		Spec: createCronJob(src.Spec.ConnectionOptions.JobSpec, job),
	}, nil
}
