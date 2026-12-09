package builder

import "os"

const DigitalTwinImageRepository = "docker.io/eugeniotampieri/kubedt-"

// ImageTag is the tag used for the data plane images.
// It is overridden at build time via -ldflags with the git tag the control plane was built from.
var ImageTag = "latest"

// Environment variables that override, at run time, the repository prefix and the tag of
// the data plane images: e.g. `ghcr.io/unibo-dslab-projects/kubedt/kubedt-` and
// `<sha>-jvm` to deploy the JVM builds instead of the GraalVM native ones.
const (
	ImageRepositoryEnv = "KUBEDT_IMAGE_REPOSITORY"
	ImageTagEnv        = "KUBEDT_IMAGE_TAG"
)

func KubeDtImage(name string) string {
	repository := DigitalTwinImageRepository
	if r := os.Getenv(ImageRepositoryEnv); r != "" {
		repository = r
	}
	tag := ImageTag
	if t := os.Getenv(ImageTagEnv); t != "" {
		tag = t
	}
	return repository + name + ":" + tag
}
