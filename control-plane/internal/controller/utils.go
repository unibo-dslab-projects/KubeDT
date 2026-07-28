package controller

import (
	"context"
	"encoding/base64"
	"fmt"

	"google.golang.org/protobuf/proto"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"unibo-dslab-projects.github.io/dsddt/api/v1"
	protoconfig "unibo-dslab-projects.github.io/dsddt/proto"
)

const DSDDT_CONFIG_KEY = "DSDDT_CONFIG"
const DSDDT_TOPIC_KEY = "DSDDT_TOPIC"

func SerializeForEnvVar(pb proto.Message) (string, error) {
	bytes, err := proto.Marshal(pb)
	if err != nil {
		return "", err
	}
	result := base64.URLEncoding.EncodeToString(bytes)
	return result, nil
}

func sourceBaseTopic(src *v1.Source) string {
	return fmt.Sprintf("%s/%s", src.Namespace, src.UID)
}

func computedPropertiesBaseTopic(dt *v1.DigitalTwin) string {
	return fmt.Sprintf("%s/%s/computed", dt.Namespace, dt.UID)
}

func mapSourceConfiguration(src *v1.Source) []*protoconfig.SourceConfiguration_Property {
	properties := make([]*protoconfig.SourceConfiguration_Property, 0)
	for _, p := range src.Spec.Provides {
		properties = append(properties, protoconfig.SourceConfiguration_Property_builder{
			Name: &p.Name,
			Type: p.Type.ToAst().ToProtobuf(),
		}.Build())
	}
	return properties
}

func mapParsingStrategy(strategy v1.ParsingStrategy) *protoconfig.ParsingStrategy {
	switch strategy {
	case v1.JsonObject:
		s := protoconfig.ParsingStrategy_JSON_OBJECT
		return &s
	case v1.SingleValue:
		s := protoconfig.ParsingStrategy_SINGLE_VALUE
		return &s
	}
	return nil
}

// upsertDeployment creates the Deployment if it does not exist, or updates it if it does.
func upsertDeployment(ctx context.Context, c client.Client, desired *appsv1.Deployment) error {
	var existing appsv1.Deployment
	err := c.Get(ctx, types.NamespacedName{Name: desired.Name, Namespace: desired.Namespace}, &existing)
	if apierrors.IsNotFound(err) {
		return c.Create(ctx, desired)
	}
	if err != nil {
		return err
	}
	existing.Spec = desired.Spec
	return c.Update(ctx, &existing)
}

// upsertCronJob creates the CronJob if it does not exist, or updates it if it does.
func upsertCronJob(ctx context.Context, c client.Client, desired *batchv1.CronJob) error {
	var existing batchv1.CronJob
	err := c.Get(ctx, types.NamespacedName{Name: desired.Name, Namespace: desired.Namespace}, &existing)
	if apierrors.IsNotFound(err) {
		return c.Create(ctx, desired)
	}
	if err != nil {
		return err
	}
	existing.Spec = desired.Spec
	return c.Update(ctx, &existing)
}
