package main

import (
	"log"
	"os"
	"time"

	compose "github.com/compose-spec/compose-go/v2/types"
	"unibo-dslab-projects.github.io/kubedt/common/builder"
	"unibo-dslab-projects.github.io/kubedt/common/renderer"
)

const brokerServiceName = "vernemq"
const brokerComposeImage = "docker.io/vernemq/vernemq:latest"

func main() {
	provider := CreateStaticProvider()
	project := compose.Project{
		Services: make(compose.Services),
	}

	// Add VerneMQ broker service so all components can reach it by name.
	brokerEnv := "on"
	eula := "yes"
	healthInterval := compose.Duration(2 * time.Second)
	healthTimeout := compose.Duration(5 * time.Second)
	healthRetries := uint64(30)
	project.Services[brokerServiceName] = compose.ServiceConfig{
		Name:  brokerServiceName,
		Image: brokerComposeImage,
		Environment: compose.MappingWithEquals{
			"DOCKER_VERNEMQ_ALLOW_ANONYMOUS": &brokerEnv,
			"DOCKER_VERNEMQ_ACCEPT_EULA":     &eula,
		},
		// Healthy once the broker answers, which the other services wait for (see below).
		HealthCheck: &compose.HealthCheckConfig{
			Test:     compose.HealthCheckTest{"CMD-SHELL", "vernemq ping | grep -q pong"},
			Interval: &healthInterval,
			Timeout:  &healthTimeout,
			Retries:  &healthRetries,
		},
	}

	for s, spec := range provider.sources {
		pod, err := builder.RenderSource(provider, &spec)
		if err != nil {
			log.Fatalf("Source %s: %v", s, err)
		}
		for _, svc := range renderer.ConvertToService(s, pod) {
			project.Services[svc.Name] = svc
		}
	}
	for s, spec := range provider.digitalTwins {
		pods, err := builder.RenderDigitalTwin(provider, spec)
		if err != nil {
			log.Fatal(err)
		}
		for _, pod := range *pods {
			name := builder.WorkloadBase(s, pod.Annotations[builder.PropertyAnnotation], pod.Spec.Containers[0].Name)
			for _, svc := range renderer.ConvertToService(name, pod.Spec) {
				project.Services[svc.Name] = svc
			}
		}
	}
	// Compose starts every service at once, and a component that cannot reach the broker at
	// startup exits: every service waits for the broker, and is restarted if it exits anyway.
	for name, svc := range project.Services {
		if name == brokerServiceName {
			continue
		}
		svc.DependsOn = compose.DependsOnConfig{
			brokerServiceName: {Condition: compose.ServiceConditionHealthy, Required: true},
		}
		// Not every compose implementation waits for the condition above (and a broker can report
		// healthy before accepting connections): a component that exits because it could not reach
		// the broker is restarted, as Kubernetes would.
		svc.Restart = compose.RestartPolicyOnFailure
		project.Services[name] = svc
	}

	y, err := project.MarshalYAML()
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.OpenFile("docker-compose.yaml", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		log.Fatal(err)
	}
	_, err = f.Write(y)
	if err != nil {
		_ = f.Close()
		log.Fatal(err)
	}
	err = f.Close()
	if err != nil {
		log.Fatal(err)
	}
}
