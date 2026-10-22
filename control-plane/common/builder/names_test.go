package builder

import (
	"testing"

	"k8s.io/apimachinery/pkg/util/validation"
)

func TestTwinWorkloadKeepsItsName(t *testing.T) {
	if got := WorkloadName("bdt-0", "", "digitaltwin"); got != "bdt-0-digitaltwin" {
		t.Errorf("got %s", got)
	}
}

func TestWorkloadNamesAreValidLabels(t *testing.T) {
	long := "a-twin-with-a-very-long-name-that-goes-on-and-on-and-on-for-ever"
	for _, c := range []struct{ twin, property, role string }{
		{"bdt-0", "speed", "evaluator"},
		{"bdt-0", "avgTemp", "evaluator"},
		{"bdt-0", "speed_over_limit", "logic"},
		{"room.a", "Temp °C", "evaluator"},
		{long, long, "evaluator"},
		{long, "", "digitaltwin"},
		{"Room.A", "", "digitaltwin"},
	} {
		name := WorkloadName(c.twin, c.property, c.role)
		if errs := validation.IsDNS1123Label(name); len(errs) > 0 {
			t.Errorf("%q from %+v is not a valid name: %v", name, c, errs)
		}
	}
}

func TestWorkloadNamesDoNotCollide(t *testing.T) {
	pairs := [][2]string{{"a", "b-x"}, {"a-b", "x"}, {"t", "avgTemp"}, {"t", "avgtemp"}, {"t", "a_b"}, {"t", "a-b"}}
	seen := map[string][2]string{}
	for _, p := range pairs {
		name := WorkloadName(p[0], p[1], "evaluator")
		if other, ok := seen[name]; ok {
			t.Errorf("%v and %v both get %q", other, p, name)
		}
		seen[name] = p
	}
}

func TestLabelValuesAreValid(t *testing.T) {
	for _, s := range []string{"speed", "avgTemp", "Temp °C", "_x_", "a-very-long-property-name-that-is-longer-than-sixty-three-characters-in-total"} {
		if errs := validation.IsValidLabelValue(labelValue(s)); len(errs) > 0 {
			t.Errorf("%q -> %q is not a valid label value: %v", s, labelValue(s), errs)
		}
	}
}
