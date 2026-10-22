package tests

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
	"unibo-dslab-projects.github.io/dsddt/common/builder"
)

var basicTemplate = dsddtv1.Template{
	Spec: dsddtv1.TemplateSpec{
		Properties: []dsddtv1.TemplateProperties{
			dsddtv1.TemplateProperties{
				Name:    "speed",
				Exposed: true,
				Source: &dsddtv1.PropertySource{
					Kind: dsddtv1.SourceSlot,
					Type: dsddtv1.FloatType,
				},
			},
		},
	},
}

func TestUnfilledSlotErrors(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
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
				With: map[string]string{},
			},
		},
	}

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Errorf("expecting error due to unfilled slot")
	}
}

func TestUnknownSourcePropertyReferencingCausesError(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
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

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected an error due to a non-existing reference")
	}

}

func TestUnknownSourceReferenced(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
		},
		sources: map[string]dsddtv1.Source{},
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

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestSimpleDigitalTwin(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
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

	expected := &[]v1.PodTemplateSpec{
		{
			ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"template": "basic"}},
			Spec: v1.PodSpec{Containers: []v1.Container{
				{
					Name:  "digitaltwin",
					Image: builder.KubeDtImage("digitaltwin"),
					Env: []v1.EnvVar{
						{
							Name:  builder.DSDDT_CONFIG_KEY,
							Value: "ChcKBXNwZWVkEg4vZXhhbXBsZS9zcGVlZA==",
						},
						{
							Name:  builder.DSDDT_BROKER_KEY,
							Value: "vernemq:1883",
						},
					},
				},
			}},
		},
	}
	actual, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err != nil {
		t.Errorf("twin rendering error: %s", err)
		return
	}

	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Errorf("pods differ (-want +got):\n%s", diff)
	}
}

func TestSourceTypeMismatch(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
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

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestInvalidSourceIdentifier(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
		},
		sources: map[string]dsddtv1.Source{},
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

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestUnknownDTIncluded(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
		},
		sources: map[string]dsddtv1.Source{},
	}

	dtName := "example-dt"

	twin := dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{
			Name: dtName,
		},
		Spec: dsddtv1.DigitalTwinSpec{
			Includes: []string{
				"other",
			},
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
					"speed": "includes/other.speed",
				},
			},
		},
	}

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

