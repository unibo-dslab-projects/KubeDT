package controller

import (
	"context"
	"strings"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
)

// Field indexes on DigitalTwins, used to find the twins a changed object affects: a twin is
// rendered from its Template, the Sources filling its slots and the twins it includes, so it must
// be re-rendered when any of them changes (a recreated Source, for instance, gets a new UID and
// therefore new topics).
const (
	twinTemplateKey = "spec.template.name"
	twinSourcesKey  = "spec.template.with.sources"
	twinIncludesKey = "spec.includes"
)

// twinIndexes are the field indexes used by the dependency watches.
var twinIndexes = map[string]client.IndexerFunc{
	twinTemplateKey: func(o client.Object) []string {
		return []string{o.(*kubedtv1.DigitalTwin).Spec.Template.Name}
	},
	twinSourcesKey: func(o client.Object) []string {
		return referencedSources(o.(*kubedtv1.DigitalTwin))
	},
	twinIncludesKey: func(o client.Object) []string {
		return o.(*kubedtv1.DigitalTwin).Spec.Includes
	},
}

// indexTwinDependencies registers twinIndexes.
func indexTwinDependencies(ctx context.Context, indexer client.FieldIndexer) error {
	for key, index := range twinIndexes {
		if err := indexer.IndexField(ctx, &kubedtv1.DigitalTwin{}, key, index); err != nil {
			return err
		}
	}
	return nil
}

// referencedSources returns the names of the Sources filling the twin's slots: '<source>' or
// '<source>/<measure>', as opposed to 'includes/<twin>.<property>'.
func referencedSources(twin *kubedtv1.DigitalTwin) []string {
	var sources []string
	for _, identifier := range twin.Spec.Template.With {
		if name, _, _ := strings.Cut(identifier, "/"); name != "" && name != "includes" {
			sources = append(sources, name)
		}
	}
	return sources
}

// twinsBy returns a handler mapping a changed object to the twins in its namespace whose field
// index key contains the object's name.
func twinsBy(c client.Client, key string) func(context.Context, client.Object) []reconcile.Request {
	return func(ctx context.Context, o client.Object) []reconcile.Request {
		var twins kubedtv1.DigitalTwinList
		if err := c.List(ctx, &twins, client.InNamespace(o.GetNamespace()), client.MatchingFields{key: o.GetName()}); err != nil {
			ctrl.LoggerFrom(ctx).Error(err, "Failed to list the DigitalTwins affected by a change", "object", o.GetName())
			return nil
		}
		requests := make([]reconcile.Request, 0, len(twins.Items))
		for _, twin := range twins.Items {
			requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&twin)})
		}
		return requests
	}
}
