package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"

	"github.com/ghodss/yaml"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
)

func walk(base string, provider *StaticProvider) {
	content, _ := os.ReadDir(base)
	regex, _ := regexp.Compile(`\.ya?ml$`)
	for _, entry := range content {
		if entry.IsDir() {
			path := filepath.Join(base, entry.Name())
			walk(path, provider)
		} else if regex.MatchString(entry.Name()) {
			filename := filepath.Join(base, entry.Name())
			parseAndSave(filename, provider)
		}
	}
}

func parseAndSave(filename string, provider *StaticProvider) {
	file, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
		return
	}
	meta := metav1.TypeMeta{}
	err = yaml.Unmarshal(file, &meta)
	if err != nil {
		fmt.Printf("Skipping %s: %s\n", filename, err)
	}
	if meta.APIVersion == "kubedt.unibo-dslab-projects.github.io/v1" {
		switch meta.Kind {
		case "Template":
			template := kubedtv1.Template{}
			err := yaml.Unmarshal(file, &template)
			if err != nil {
				log.Fatal(err)
			}
			provider.templates[template.Name] = template
			break
		case "Source":
			source := kubedtv1.Source{}
			err := yaml.Unmarshal(file, &source)
			if err != nil {
				log.Fatal(err)
			}
			provider.sources[source.Name] = source
			break
		case "DigitalTwin":
			digitalTwin := kubedtv1.DigitalTwin{}
			err := yaml.Unmarshal(file, &digitalTwin)
			if err != nil {
				log.Fatal(err)
			}
			provider.digitalTwins[digitalTwin.Name] = digitalTwin
			break
		}
	} else {
		fmt.Printf("Skipping %s\n", filename)
	}
}

type StaticProvider struct {
	digitalTwins map[string]kubedtv1.DigitalTwin
	templates    map[string]kubedtv1.Template
	sources      map[string]kubedtv1.Source
	// sinks map[string]kubedtv1.Sink
}

func (s StaticProvider) GetDigitalTwin(name string) (*kubedtv1.DigitalTwin, error) {
	if t, ok := s.digitalTwins[name]; ok {
		return &t, nil
	}

	return nil, fmt.Errorf("digitalTwin not found")
}

func (s StaticProvider) GetTemplate(name string) (*kubedtv1.Template, error) {
	if t, ok := s.templates[name]; ok {
		return &t, nil
	}

	return nil, fmt.Errorf("template not found")
}

func (s StaticProvider) GetSource(name string) (*kubedtv1.Source, error) {
	if t, ok := s.sources[name]; ok {
		return &t, nil
	}

	return nil, fmt.Errorf("source not found")
}

func (s StaticProvider) GetSecret(name string) (*v1.Secret, error) {
	return nil, fmt.Errorf("secret %s: dtc does not read Secrets, give the value inline", name)
}

func (s StaticProvider) GetBrokerAddress() string {
	return fmt.Sprintf("%s:1883", brokerServiceName)
}

func CreateStaticProvider() StaticProvider {
	staticProvider := StaticProvider{
		digitalTwins: make(map[string]kubedtv1.DigitalTwin),
		templates:    make(map[string]kubedtv1.Template),
		sources:      make(map[string]kubedtv1.Source),
	}
	walk(".", &staticProvider)
	return staticProvider
}
