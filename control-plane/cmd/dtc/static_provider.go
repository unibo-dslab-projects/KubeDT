package main

import (
	"fmt"
	"os"
	"regexp"

	v1 "k8s.io/api/core/v1"
	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
)

func walk(base string) {
	content, _ := os.ReadDir(base)
	regex, _ := regexp.Compile(`\.ya?ml$`)
	for _, entry := range content {
		if entry.IsDir() {
			path := fmt.Sprintf("%s%c%s", base, os.PathSeparator, entry.Name())
			walk(path)
		} else if regex.MatchString(entry.Name()) {
			fmt.Printf("%s%c%s\n", base, os.PathSeparator, entry.Name())
		}
	}
}

type StaticProvider struct {
	digitalTwins map[string]dsddtv1.DigitalTwin
	templates    map[string]dsddtv1.Template
	sources      map[string]dsddtv1.Source
	// sinks map[string]dsddtv1.Sink
}

func (s StaticProvider) GetDigitalTwin(name string) (*dsddtv1.DigitalTwin, error) {
	if t, ok := s.digitalTwins[name]; ok {
		return &t, nil
	}

	return nil, fmt.Errorf("digitalTwin not found")
}

func (s StaticProvider) GetTemplate(name string) (*dsddtv1.Template, error) {
	if t, ok := s.templates[name]; ok {
		return &t, nil
	}

	return nil, fmt.Errorf("template not found")
}

func (s StaticProvider) GetSource(name string) (*dsddtv1.Source, error) {
	if t, ok := s.sources[name]; ok {
		return &t, nil
	}

	return nil, fmt.Errorf("digitalTwin not found")
}

func (s StaticProvider) GetSecret(name string) *v1.Secret {
	return nil
}

func CreateStaticProvider() StaticProvider {
	staticProvider := StaticProvider{}
	walk(".")
	return staticProvider
}
