package main

import (
	"fmt"

	"unibo-dslab-projects.github.io/dsddt/common/builder"
)

func main() {
	// 1. Read and parse all files
	provider := CreateStaticProvider()
	for s, spec := range provider.sources {
		pods := builder.RenderSource(provider, &spec)
		fmt.Println(s, pods)
	}
	for s, spec := range provider.digitalTwins {
		pods, err := builder.RenderDigitalTwin(provider, spec)
		fmt.Println(s, pods, err)
	}
	// 2. Resolve references
	// 3. Build docker-compose.yaml

}
