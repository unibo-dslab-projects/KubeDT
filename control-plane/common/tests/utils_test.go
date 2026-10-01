package tests

import (
	"testing"

	"k8s.io/utils/ptr"
	"unibo-dslab-projects.github.io/dsddt/common/builder"
	protoconfig "unibo-dslab-projects.github.io/dsddt/proto"
)

func TestSerializeForEnvVar(t *testing.T) {
	configBuilder := protoconfig.SourceConfiguration_builder{}
	configBuilder.Host = ptr.To("test")
	config := configBuilder.Build()

	res, err := builder.SerializeForEnvVar(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res != "CgR0ZXN0" {
		t.Errorf("expected %q, got %q", "CgR0ZXN0", res)
	}
}
