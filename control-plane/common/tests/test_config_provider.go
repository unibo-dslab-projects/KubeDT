package tests

import (
	"errors"

	corev1 "k8s.io/api/core/v1"
	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
)

type MockConfigProvider struct {
	digitalTwins map[string]dsddtv1.DigitalTwin
	templates    map[string]dsddtv1.Template
	sources      map[string]dsddtv1.Source
}

func (m MockConfigProvider) GetSecret(name string) *corev1.Secret {
	//TODO implement me
	panic("implement me")
}

func (m MockConfigProvider) GetBrokerAddress() string {
	return "vernemq:1883"
}

func (m MockConfigProvider) GetDigitalTwin(name string) (*dsddtv1.DigitalTwin, error) {
	if dt, ok := m.digitalTwins[name]; ok {
		return &dt, nil
	}
	return nil, errors.New("`DigitalTwin` not found")
}

func (m MockConfigProvider) GetTemplate(name string) (*dsddtv1.Template, error) {
	if t, ok := m.templates[name]; ok {
		return &t, nil
	}
	return nil, errors.New("`Template` not found")
}

func (m MockConfigProvider) GetSource(name string) (*dsddtv1.Source, error) {
	if s, ok := m.sources[name]; ok {
		return &s, nil
	}
	return nil, errors.New("`Source` not found")
}
