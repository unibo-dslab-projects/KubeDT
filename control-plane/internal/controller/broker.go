package controller

import (
	"fmt"
	"os"
	"strings"
)

// The broker itself is deployed with the operator (config/broker); the operator only needs its
// address, which the manifests pass explicitly (see cmd/manager). These are the fallback.
const (
	verneMQName = "vernemq"
	verneMQPort = 1883

	serviceAccountNamespaceFile = "/var/run/secrets/kubernetes.io/serviceaccount/namespace"
)

// ControllerNamespace returns the namespace the controller is running in, read from the
// service account namespace file. It falls back to "default" when running outside the cluster.
func ControllerNamespace() string {
	if data, err := os.ReadFile(serviceAccountNamespaceFile); err == nil {
		if ns := strings.TrimSpace(string(data)); ns != "" {
			return ns
		}
	}
	return "default"
}

// BrokerAddress returns the in-cluster host:port of the VerneMQ Service in the given namespace.
func BrokerAddress(namespace string) string {
	return fmt.Sprintf("%s.%s.svc.cluster.local:%d", verneMQName, namespace, verneMQPort)
}
