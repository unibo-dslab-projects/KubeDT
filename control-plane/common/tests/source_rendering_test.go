package tests

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
	"unibo-dslab-projects.github.io/dsddt/common/renderer"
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
				Image: "busybox:1.36",
				Env: []v1.EnvVar{
					{
						Name:  renderer.DSDDT_CONFIG_KEY,
						Value: "ChBtcXR0LmV4YW1wbGUuY29tUgYKBHRlc3Q=",
					},
					{
						Name:  renderer.DSDDT_TOPIC_KEY,
						Value: "/" + sourceName,
					},
				},
			},
		},
	}
	actual := renderer.RenderSource(&mockProvider, &source)

	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Errorf("users differ (-want +got):\n%s", diff)
	}
}
