package common

import (
	corev1 "k8s.io/api/core/v1"
	v1 "unibo-dslab-projects.github.io/kubedt/api/v1"
)

type ConfigProvider interface {
	GetDigitalTwin(name string) (*v1.DigitalTwin, error)
	GetTemplate(name string) (*v1.Template, error)
	GetSource(name string) (*v1.Source, error)
	// GetSecret returns the named Secret, or an error if it cannot be read (e.g. it does not exist).
	GetSecret(name string) (*corev1.Secret, error)
	// GetBrokerAddress returns the host:port of the MQTT broker that components connect to.
	GetBrokerAddress() string
}
