package tests

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	batchv1 "k8s.io/api/batch/v1"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
	"unibo-dslab-projects.github.io/dsddt/common/builder"
)

func TestMqttSource(t *testing.T) {
	mockProvider := MockConfigProvider{}

	sourceName := "example-source"
	mqttHost := "mqtt.example.com"
	mqttTopic := "test"

	source := dsddtv1.Source{
		ObjectMeta: metav1.ObjectMeta{
			Name: sourceName,
		},
		Spec: dsddtv1.SourceSpec{
			ConnectionOptions: dsddtv1.ConnectionOptions{
				Host: mqttHost,
				MqttOptions: &dsddtv1.MqttConnectionOptions{
					Topic: mqttTopic,
				},
			},
			Protocol: dsddtv1.ProtocolMQTT,
		},
	}

	expected := v1.PodSpec{
		Containers: []v1.Container{
			{
				Name:  "source",
				Image: builder.KubeDtImage("mqtt"),
				Env: []v1.EnvVar{
					{
						Name:  builder.DSDDT_CONFIG_KEY,
						Value: "ChBtcXR0LmV4YW1wbGUuY29tUgYKBHRlc3Q=",
					},
					{
						Name:  builder.DSDDT_TOPIC_KEY,
						Value: "/" + sourceName,
					},
					{
						Name:  builder.DSDDT_BROKER_KEY,
						Value: "vernemq:1883",
					},
				},
			},
		},
	}
	actual := builder.RenderSource(&mockProvider, &source)

	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Errorf("users differ (-want +got):\n%s", diff)
	}
}

func TestHttpPollingSourceJob(t *testing.T) {
	mockProvider := MockConfigProvider{}

	source := dsddtv1.Source{
		ObjectMeta: metav1.ObjectMeta{
			Name: "polling-source",
		},
		Spec: dsddtv1.SourceSpec{
			ConnectionOptions: dsddtv1.ConnectionOptions{
				Host:               "http.example.com",
				HttpPollingOptions: &dsddtv1.HttpPollingConnectionOptions{},
				JobSpec:            &dsddtv1.CronJobSpec{Schedule: "*/5 * * * *"},
			},
			Protocol: dsddtv1.ProtocolHTTPPolling,
		},
	}

	job := builder.RenderSourceJob(&mockProvider, &source)

	if got := job.Spec.Template.Spec.RestartPolicy; got != v1.RestartPolicyOnFailure {
		t.Errorf("restartPolicy = %q, want %q", got, v1.RestartPolicyOnFailure)
	}
	if len(job.Spec.Template.Spec.Containers) != 1 {
		t.Fatalf("expected 1 container, got %d", len(job.Spec.Template.Spec.Containers))
	}
	env := job.Spec.Template.Spec.Containers[0].Env
	if last := env[len(env)-1]; last != (v1.EnvVar{Name: builder.DSDDT_BROKER_KEY, Value: "vernemq:1883"}) {
		t.Errorf("last env = %+v, want %s", last, builder.DSDDT_BROKER_KEY)
	}
}

func TestCustomJobSourcePreservesSpec(t *testing.T) {
	mockProvider := MockConfigProvider{}

	sourceName := "custom-job-source"
	customJob := batchv1.JobTemplateSpec{
		ObjectMeta: metav1.ObjectMeta{
			Labels: map[string]string{"team": "dslab"},
		},
		Spec: batchv1.JobSpec{
			BackoffLimit: ptr.To(int32(2)),
			Template: v1.PodTemplateSpec{
				Spec: v1.PodSpec{
					RestartPolicy:      v1.RestartPolicyNever,
					ServiceAccountName: "poller",
					Volumes:            []v1.Volume{{Name: "data"}},
					Containers: []v1.Container{{
						Name:  "poller",
						Image: "example/poller:1.0",
						Env:   []v1.EnvVar{{Name: "FOO", Value: "bar"}},
					}},
				},
			},
		},
	}
	source := dsddtv1.Source{
		ObjectMeta: metav1.ObjectMeta{
			Name: sourceName,
		},
		Spec: dsddtv1.SourceSpec{
			ConnectionOptions: dsddtv1.ConnectionOptions{
				Host:          "custom.example.com",
				CustomJobSpec: &customJob,
				JobSpec:       &dsddtv1.CronJobSpec{Schedule: "0 * * * *"},
			},
			Protocol: dsddtv1.ProtocolCustomPolling,
		},
	}

	job := builder.RenderSourceJob(&mockProvider, &source)

	// Everything except the injected env vars must come through untouched
	expected := *customJob.DeepCopy()
	actualEnv := job.Spec.Template.Spec.Containers[0].Env
	expected.Spec.Template.Spec.Containers[0].Env = actualEnv
	if diff := cmp.Diff(expected, job); diff != "" {
		t.Errorf("job template differs (-want +got):\n%s", diff)
	}

	if len(actualEnv) != 4 || actualEnv[0].Name != "FOO" ||
		actualEnv[1].Name != builder.DSDDT_CONFIG_KEY ||
		actualEnv[2] != (v1.EnvVar{Name: builder.DSDDT_TOPIC_KEY, Value: "/" + sourceName}) ||
		actualEnv[3] != (v1.EnvVar{Name: builder.DSDDT_BROKER_KEY, Value: "vernemq:1883"}) {
		t.Errorf("unexpected env: %+v", actualEnv)
	}

	// The source spec itself must not be mutated
	if len(customJob.Spec.Template.Spec.Containers[0].Env) != 1 {
		t.Errorf("RenderSourceJob mutated the source's CustomJobSpec")
	}
}

func TestStringMeasureRenders(t *testing.T) {
	mockProvider := MockConfigProvider{}
	source := dsddtv1.Source{
		ObjectMeta: metav1.ObjectMeta{Name: "state"},
		Spec: dsddtv1.SourceSpec{
			ConnectionOptions: dsddtv1.ConnectionOptions{
				Host:        "mqtt.example.com",
				MqttOptions: &dsddtv1.MqttConnectionOptions{Topic: "state"},
			},
			Protocol: dsddtv1.ProtocolMQTT,
			Provides: []dsddtv1.ProvidedMeasure{{Name: "state", Type: dsddtv1.StringType}},
		},
	}
	pod := builder.RenderSource(&mockProvider, &source)
	if len(pod.Containers) != 1 {
		t.Fatalf("expected 1 container, got %d", len(pod.Containers))
	}
}
