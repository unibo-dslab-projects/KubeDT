package common

import v1 "unibo-dslab-projects.github.io/dsddt/api/v1"

type ConfigProvider interface {
	GetDigitalTwin(name string) (v1.DigitalTwin, error)
	GetTemplate(name string) (v1.Template, error)
	GetSource(name string) (v1.Source, error)
}
