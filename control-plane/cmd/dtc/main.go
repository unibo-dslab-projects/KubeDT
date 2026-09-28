package main

import (
	"log"
	"os"

	compose "github.com/compose-spec/compose-go/v2/types"
	"unibo-dslab-projects.github.io/dsddt/common/builder"
	"unibo-dslab-projects.github.io/dsddt/common/renderer"
)

func main() {
	provider := CreateStaticProvider()
	project := compose.Project{
		Services: make(compose.Services),
	}
	for s, spec := range provider.sources {
		pod := builder.RenderSource(provider, &spec)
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
			for _, svc := range renderer.ConvertToService(s, pod) {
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
