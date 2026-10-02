package builder

const DigitalTwinImageRepository = "docker.io/eugeniotampieri/kubedt-"

// ImageTag is the tag used for the data plane images.
// It is overridden at build time via -ldflags with the git tag the control plane was built from.
var ImageTag = "latest"

func KubeDtImage(name string) string {
	return DigitalTwinImageRepository + name + ":" + ImageTag
}
