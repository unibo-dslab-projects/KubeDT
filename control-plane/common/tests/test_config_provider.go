package tests

import (
	"errors"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
)

type MockConfigProvider struct {
	digitalTwins map[string]kubedtv1.DigitalTwin
	templates    map[string]kubedtv1.Template
	sources      map[string]kubedtv1.Source
	secrets      map[string]corev1.Secret
}

func (m MockConfigProvider) GetSecret(name string) (*corev1.Secret, error) {
	if secret, ok := m.secrets[name]; ok {
		return &secret, nil
	}
	return nil, apierrors.NewNotFound(corev1.Resource("secrets"), name)
}

func (m MockConfigProvider) GetBrokerAddress() string {
	return "vernemq:1883"
}

func (m MockConfigProvider) GetDigitalTwin(name string) (*kubedtv1.DigitalTwin, error) {
	if dt, ok := m.digitalTwins[name]; ok {
		return &dt, nil
	}
	return nil, errors.New("`DigitalTwin` not found")
}

func (m MockConfigProvider) GetTemplate(name string) (*kubedtv1.Template, error) {
	if t, ok := m.templates[name]; ok {
		return &t, nil
	}
	return nil, errors.New("`Template` not found")
}

func (m MockConfigProvider) GetSource(name string) (*kubedtv1.Source, error) {
	if s, ok := m.sources[name]; ok {
		return &s, nil
	}
	return nil, errors.New("`Source` not found")
}
