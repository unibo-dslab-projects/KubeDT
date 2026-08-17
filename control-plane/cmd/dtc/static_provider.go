package main

import (
	"fmt"
	"os"
	"regexp"
	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
)

func walk(base string) {
	content, _ := os.ReadDir(base);
	regex, _ := regexp.Compile(`\.ya?ml$`)
	for _, entry := range content {
		if entry.IsDir() {
			path := fmt.Sprintf("%s%c%s", base, os.PathSeparator, entry.Name())
			walk(path)
		} else if regex.MatchString(entry.Name()) {
			fmt.Printf("%s%c%s\n", base, os.PathSeparator, entry.Name());
		}
	}
}

type StaticProvider struct {
	digitalTwins map[string]dsddtv1.DigitalTwinSpec
	templates map[string]dsddtv1.TemplateSpec
	sources map[string]dsddtv1.SourceSpec
	// sinks map[string]dsddtv1.SinkSpec
}

func CreateStaticProvider() StaticProvider {
	staticProvider := StaticProvider {}
	walk(".")
	return staticProvider
}

