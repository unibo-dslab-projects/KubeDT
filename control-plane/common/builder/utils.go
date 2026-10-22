package builder

import (
	"encoding/base64"
	"fmt"

	"google.golang.org/protobuf/proto"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v1 "unibo-dslab-projects.github.io/dsddt/api/v1"
	protoconfig "unibo-dslab-projects.github.io/dsddt/proto"
)

const DSDDT_CONFIG_KEY = "DSDDT_CONFIG"
const DSDDT_TOPIC_KEY = "DSDDT_TOPIC"
const DSDDT_BROKER_KEY = "DSDDT_BROKER"

func mapSourceConfiguration(src *v1.SourceSpec) []*protoconfig.SourceConfiguration_Property {
	properties := make([]*protoconfig.SourceConfiguration_Property, 0)
	for _, p := range src.Provides {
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

func SerializeForEnvVar(pb proto.Message) (string, error) {
	bytes, err := proto.Marshal(pb)
	if err != nil {
		return "", err
	}
	result := base64.URLEncoding.EncodeToString(bytes)
	return result, nil
}

func getUIDorName(meta metav1.ObjectMeta) string {
	if meta.UID == "" {
		return meta.Name
	}
	return string(meta.UID)
}

func computedPropertiesBaseTopic(dt *v1.DigitalTwin) string {
	return fmt.Sprintf("%s/%s/computed", dt.Namespace, getUIDorName(dt.ObjectMeta))
}

func sourceBaseTopic(src *v1.Source) string {
	return fmt.Sprintf("%s/%s", src.Namespace, getUIDorName(src.ObjectMeta))
}