// TODO: forbid also a -> b -> a
func TestInclusionLoopForbiddenDirectLoop(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
		},
		sources: map[string]dsddtv1.Source{},
		digitalTwins: map[string]dsddtv1.DigitalTwin{
			"other": dsddtv1.DigitalTwin{
				ObjectMeta: metav1.ObjectMeta{
					Name: "other",
				},
				Spec: dsddtv1.DigitalTwinSpec{
					Includes: []string{
						"other",
					},
					Template: dsddtv1.TwinTemplate{
						Name: "basic",
						With: map[string]string{
							"speed": "example/speed",
						},
					},
				},
			},
		},
	}

	twin := mockProvider.digitalTwins["other"]
	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestReferencedButNotIncludedDT(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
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
		digitalTwins: map[string]dsddtv1.DigitalTwin{
			"other": dsddtv1.DigitalTwin{
				ObjectMeta: metav1.ObjectMeta{
					Name: "other",
				},
				Spec: dsddtv1.DigitalTwinSpec{
					Template: dsddtv1.TwinTemplate{
						Name: "basic",
						With: map[string]string{
							"speed": "example/speed",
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
			Includes: []string{
				"other",
			},
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
					"speed": "includes/others.speed",
				},
			},
		},
	}

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestReferencedDTDoesNotExposeMeasure(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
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
		digitalTwins: map[string]dsddtv1.DigitalTwin{
			"other": dsddtv1.DigitalTwin{
				ObjectMeta: metav1.ObjectMeta{
					Name: "other",
				},
				Spec: dsddtv1.DigitalTwinSpec{
					Template: dsddtv1.TwinTemplate{
						Name: "basic",
						With: map[string]string{
							"speed": "example/speed",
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
			Includes: []string{
				"other",
			},
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
					"speed": "includes/other.current_speed",
				},
			},
		},
	}

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestReferencedDTTypeMismatch(t *testing.T) {
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": basicTemplate,
			"other": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name:    "speed_kmh",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind: dsddtv1.SourceSlot,
								Type: dsddtv1.IntType,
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
							Unit: "km/h",
							Type: dsddtv1.IntType,
						},
					},
				},
			},
		},
		digitalTwins: map[string]dsddtv1.DigitalTwin{
			"other": dsddtv1.DigitalTwin{
				ObjectMeta: metav1.ObjectMeta{
					Name: "other",
				},
				Spec: dsddtv1.DigitalTwinSpec{
					Template: dsddtv1.TwinTemplate{
						Name: "other",
						With: map[string]string{
							"speed_kmh": "example/speed",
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
			Includes: []string{
				"other",
			},
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{
					"speed": "includes/other.speed_kmh",
				},
			},
		},
	}

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestDeclaredActualExpressionTypeMismatch(t *testing.T) {
	expression := "{{speed_kmh}} > 50"

	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name:    "speed_kmh",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind: dsddtv1.SourceSlot,
								Type: dsddtv1.IntType,
							},
						},
						dsddtv1.TemplateProperties{
							Name:    "speed_over_limit",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind:       dsddtv1.SourceExpression,
								Expression: &expression,
								Type:       dsddtv1.IntType,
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
							Unit: "km/h",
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
					"speed_kmh": "example/speed",
				},
			},
		},
	}

	_, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err == nil {
		t.Error("expected error")
	}
}

func TestExternalLogicPrependsRequestedPod(t *testing.T) {
	image := "docker.io/eugeniotampieri/kubedt-digitaltwin:latest"

	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name:    "speed",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind:  dsddtv1.SourceExternalLogic,
								Type:  dsddtv1.FloatType,
								Image: &image,
							},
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
			},
		},
	}

	actual, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err != nil {
		t.Errorf("error while rendering DT %s", err)
		return
	}

	expected := v1.PodSpec{Containers: []v1.Container{v1.Container{
		Name:  fmt.Sprintf("%s-speed-logic", dtName),
		Image: image,
		Env: []v1.EnvVar{
			v1.EnvVar{
				Name:  builder.DSDDT_TOPIC_KEY,
				Value: fmt.Sprintf("/%s/computed/speed", dtName),
			},
			v1.EnvVar{
				Name:  builder.DSDDT_CONFIG_KEY,
				Value: "TODO",
			},
			v1.EnvVar{
				Name:  builder.DSDDT_BROKER_KEY,
				Value: "vernemq:1883",
			},
		},
	}}}
	if diff := cmp.Diff(expected, (*actual)[0].Spec); diff != "" {
		t.Errorf("pods differ (-want +got):\n%s", diff)
	}
	expectedLabels := map[string]string{"template": "basic", "property": "speed"}
	if diff := cmp.Diff(expectedLabels, (*actual)[0].Labels); diff != "" {
		t.Errorf("labels differ (-want +got):\n%s", diff)
	}
}

