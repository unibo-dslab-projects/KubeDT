package controller

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
	"unibo-dslab-projects.github.io/dsddt/common"
)

// K8sConfigProvider resolves resources by name from the cluster, within a single namespace.
type K8sConfigProvider struct {
	ctx       context.Context
	client    client.Client
	namespace string
	broker    string
}

var _ common.ConfigProvider = K8sConfigProvider{}

func NewK8sConfigProvider(ctx context.Context, c client.Client, namespace, broker string) K8sConfigProvider {
	return K8sConfigProvider{ctx: ctx, client: c, namespace: namespace, broker: broker}
}

func (p K8sConfigProvider) key(name string) types.NamespacedName {
	return types.NamespacedName{Name: name, Namespace: p.namespace}
}

func (p K8sConfigProvider) GetDigitalTwin(name string) (*dsddtv1.DigitalTwin, error) {
	var dt dsddtv1.DigitalTwin
	if err := p.client.Get(p.ctx, p.key(name), &dt); err != nil {
		return nil, err
	}
	return &dt, nil
}

func (p K8sConfigProvider) GetTemplate(name string) (*dsddtv1.Template, error) {
	var template dsddtv1.Template
	if err := p.client.Get(p.ctx, p.key(name), &template); err != nil {
		return nil, err
	}
	return &template, nil
}

func (p K8sConfigProvider) GetSource(name string) (*dsddtv1.Source, error) {
	var source dsddtv1.Source
	if err := p.client.Get(p.ctx, p.key(name), &source); err != nil {
		return nil, err
	}
	return &source, nil
}

func (p K8sConfigProvider) GetSecret(name string) *corev1.Secret {
	var secret corev1.Secret
	if err := p.client.Get(p.ctx, p.key(name), &secret); err != nil {
		return nil
	}
	return &secret
}

func (p K8sConfigProvider) GetBrokerAddress() string {
	return p.broker
}
