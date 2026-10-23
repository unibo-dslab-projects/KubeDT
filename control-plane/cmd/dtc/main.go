package main

import (
	"log"
	"os"

	compose "github.com/compose-spec/compose-go/v2/types"
	"unibo-dslab-projects.github.io/dsddt/common/builder"
	"unibo-dslab-projects.github.io/dsddt/common/renderer"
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
	project.Services[brokerServiceName] = compose.ServiceConfig{
		Name:  brokerServiceName,
		Image: brokerComposeImage,
		Environment: compose.MappingWithEquals{
			"DOCKER_VERNEMQ_ALLOW_ANONYMOUS": &brokerEnv,
			"DOCKER_VERNEMQ_ACCEPT_EULA":     &eula,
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
