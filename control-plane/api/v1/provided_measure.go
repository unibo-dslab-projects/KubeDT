package v1

type ProvidedMeasure struct {
	Name string    `json:"name"`
	Unit string    `json:"unit"`
	Type ValueType `json:"type"`
}
