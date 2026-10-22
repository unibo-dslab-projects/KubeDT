package controller

import (
	"context"
	"slices"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
)

func TestDependencyChangesMapToTheAffectedTwins(t *testing.T) {
	twin := func(namespace, name, template string, with map[string]string, includes ...string) *dsddtv1.DigitalTwin {
		return &dsddtv1.DigitalTwin{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
			Spec: dsddtv1.DigitalTwinSpec{
				Template: dsddtv1.TwinTemplate{Name: template, With: with},
				Includes: includes,
			},
		}
	}
	scheme := runtime.NewScheme()
	if err := dsddtv1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	builder := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		twin("ns", "a", "car", map[string]string{"speed": "gps/speed", "fuel": "includes/b.level"}, "b"),
		twin("ns", "b", "tank", map[string]string{"level": "probe"}, "c"),
		twin("ns", "c", "probe", nil),
		twin("other", "a", "car", map[string]string{"speed": "gps/speed"}),
	)
	for key, index := range twinIndexes {
		builder = builder.WithIndex(&dsddtv1.DigitalTwin{}, key, index)
	}
	c := builder.Build()

	affected := func(key string, changed client.Object) []string {
		var names []string
		for _, request := range twinsBy(c, key)(context.Background(), changed) {
			names = append(names, request.Namespace+"/"+request.Name)
		}
		slices.Sort(names)
		return names
	}
	in := func(name string) metav1.ObjectMeta { return metav1.ObjectMeta{Name: name, Namespace: "ns"} }

	for _, tc := range []struct {
		what    string
		key     string
		changed client.Object
		want    []string
	}{
		{"Template of a", twinTemplateKey, &dsddtv1.Template{ObjectMeta: in("car")}, []string{"ns/a"}},
		{"Template of b", twinTemplateKey, &dsddtv1.Template{ObjectMeta: in("tank")}, []string{"ns/b"}},
		{"Source with a measure", twinSourcesKey, &dsddtv1.Source{ObjectMeta: in("gps")}, []string{"ns/a"}},
		{"Source without a measure", twinSourcesKey, &dsddtv1.Source{ObjectMeta: in("probe")}, []string{"ns/b"}},
		{"twin included by a", twinIncludesKey, &dsddtv1.DigitalTwin{ObjectMeta: in("b")}, []string{"ns/a"}},
		{"twin included by b", twinIncludesKey, &dsddtv1.DigitalTwin{ObjectMeta: in("c")}, []string{"ns/b"}},
		{"unrelated Source", twinSourcesKey, &dsddtv1.Source{ObjectMeta: in("unused")}, nil},
	} {
		if got := affected(tc.key, tc.changed); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.what, got, tc.want)
		}
	}
}
