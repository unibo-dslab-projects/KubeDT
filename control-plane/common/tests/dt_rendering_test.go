
package tests

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
	"unibo-dslab-projects.github.io/dsddt/common/renderer"
)

func TestUnfilledSlotErrors(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name: "speed",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind: dsddtv1.SourceSlot,
							},
						},
					},
				},
			},
		},
		sources: map[string]dsddtv1.Source{
			"example": dsddtv1.Source{
				ObjectMeta: metav1.ObjectMeta{
					Name: "example",
				},
			},
		},
	}

	dtName := "example-dt"

	twin := dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{
			Name: dtName,
		},
		Spec: dsddtv1.DigitalTwinSpec{
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
				},
			},
		},
	}

	_, err := renderer.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Errorf("expecting error due to unfilled slot")
	}
}

func TestUnknownSourcePropertyReferencingCausesError(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name: "speed",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind: dsddtv1.SourceSlot,
							},
						},
					},
				},
			},
		},
		sources: map[string]dsddtv1.Source{
			"example": dsddtv1.Source{
				ObjectMeta: metav1.ObjectMeta{
					Name: "example",
				},
			},
		},
	}

	dtName := "example-dt"

	twin := dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{
			Name: dtName,
		},
		Spec: dsddtv1.DigitalTwinSpec{
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
					"speed": "example/speed",
				},
			},
		},
	}

	_, err := renderer.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected an error due to a non-existing reference")
	}

}

func TestUnknownSourceReferenced(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name: "speed",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind: dsddtv1.SourceSlot,
								Type: dsddtv1.FloatType,
							},
						},
					},
				},
			},
		},
		sources: map[string]dsddtv1.Source{
		},
	}

	dtName := "example-dt"

	twin := dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{
			Name: dtName,
		},
		Spec: dsddtv1.DigitalTwinSpec{
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
					"speed": "example/speed",
				},
			},
		},
	}

	_, err := renderer.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestSimpleDigitalTwin(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name: "speed",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind: dsddtv1.SourceSlot,
								Type: dsddtv1.FloatType,
							},
						},
					},
				},
			},
		},
		sources: map[string]dsddtv1.Source{
			"example": dsddtv1.Source{
				ObjectMeta: metav1.ObjectMeta{
					Name: "example",
				},
				Spec: dsddtv1.SourceSpec{
					Provides: []dsddtv1.ProvidedMeasure{
						dsddtv1.ProvidedMeasure{
							Name: "speed",
							Unit: "m/s",
							Type: dsddtv1.FloatType,
						},
					},
				},
			},
		},
	}

	dtName := "example-dt"

	twin := dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{
			Name: dtName,
		},
		Spec: dsddtv1.DigitalTwinSpec{
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
					"speed": "example/speed",
				},
			},
		},
	}

	expected := &[]v1.PodSpec{
		v1.PodSpec{
			Containers: []v1.Container{
				{
					Name:  "digitaltwin",
					Image: "busybox:1.36",
					Env: []v1.EnvVar{
						{
							Name:  renderer.DSDDT_CONFIG_KEY,
							Value: "ChcKBXNwZWVkEg4vZXhhbXBsZS9zcGVlZA==",
						},
					},
				},
			},
		},
	}
	actual, err := renderer.RenderDigitalTwin(&mockProvider, twin)

	if err != nil {
		t.Errorf("twin rendering error: %s", err)
		return
	}

	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Errorf("users differ (-want +got):\n%s", diff)
	}
}

func TestSourceTypeMismatch(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name: "speed",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind: dsddtv1.SourceSlot,
								Type: dsddtv1.FloatType,
							},
						},
					},
				},
			},
		},
		sources: map[string]dsddtv1.Source{
			"example": dsddtv1.Source{
				ObjectMeta: metav1.ObjectMeta{
					Name: "example",
				},
				Spec: dsddtv1.SourceSpec{
					Provides: []dsddtv1.ProvidedMeasure{
						dsddtv1.ProvidedMeasure{
							Name: "speed",
							Unit: "m/s",
							Type: dsddtv1.IntType,
						},
					},
				},
			},
		},
	}

	dtName := "example-dt"

	twin := dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{
			Name: dtName,
		},
		Spec: dsddtv1.DigitalTwinSpec{
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
					"speed": "example/speed",
				},
			},
		},
	}

	_, err := renderer.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestInvalidSourceIdentifier(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name: "speed",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind: dsddtv1.SourceSlot,
								Type: dsddtv1.FloatType,
							},
						},
					},
				},
			},
		},
		sources: map[string]dsddtv1.Source{
		},
	}

	dtName := "example-dt"

	twin := dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{
			Name: dtName,
		},
		Spec: dsddtv1.DigitalTwinSpec{
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
					"speed": "example/speed/fail",
				},
			},
		},
	}

	_, err := renderer.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}
