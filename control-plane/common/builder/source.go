package builder

import (
	"fmt"

	batchv1 "k8s.io/api/batch/v1"
	v1 "k8s.io/api/core/v1"
	kdtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
	"unibo-dslab-projects.github.io/kubedt/common"
	protoconfig "unibo-dslab-projects.github.io/kubedt/proto"
)

// ValidateSource checks that a Source carries the connection options its protocol needs: each
// protocol is rendered from exactly one of them.
func ValidateSource(source *kdtv1.Source) error {
	options := source.Spec.ConnectionOptions
	var missing string
	switch source.Spec.Protocol {
	case kdtv1.ProtocolMQTT:
		if options.MqttOptions == nil {
			missing = "mqttOptions"
		}
	case kdtv1.ProtocolCustom:
		if options.CustomPodSpec == nil {
			missing = "customPodSpec"
		}
	case kdtv1.ProtocolHTTPPolling:
		if options.HttpPollingOptions == nil {
			missing = "httpPollingOptions"
		}
	case kdtv1.ProtocolCustomPolling:
		if options.CustomJobSpec == nil {
			missing = "customJobSpec"
		}
	default:
		return fmt.Errorf("unknown protocol '%s'", source.Spec.Protocol)
	}
	if missing != "" {
		return fmt.Errorf("protocol %s requires connectionOptions.%s", source.Spec.Protocol, missing)
	}
	return nil
}

// RenderSource renders the pod of a Source, according to its protocol.
func RenderSource(provider common.ConfigProvider, source *kdtv1.Source) (v1.PodSpec, error) {
	if err := ValidateSource(source); err != nil {
		return v1.PodSpec{}, err
	}
	spec := &source.Spec

	config := protoconfig.SourceConfiguration_builder{}
	config.Host = &spec.ConnectionOptions.Host
	var err error
	if config.Username, err = spec.ConnectionOptions.Username.Resolve(provider.GetSecret); err != nil {
		return v1.PodSpec{}, fmt.Errorf("resolving the username: %w", err)
	}
	if config.Password, err = spec.ConnectionOptions.Password.Resolve(provider.GetSecret); err != nil {
		return v1.PodSpec{}, fmt.Errorf("resolving the password: %w", err)
	}
	config.Properties = mapSourceConfiguration(spec)
	config.ParsingStrategy = mapParsingStrategy(spec.ParsingStrategy)

	if spec.Protocol == kdtv1.ProtocolMQTT {
		mqttOptions := protoconfig.MqttConnectionOptions_builder{}
		mqttOptions.Topic = &spec.ConnectionOptions.MqttOptions.Topic
		config.MqttOptions = mqttOptions.Build()
		encodedConfig, _ := SerializeForEnvVar(config.Build())
		return v1.PodSpec{
			Containers: []v1.Container{
				{
					Name:  "source",
					Image: KubeDtImage("mqtt"),
					Env:   sourceEnv(provider, source, encodedConfig),
				},
			},
		}, nil
	} else if spec.Protocol == kdtv1.ProtocolCustom {
		encodedConfig, _ := SerializeForEnvVar(config.Build())
		pod := *spec.ConnectionOptions.CustomPodSpec.Spec.DeepCopy()
		for i := range pod.Containers {
			pod.Containers[i].Env = append(pod.Containers[i].Env, sourceEnv(provider, source, encodedConfig)...)
		}
		return pod, nil
	} else if spec.Protocol == kdtv1.ProtocolHTTPPolling {
		config.HttpPollingOptions = protoconfig.HttpPollingOptions_builder{
			Headers: spec.ConnectionOptions.HttpPollingOptions.Headers,
		}.Build()
		encodedConfig, _ := SerializeForEnvVar(config.Build())

		return v1.PodSpec{
			Containers: []v1.Container{
				{
					Name:  "http-polling-cronjob",
					Image: KubeDtImage("http-polling"),
					Env:   sourceEnv(provider, source, encodedConfig),
				},
			},
		}, nil
	} else if spec.Protocol == kdtv1.ProtocolCustomPolling {
		encodedConfig, _ := SerializeForEnvVar(config.Build())

		pod := *spec.ConnectionOptions.CustomJobSpec.Spec.Template.Spec.DeepCopy()
		for i := range pod.Containers {
			pod.Containers[i].Env = append(pod.Containers[i].Env, sourceEnv(provider, source, encodedConfig)...)
		}
		return pod, nil
	}

	return v1.PodSpec{}, fmt.Errorf("unknown protocol '%s'", spec.Protocol)
}

// sourceEnv returns the environment variables injected into every Source container.
func sourceEnv(provider common.ConfigProvider, source *kdtv1.Source, encodedConfig string) []v1.EnvVar {
	return []v1.EnvVar{
		{Name: KUBEDT_CONFIG_KEY, Value: encodedConfig},
		{Name: KUBEDT_TOPIC_KEY, Value: sourceBaseTopic(source)},
		{Name: KUBEDT_BROKER_KEY, Value: provider.GetBrokerAddress()},
	}
}

// RenderSourceJob renders the job template for a batch Source.
// For a CustomJobSpec the job-level fields and template metadata are preserved;
// the restart policy defaults to OnFailure, since Jobs reject Always.
func RenderSourceJob(provider common.ConfigProvider, source *kdtv1.Source) (batchv1.JobTemplateSpec, error) {
	var job batchv1.JobTemplateSpec
	if source.Spec.ConnectionOptions.CustomJobSpec != nil {
		job = *source.Spec.ConnectionOptions.CustomJobSpec.DeepCopy()
	}
	pod, err := RenderSource(provider, source)
	if err != nil {
		return batchv1.JobTemplateSpec{}, err
	}
	job.Spec.Template.Spec = pod
	if job.Spec.Template.Spec.RestartPolicy == "" {
		job.Spec.Template.Spec.RestartPolicy = v1.RestartPolicyOnFailure
	}
	return job, nil
}
