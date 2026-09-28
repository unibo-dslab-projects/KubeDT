package renderer

import (
	"fmt"

	compose "github.com/compose-spec/compose-go/v2/types"
	v1 "k8s.io/api/core/v1"
)

func ConvertToService(name string, pod v1.PodSpec) []compose.ServiceConfig {
	result := []compose.ServiceConfig{}
	for _, c := range pod.Containers {
		env := compose.MappingWithEquals{}
		for _, e := range c.Env {
			env[e.Name] = &e.Value
		}
		result = append(result, compose.ServiceConfig{
			Name:        fmt.Sprintf("%s-%s", name, c.Name),
			Image:       c.Image,
			Environment: env,
		})
	}
	return result
}