func TestExpressionPrependsEvaluatorPod(t *testing.T) {
	expression := "{{speed_kmh}} > 50"
	mockProvider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{
			"basic": dsddtv1.Template{
				Spec: dsddtv1.TemplateSpec{
					Properties: []dsddtv1.TemplateProperties{
						dsddtv1.TemplateProperties{
							Name:    "speed_kmh",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind: dsddtv1.SourceSlot,
								Type: dsddtv1.IntType,
							},
						},
						dsddtv1.TemplateProperties{
							Name:    "speed_over_limit",
							Exposed: true,
							Source: &dsddtv1.PropertySource{
								Kind:       dsddtv1.SourceExpression,
								Expression: &expression,
								Type:       dsddtv1.BooleanType,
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
							Unit: "km/h",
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
					"speed_kmh": "example/speed",
				},
			},
		},
	}

	actual, err := builder.RenderDigitalTwin(&mockProvider, twin)

	if err != nil {
		t.Errorf("error while rendering DT %s", err)
		return
	}

	expected := v1.PodSpec{Containers: []v1.Container{v1.Container{
		Name:  fmt.Sprintf("%s-speed_over_limit-evaluator", dtName),
		Image: builder.KubeDtImage("application"),
		Env: []v1.EnvVar{
			v1.EnvVar{
				Name:  builder.DSDDT_CONFIG_KEY,
				Value: "CiEIAhIdEhsIBBIPCAAiCwoJc3BlZWRfa21oGgYIABoCCDISGwoJc3BlZWRfa21oEg4vZXhhbXBsZS9zcGVlZA==",
			},
			v1.EnvVar{
				Name:  builder.DSDDT_TOPIC_KEY,
				Value: fmt.Sprintf("/%s/computed/speed_over_limit", dtName),
			},
			v1.EnvVar{
				Name:  builder.DSDDT_BROKER_KEY,
				Value: "vernemq:1883",
			},
		},
	}}}
	if diff := cmp.Diff(expected, (*actual)[0].Spec); diff != "" {
		t.Errorf("pods differ (-want +got):\n%s", diff)
	}
	expectedLabels := map[string]string{"template": "basic", "property": "speed_over_limit"}
	if diff := cmp.Diff(expectedLabels, (*actual)[0].Labels); diff != "" {
		t.Errorf("labels differ (-want +got):\n%s", diff)
	}
}

// includingTwin is a twin with the basic template, filled from the "example" Source, that includes others.
func includingTwin(name string, includes ...string) dsddtv1.DigitalTwin {
	return dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: dsddtv1.DigitalTwinSpec{
			Includes: includes,
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{"speed": "example/speed"},
			},
		},
	}
}

func inclusionProvider(twins ...dsddtv1.DigitalTwin) MockConfigProvider {
	provider := MockConfigProvider{
		templates: map[string]dsddtv1.Template{"basic": basicTemplate},
		sources: map[string]dsddtv1.Source{
			"example": {
				ObjectMeta: metav1.ObjectMeta{Name: "example"},
				Spec: dsddtv1.SourceSpec{
					Provides: []dsddtv1.ProvidedMeasure{{Name: "speed", Unit: "m/s", Type: dsddtv1.FloatType}},
				},
			},
		},
		digitalTwins: map[string]dsddtv1.DigitalTwin{},
	}
	for _, twin := range twins {
		provider.digitalTwins[twin.Name] = twin
	}
	return provider
}

func TestInclusionLoopForbiddenIndirectLoop(t *testing.T) {
	provider := inclusionProvider(
		includingTwin("a", "b"),
		includingTwin("b", "c"),
		includingTwin("c", "a"),
	)

	_, err := builder.RenderDigitalTwin(&provider, provider.digitalTwins["a"])

	if err == nil {
		t.Fatal("expected error")
	}
	if want := "a -> b -> c -> a"; !strings.Contains(err.Error(), want) {
		t.Errorf("error %q does not name the cycle %q", err, want)
	}
}

func TestInclusionLoopReachedThroughAnotherTwin(t *testing.T) {
	// "a" is not part of the cycle, but resolving it reaches the cycle b -> c -> b.
	provider := inclusionProvider(
		includingTwin("a", "b"),
		includingTwin("b", "c"),
		includingTwin("c", "b"),
	)

	_, err := builder.RenderDigitalTwin(&provider, provider.digitalTwins["a"])

	if err == nil {
		t.Fatal("expected error")
	}
	if want := "b -> c -> b"; !strings.Contains(err.Error(), want) {
		t.Errorf("error %q does not name the cycle %q", err, want)
	}
}

