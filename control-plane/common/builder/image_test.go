package builder

import "testing"

func TestKubeDtImage(t *testing.T) {
	t.Setenv(ImageRepositoryEnv, "")
	t.Setenv(ImageTagEnv, "")
	if got, want := KubeDtImage("mqtt"), DigitalTwinImageRepository+"mqtt:"+ImageTag; got != want {
		t.Errorf("default: got %q, want %q", got, want)
	}
	t.Setenv(ImageRepositoryEnv, "ghcr.io/o/r/kubedt-")
	t.Setenv(ImageTagEnv, "abc-jvm")
	if got, want := KubeDtImage("mqtt"), "ghcr.io/o/r/kubedt-mqtt:abc-jvm"; got != want {
		t.Errorf("overridden: got %q, want %q", got, want)
	}
}
