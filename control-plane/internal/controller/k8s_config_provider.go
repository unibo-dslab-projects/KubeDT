package controller

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
	"unibo-dslab-projects.github.io/kubedt/common"
)

// K8sConfigProvider resolves resources by name from the cluster, within a single namespace.
type K8sConfigProvider struct {
	ctx       context.Context
	client    client.Client
	namespace string
	broker    string
	// secrets reads Secrets; the cached client when nil.
	secrets client.Reader
}

var _ common.ConfigProvider = K8sConfigProvider{}

func NewK8sConfigProvider(ctx context.Context, c client.Client, namespace, broker string) K8sConfigProvider {
	return K8sConfigProvider{ctx: ctx, client: c, namespace: namespace, broker: broker}
}

// WithSecretReader makes the provider read Secrets with r. Reading them through the manager's
// cached client would start an informer on every Secret in the cluster, which needs list and watch
// permissions on all of them; an uncached reader only needs get on the Secrets actually used.
func (p K8sConfigProvider) WithSecretReader(r client.Reader) K8sConfigProvider {
	p.secrets = r
	return p
}

func (p K8sConfigProvider) key(name string) types.NamespacedName {
	return types.NamespacedName{Name: name, Namespace: p.namespace}
}

func (p K8sConfigProvider) GetDigitalTwin(name string) (*kubedtv1.DigitalTwin, error) {
	var dt kubedtv1.DigitalTwin
	if err := p.client.Get(p.ctx, p.key(name), &dt); err != nil {
		return nil, err
	}
	return &dt, nil
}

func (p K8sConfigProvider) GetTemplate(name string) (*kubedtv1.Template, error) {
	var template kubedtv1.Template
	if err := p.client.Get(p.ctx, p.key(name), &template); err != nil {
		return nil, err
	}
	return &template, nil
}

func (p K8sConfigProvider) GetSource(name string) (*kubedtv1.Source, error) {
	var source kubedtv1.Source
	if err := p.client.Get(p.ctx, p.key(name), &source); err != nil {
		return nil, err
	}
	return &source, nil
}

func (p K8sConfigProvider) GetSecret(name string) (*corev1.Secret, error) {
	reader := p.secrets
	if reader == nil {
		reader = p.client
	}
	var secret corev1.Secret
	if err := reader.Get(p.ctx, p.key(name), &secret); err != nil {
		return nil, err
	}
	return &secret, nil
}

func (p K8sConfigProvider) GetBrokerAddress() string {
	return p.broker
}
