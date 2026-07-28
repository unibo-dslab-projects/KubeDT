package controller

import (
	"context"
	"fmt"

	"github.com/go-logr/logr"
	batchv1 "k8s.io/api/batch/v1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	controllerruntime "sigs.k8s.io/controller-runtime"
	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
	protoconfig "unibo-dslab-projects.github.io/dsddt/proto"
)

func (r *SourceReconciler) reconcileCronJob(ctx context.Context, req controllerruntime.Request, log logr.Logger, source dsddtv1.Source) (controllerruntime.Result, error) {
	desired := cronjobForSource(&source)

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

func createCronJob(spec *dsddtv1.CronJobSpec, templateSpec batchv1.JobTemplateSpec) batchv1.CronJobSpec {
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
// Makes reasonable defaults: 1 replica, container image from Source.Spec.Image or "busybox".
func cronjobForSource(src *dsddtv1.Source) *batchv1.CronJob {
	labels := map[string]string{
		"app":    "source",
		"source": src.Name,
	}

	config := protoconfig.SourceConfiguration_builder{}
	config.Host = &src.Spec.ConnectionOptions.Host
	config.Username = src.Spec.ConnectionOptions.Username.Value
	config.Password = src.Spec.ConnectionOptions.Password.Value
	config.Properties = mapSourceConfiguration(src)
	config.ParsingStrategy = mapParsingStrategy(src.Spec.ParsingStrategy)

	if src.Spec.ConnectionOptions.CustomJobSpec != nil {
		encodedConfig, _ := SerializeForEnvVar(config.Build())
		job := batchv1.CronJob{
			ObjectMeta: metav1.ObjectMeta{
				Name:      src.Name + "-cronjob",
				Namespace: src.Namespace,
				Labels:    labels,
			},
			Spec: createCronJob(src.Spec.ConnectionOptions.JobSpec, *src.Spec.ConnectionOptions.CustomJobSpec),
		}
		for _, c := range job.Spec.JobTemplate.Spec.Template.Spec.Containers {
			c.Env = append(c.Env, v1.EnvVar{
				Name:  DSDDT_CONFIG_KEY,
				Value: encodedConfig,
			}, v1.EnvVar{
				Name:  DSDDT_TOPIC_KEY,
				Value: fmt.Sprintf("%s/%s", src.Namespace, src.UID),
			})
		}
		return &job
	} else if src.Spec.ConnectionOptions.HttpPollingOptions != nil {
		config.HttpPollingOptions = protoconfig.HttpPollingOptions_builder{
			Headers: src.Spec.ConnectionOptions.HttpPollingOptions.Headers,
		}.Build()
		encodedConfig, _ := SerializeForEnvVar(config.Build())
		job := batchv1.CronJob{
			ObjectMeta: metav1.ObjectMeta{
				Name:      src.Name + "-cronjob",
				Namespace: src.Namespace,
				Labels:    labels,
			},
			Spec: createCronJob(src.Spec.ConnectionOptions.JobSpec, batchv1.JobTemplateSpec{
				Spec: batchv1.JobSpec{
					Template: v1.PodTemplateSpec{
						Spec: v1.PodSpec{
							Containers: []v1.Container{
								{
									Name:  src.Name + "-cronjob",
									Image: "busybox:latest",
									Env: []v1.EnvVar{{
										Name:  DSDDT_CONFIG_KEY,
										Value: encodedConfig,
									}, {
										Name:  DSDDT_TOPIC_KEY,
										Value: fmt.Sprintf("%s/%s", src.Namespace, src.UID),
									}},
								},
							},
						},
					},
				},
			}),
		}
		return &job
	}

	return nil
}
