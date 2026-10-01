package builder

import (
	v1 "k8s.io/api/core/v1"
	kdtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
	"unibo-dslab-projects.github.io/dsddt/common"
	protoconfig "unibo-dslab-projects.github.io/dsddt/proto"
)

func RenderSource(provider common.ConfigProvider, source *kdtv1.Source) v1.PodSpec {
	image := "busybox:1.36"
	spec := &source.Spec

	config := protoconfig.SourceConfiguration_builder{}
	config.Host = &spec.ConnectionOptions.Host
	config.Username = spec.ConnectionOptions.Username.Resolve(provider.GetSecret)
	config.Password = spec.ConnectionOptions.Password.Resolve(provider.GetSecret)
	config.Properties = mapSourceConfiguration(spec)
	config.ParsingStrategy = mapParsingStrategy(spec.ParsingStrategy)

	if spec.ConnectionOptions.MqttOptions != nil {
		mqttOptions := protoconfig.MqttConnectionOptions_builder{}
		mqttOptions.Topic = &spec.ConnectionOptions.MqttOptions.Topic
		config.MqttOptions = mqttOptions.Build()
		encodedConfig, _ := SerializeForEnvVar(config.Build())
		return v1.PodSpec{
			Containers: []v1.Container{
				{
					Name:  "source",
					Image: image,
					Env: []v1.EnvVar{{
						Name:  DSDDT_CONFIG_KEY,
						Value: encodedConfig,
					}, {
						Name:  DSDDT_TOPIC_KEY,
						Value: sourceBaseTopic(source),
					}},
				},
			},
		}
	} else if spec.ConnectionOptions.CustomPodSpec != nil {
		encodedConfig, _ := SerializeForEnvVar(config.Build())
		pod := *spec.ConnectionOptions.CustomPodSpec.Spec.DeepCopy()
		for i := range pod.Containers {
			pod.Containers[i].Env = append(pod.Containers[i].Env, v1.EnvVar{
				Name:  DSDDT_CONFIG_KEY,
				Value: encodedConfig,
			}, v1.EnvVar{
				Name:  DSDDT_TOPIC_KEY,
				Value: sourceBaseTopic(source),
			})
		}
		return pod
	} else if spec.ConnectionOptions.HttpPollingOptions != nil {
		config.HttpPollingOptions = protoconfig.HttpPollingOptions_builder{
			Headers: spec.ConnectionOptions.HttpPollingOptions.Headers,
		}.Build()
		encodedConfig, _ := SerializeForEnvVar(config.Build())

		return v1.PodSpec{
			Containers: []v1.Container{
				{
					Name:  "http-polling-cronjob",
					Image: "busybox:latest",
					Env: []v1.EnvVar{{
						Name:  DSDDT_CONFIG_KEY,
						Value: encodedConfig,
					}, {
						Name:  DSDDT_TOPIC_KEY,
						Value: sourceBaseTopic(source),
					}},
				},
			},
		}
	} else if spec.ConnectionOptions.CustomJobSpec != nil {
		encodedConfig, _ := SerializeForEnvVar(config.Build())

		job := spec.ConnectionOptions.CustomJobSpec.DeepCopy()
		for i := range job.Spec.Template.Spec.Containers {
			job.Spec.Template.Spec.Containers[i].Env = append(job.Spec.Template.Spec.Containers[i].Env, v1.EnvVar{
				Name:  DSDDT_CONFIG_KEY,
				Value: encodedConfig,
			}, v1.EnvVar{
				Name:  DSDDT_TOPIC_KEY,
				Value: sourceBaseTopic(source),
			})
		}
		return v1.PodSpec{Containers: job.Spec.Template.Spec.Containers}
	}

	panic("Unknown source type")
}