func TestSharedInclusionIsNotALoop(t *testing.T) {
	// a includes b and c, which both include d: d is reached twice, but there is no cycle.
	provider := inclusionProvider(
		includingTwin("a", "b", "c"),
		includingTwin("b", "d"),
		includingTwin("c", "d"),
		includingTwin("d"),
	)

	if _, err := builder.RenderDigitalTwin(&provider, provider.digitalTwins["a"]); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}

// slotTwin is a twin with the basic template whose "speed" slot is filled by identifier.
func slotTwin(identifier string) dsddtv1.DigitalTwin {
	return dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{Name: "slot-dt"},
		Spec: dsddtv1.DigitalTwinSpec{
			Template: dsddtv1.TwinTemplate{
				Name: "basic",
				With: map[string]string{"speed": identifier},
			},
		},
	}
}

func TestMalformedSlotIdentifiersAreErrorsNotPanics(t *testing.T) {
	provider := inclusionProvider()
	for _, identifier := range []string{"", "includes", "includes/", "includes/foo", "includes/.speed", "includes/foo.", "example/", "/speed", "includes/a/b.c"} {
		t.Run(identifier, func(t *testing.T) {
			if _, err := builder.RenderDigitalTwin(&provider, slotTwin(identifier)); err == nil {
				t.Errorf("expected an error for %q", identifier)
			}
		})
	}
}

func TestBareSourceWithOneMeasureUsesIt(t *testing.T) {
	provider := inclusionProvider()
	pods, err := builder.RenderDigitalTwin(&provider, slotTwin("example"))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	withMeasure, err := builder.RenderDigitalTwin(&provider, slotTwin("example/speed"))
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if diff := cmp.Diff(withMeasure, pods); diff != "" {
		t.Errorf("'example' should render like 'example/speed' (-want +got):\n%s", diff)
	}
}

func TestBareSourceWithSeveralMeasuresIsAmbiguous(t *testing.T) {
	provider := inclusionProvider()
	source := provider.sources["example"]
	source.Spec.Provides = append(source.Spec.Provides, dsddtv1.ProvidedMeasure{Name: "rpm", Type: dsddtv1.FloatType})
	provider.sources["example"] = source

	_, err := builder.RenderDigitalTwin(&provider, slotTwin("example"))
	if err == nil || !strings.Contains(err.Error(), "pick one") {
		t.Errorf("expected an ambiguity error, got %v", err)
	}
}

func TestIncludedTwinNameMayContainDots(t *testing.T) {
	provider := inclusionProvider(includingTwin("room.a"))
	twin := slotTwin("includes/room.a.speed")
	twin.Spec.Includes = []string{"room.a"}
	if _, err := builder.RenderDigitalTwin(&provider, twin); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}

func TestPropertyWithoutSourceIsAnError(t *testing.T) {
	provider := inclusionProvider()
	provider.templates["basic"] = dsddtv1.Template{
		ObjectMeta: metav1.ObjectMeta{Name: "basic"},
		Spec: dsddtv1.TemplateSpec{
			Properties: []dsddtv1.TemplateProperties{{Name: "speed", Exposed: true}},
		},
	}

	_, err := builder.RenderDigitalTwin(&provider, slotTwin("example/speed"))
	if err == nil || !strings.Contains(err.Error(), "has no source") {
		t.Errorf("expected a missing-source error, got %v", err)
	}
}

