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
	actual, err := builder.RenderSource(&mockProvider, &source)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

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

	job, err := builder.RenderSourceJob(&mockProvider, &source)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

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

	job, err := builder.RenderSourceJob(&mockProvider, &source)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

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
	pod, err := builder.RenderSource(&mockProvider, &source)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if len(pod.Containers) != 1 {
		t.Fatalf("expected 1 container, got %d", len(pod.Containers))
	}
}

func TestSourceWithoutTheOptionsOfItsProtocolIsAnError(t *testing.T) {
	mockProvider := MockConfigProvider{}
	cases := map[string]dsddtv1.SourceSpec{
		"MQTT without mqttOptions": {Protocol: dsddtv1.ProtocolMQTT},
		"MQTT with httpPollingOptions only": {
			Protocol:          dsddtv1.ProtocolMQTT,
			ConnectionOptions: dsddtv1.ConnectionOptions{HttpPollingOptions: &dsddtv1.HttpPollingConnectionOptions{}},
		},
		"HTTPPolling with mqttOptions only": {
			Protocol:          dsddtv1.ProtocolHTTPPolling,
			ConnectionOptions: dsddtv1.ConnectionOptions{MqttOptions: &dsddtv1.MqttConnectionOptions{Topic: "t"}},
		},
		"Custom without customPodSpec":        {Protocol: dsddtv1.ProtocolCustom},
		"CustomPolling without customJobSpec": {Protocol: dsddtv1.ProtocolCustomPolling},
		"unknown protocol":                    {Protocol: "Carrier pigeon"},
	}
	for name, spec := range cases {
		t.Run(name, func(t *testing.T) {
			source := dsddtv1.Source{ObjectMeta: metav1.ObjectMeta{Name: "s"}, Spec: spec}
			if _, err := builder.RenderSource(&mockProvider, &source); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func mqttSourceWithUsername(username *dsddtv1.StringOrKeyRef) dsddtv1.Source {
	return dsddtv1.Source{
		ObjectMeta: metav1.ObjectMeta{Name: "secured"},
		Spec: dsddtv1.SourceSpec{
			Protocol: dsddtv1.ProtocolMQTT,
			ConnectionOptions: dsddtv1.ConnectionOptions{
				Host:        "mqtt.example.com",
				MqttOptions: &dsddtv1.MqttConnectionOptions{Topic: "t"},
				Username:    username,
			},
		},
	}
}

func TestCredentialsFromSecrets(t *testing.T) {
	provider := MockConfigProvider{secrets: map[string]v1.Secret{
		"mqtt": {ObjectMeta: metav1.ObjectMeta{Name: "mqtt"}, Data: map[string][]byte{"user": []byte("alice")}},
	}}
	ref := func(name, key string, optional bool) *dsddtv1.StringOrKeyRef {
		return &dsddtv1.StringOrKeyRef{SecretKeyRef: &v1.SecretKeySelector{
			LocalObjectReference: v1.LocalObjectReference{Name: name}, Key: key, Optional: ptr.To(optional),
		}}
	}
	for name, tc := range map[string]struct {
		username *dsddtv1.StringOrKeyRef
		wantErr  bool
	}{
		"existing key":             {ref("mqtt", "user", false), false},
		"missing Secret":           {ref("absent", "user", false), true},
		"missing key":              {ref("mqtt", "password", false), true},
		"optional, missing Secret": {ref("absent", "user", true), false},
		"optional, missing key":    {ref("mqtt", "password", true), false},
		"inline value":             {&dsddtv1.StringOrKeyRef{Value: ptr.To("bob")}, false},
		"no username":              {nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			source := mqttSourceWithUsername(tc.username)
			_, err := builder.RenderSource(&provider, &source)
			if (err != nil) != tc.wantErr {
				t.Errorf("error = %v, want an error: %v", err, tc.wantErr)
			}
		})
	}
}
