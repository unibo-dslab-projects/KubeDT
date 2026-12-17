package builder

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
)

// PropertyAnnotation carries, on the pod template of a property's workload, the exact name of the
// property: label values have length and character restrictions, annotations do not.
const PropertyAnnotation = "kubedt.unibo-dslab-projects.github.io/properties"

var (
	nonNameChars  = regexp.MustCompile(`[^a-z0-9-]+`)
	nonLabelChars = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)
)

// WorkloadBase is the name a DigitalTwin's workload is derived from, before its role suffix:
// WorkloadName is WorkloadBase + "-" + role, and dtc names compose services the same way.
//
// A workload of the whole twin (no property: the twin itself and its evaluator) keeps the twin's
// name when the result is valid. A
// property's workload gets the sanitised "<twin>-<property>" plus a short hash of the exact pair:
// joining with "-" alone is ambiguous (twin "a" with property "b-x" and twin "a-b" with property
// "x"), and sanitising or truncating could make different properties look alike.
func WorkloadBase(twin, property, role string) string {
	if property == "" && len(validation.IsDNS1123Label(twin+"-"+role)) == 0 {
		return twin
	}
	sum := sha256.Sum256([]byte(twin + "/" + property))
	hash := hex.EncodeToString(sum[:])[:6]
	name := strings.Trim(nonNameChars.ReplaceAllString(strings.ToLower(twin+"-"+property), "-"), "-")
	if limit := validation.DNS1123LabelMaxLength - len(role) - len(hash) - 2; len(name) > limit {
		name = strings.TrimRight(name[:limit], "-")
	}
	if name == "" {
		return hash
	}
	return name + "-" + hash
}

// WorkloadName is the name of the Deployment running a DigitalTwin's workload with the given role
// (the name of its container): a valid DNS-1123 label, unique across twins and properties.
func WorkloadName(twin, property, role string) string {
	return WorkloadBase(twin, property, role) + "-" + role
}

// labelValue turns s into a valid label value, keeping it as readable as possible.
func labelValue(s string) string {
	value := strings.Trim(nonLabelChars.ReplaceAllString(s, "-"), "-_.")
	if len(value) > validation.LabelValueMaxLength {
		value = strings.TrimRight(value[:validation.LabelValueMaxLength], "-_.")
	}
	return value
}