// stringProvider has a Source "state" providing a String measure, and a Template "labelled" with a
// String slot "state" plus, if expression is not empty, an Expression property "derived" of type typ.
func stringProvider(expression string, typ dsddtv1.ValueType) MockConfigProvider {
	provider := inclusionProvider()
	provider.sources["state"] = dsddtv1.Source{
		ObjectMeta: metav1.ObjectMeta{Name: "state"},
		Spec: dsddtv1.SourceSpec{
			Provides: []dsddtv1.ProvidedMeasure{{Name: "state", Type: dsddtv1.StringType}},
		},
	}
	properties := []dsddtv1.TemplateProperties{{
		Name:    "state",
		Exposed: true,
		Source:  &dsddtv1.PropertySource{Kind: dsddtv1.SourceSlot, Type: dsddtv1.StringType},
	}}
	if expression != "" {
		properties = append(properties, dsddtv1.TemplateProperties{
			Name:    "derived",
			Exposed: true,
			Source:  &dsddtv1.PropertySource{Kind: dsddtv1.SourceExpression, Expression: &expression, Type: typ},
		})
	}
	provider.templates["labelled"] = dsddtv1.Template{
		ObjectMeta: metav1.ObjectMeta{Name: "labelled"},
		Spec:       dsddtv1.TemplateSpec{Properties: properties},
	}
	return provider
}

func stringTwin() dsddtv1.DigitalTwin {
	return dsddtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{Name: "string-dt"},
		Spec: dsddtv1.DigitalTwinSpec{
			Template: dsddtv1.TwinTemplate{Name: "labelled", With: map[string]string{"state": "state/state"}},
		},
	}
}

func TestStringSlotRenders(t *testing.T) {
	provider := stringProvider("", "")
	if _, err := builder.RenderDigitalTwin(&provider, stringTwin()); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}

func TestStringExpressionPropertyIsAnError(t *testing.T) {
	provider := stringProvider("{{state}}", dsddtv1.StringType)
	_, err := builder.RenderDigitalTwin(&provider, stringTwin())
	if err == nil || !strings.Contains(err.Error(), "cannot have type String") {
		t.Errorf("expected a String expression error, got %v", err)
	}
}

func TestStringVariableInArithmeticIsATypeError(t *testing.T) {
	provider := stringProvider("{{state}} + 1", dsddtv1.IntType)
	if _, err := builder.RenderDigitalTwin(&provider, stringTwin()); err == nil {
		t.Error("expected a type error")
	}
}

func TestPropertyMissingWhatItsKindNeedsIsAnError(t *testing.T) {
	for name, source := range map[string]*dsddtv1.PropertySource{
		"Expression without expression": {Kind: dsddtv1.SourceExpression, Type: dsddtv1.FloatType},
		"ExternalLogic without image":   {Kind: dsddtv1.SourceExternalLogic, Type: dsddtv1.FloatType},
	} {
		t.Run(name, func(t *testing.T) {
			provider := inclusionProvider()
			template := provider.templates["basic"]
			template.Spec.Properties = append(slices.Clone(template.Spec.Properties),
				dsddtv1.TemplateProperties{Name: "derived", Exposed: true, Source: source})
			provider.templates["basic"] = template

			if _, err := builder.RenderDigitalTwin(&provider, slotTwin("example/speed")); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestIncludedTwinOnlyOffersExposedProperties(t *testing.T) {
	provider := inclusionProvider(includingTwin("inner"))
	twin := slotTwin("includes/inner.speed")
	twin.Spec.Includes = []string{"inner"}

	if _, err := builder.RenderDigitalTwin(&provider, twin); err != nil {
		t.Fatalf("exposed property: unexpected error: %s", err)
	}

	// The same property, no longer exposed by the included twin's Template.
	hidden := provider.templates["basic"]
	hidden.Name = "hidden"
	hidden.Spec.Properties = slices.Clone(hidden.Spec.Properties)
	hidden.Spec.Properties[0].Exposed = false
	provider.templates["hidden"] = hidden
	inner := provider.digitalTwins["inner"]
	inner.Spec.Template.Name = "hidden"
	provider.digitalTwins["inner"] = inner

	_, err := builder.RenderDigitalTwin(&provider, twin)
	if err == nil || !strings.Contains(err.Error(), "does not expose") {
		t.Errorf("expected a does-not-expose error, got %v", err)
	}
}
