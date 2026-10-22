package common

import (
	corev1 "k8s.io/api/core/v1"
	v1 "unibo-dslab-projects.github.io/dsddt/api/v1"
)

type ConfigProvider interface {
	GetDigitalTwin(name string) (*v1.DigitalTwin, error)
	GetTemplate(name string) (*v1.Template, error)
	GetSource(name string) (*v1.Source, error)
	GetSecret(name string) *corev1.Secret
	// GetBrokerAddress returns the host:port of the MQTT broker that components connect to.
	GetBrokerAddress() string
}
