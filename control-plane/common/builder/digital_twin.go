package builder

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
	kdtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
	"unibo-dslab-projects.github.io/kubedt/common"
	"unibo-dslab-projects.github.io/kubedt/expressions"
	protoconfig "unibo-dslab-projects.github.io/kubedt/proto"
)

type TopicsMap map[string]string
type TypingInfo map[string]expressions.ExpressionType
type dep struct {
	dependant string
	internal  bool
}

type visitStatus int

const (
	nodeNotVisited visitStatus = iota
	nodeVisited
	nodeInStack
)

func acyclic(k string, graph map[string][]dep, visited map[string]visitStatus) error {
	visited[k] = nodeInStack
	for _, v := range graph[k] {
		if visited[v.dependant] == nodeInStack {
			if v.dependant == k {
				return fmt.Errorf("cycle found: %s -> %s", k, k)
			} else {
				return fmt.Errorf("cycle found: %s -> (... ->) %s -> %s", v.dependant, k, v.dependant)
			}
		} else if visited[v.dependant] == nodeVisited {
			continue
		}
		err := acyclic(v.dependant, graph, visited)
		if err != nil {
			return err
		}
	}
	visited[k] = nodeVisited
	return nil
}

func computeEvaluatorPod(properties []kdtv1.TemplateProperties, topicsMap TopicsMap, typingInfo TypingInfo) (*v1.PodTemplateSpec, error) {
	evaluatorContext := protoconfig.Context_builder{
		Property:     []*protoconfig.Property{},
		Context:      map[string]string{},
		Dependencies: []*protoconfig.Dependency{},
	}
	evaluatedProperties := make([]string, 0)
	dependencies := make(map[string][]dep)

	for _, property := range properties {
		if property.Source.Kind == kdtv1.SourceExpression && property.Source.Expression != nil {
			if property.Source.Type == kdtv1.StringType {
				return nil, fmt.Errorf("expression property '%s' cannot have type String: "+
					"expressions only produce Int, Float or Boolean values", property.Name)
			}
			v := expressions.ExpressionVisitorImpl{Variables: typingInfo}
			ast, err := parseExpression(*property.Source.Expression, &v)
			if err != nil {
				return nil, err
			}
			if ast.GetType() != *property.Source.Type.ToAst().ToProtobuf() {
				return nil, fmt.Errorf("expression of property '%s' has type %s, but the property is declared %s",
					property.Name, ast.GetType(), property.Source.Type)
			}
			for _, variable := range v.UsedVariables {
				evaluatorContext.Context[variable] = topicsMap[variable]
				dependencies[variable] = append(dependencies[variable], dep{
					dependant: property.Name,
				})
			}
			evaluatorContext.Property = append(evaluatorContext.Property, protoconfig.Property_builder{
				Name:       &property.Name,
				Topic:      ptr.To(topicsMap[property.Name]),
				Expression: ast,
			}.Build())
			evaluatedProperties = append(evaluatedProperties, property.Name)
		}
	}

	visited := map[string]visitStatus{}
	for propertyName := range evaluatorContext.Context {
		err := acyclic(propertyName, dependencies, visited)
		if err != nil {
			return nil, err
		}
	}

	for _, p := range evaluatedProperties {
		delete(evaluatorContext.Context, p)
		for i := range dependencies[p] {
			dependencies[p][i].internal = true
		}
	}

	for _, k := range slices.Sorted(maps.Keys(dependencies)) {
		for _, v := range dependencies[k] {
			evaluatorContext.Dependencies = append(evaluatorContext.Dependencies, protoconfig.Dependency_builder{
				DependsOn: ptr.To(k),
				Dependant: ptr.To(v.dependant),
				Evaluated: &v.internal,
			}.Build())
		}
	}

	if len(evaluatorContext.Property) > 0 {
		encodedContext, _ := SerializeForEnvVar(evaluatorContext.Build())
		evaluatorPod := v1.PodTemplateSpec{
			ObjectMeta: evaluatorMeta(evaluatedProperties),
			Spec: v1.PodSpec{Containers: []v1.Container{
				{
					Name:  "evaluator",
					Image: KubeDtImage("application"),
					Env: []v1.EnvVar{
						{Name: KUBEDT_CONFIG_KEY, Value: encodedContext},
					},
				},
			}},
		}
		return &evaluatorPod, nil
	} else {
		return nil, nil
	}
}

func RenderDigitalTwin(provider common.ConfigProvider, dt kdtv1.DigitalTwin) (*[]v1.PodTemplateSpec, error) {
	pods := make([]v1.PodTemplateSpec, 0)
	template, err := provider.GetTemplate(dt.Spec.Template.Name)
	if err != nil {
		return nil, err
	}
	topicsMap, typingInfo, err := computeTopicsMapAndTypingInfo(provider, dt, *template, nil)
	if err != nil {
		return nil, err
	}

	broker := provider.GetBrokerAddress()
	for _, property := range template.Spec.Properties {
		if property.Source.Kind == kdtv1.SourceExternalLogic {
			logicPod := v1.PodTemplateSpec{
				ObjectMeta: propertyMeta(dt, property.Name),
				Spec: v1.PodSpec{Containers: []v1.Container{
					{
						Name:  "logic",
						Image: *property.Source.Image,
						Env: []v1.EnvVar{
							{Name: KUBEDT_TOPIC_KEY, Value: topicsMap[property.Name]},
							{Name: KUBEDT_CONFIG_KEY, Value: "TODO"},
							{Name: KUBEDT_BROKER_KEY, Value: broker},
						},
					},
				}},
			}
			pods = append(pods, logicPod)
		}
	}

	evaluatorPod, err := computeEvaluatorPod(template.Spec.Properties, topicsMap, typingInfo)
	if err != nil {
		return nil, err
	}
	if evaluatorPod != nil {
		evaluatorPod.Spec.Containers[0].Env = append(evaluatorPod.Spec.Containers[0].Env, v1.EnvVar{Name: KUBEDT_BROKER_KEY, Value: broker})
		maps.Copy(evaluatorPod.Labels, twinLabels(dt))
		pods = append(pods, *evaluatorPod)
	}

	providedProperties := make(map[string]string)
	propertiesList := make([]*protoconfig.DigitalTwinConfiguration_Property, 0)
	for _, property := range template.Spec.Properties {
		if property.Exposed {
			providedProperties[property.Name] = topicsMap[property.Name]
			propertiesList = append(propertiesList, protoconfig.DigitalTwinConfiguration_Property_builder{
				Name:  &property.Name,
				Topic: ptr.To(topicsMap[property.Name]),
			}.Build())
		}
	}
	properties := protoconfig.DigitalTwinConfiguration_builder{Properties: propertiesList}.Build()
	config, err := SerializeForEnvVar(properties)
	if err != nil {
		return nil, err
	}

	if len(pods) == 0 && len(propertiesList) == 0 {
		return nil, errors.New("DigitalTwin has no properties to deploy")
	}

	pods = append(pods, v1.PodTemplateSpec{
		ObjectMeta: metav1.ObjectMeta{Labels: twinLabels(dt)},
		Spec: v1.PodSpec{Containers: []v1.Container{
			{
				Name:  "digitaltwin",
				Image: KubeDtImage("digitaltwin"),
				Env: []v1.EnvVar{
					{Name: KUBEDT_CONFIG_KEY, Value: config},
					{Name: KUBEDT_BROKER_KEY, Value: broker},
				},
			},
		}},
	})

	return &pods, nil
}

// computeTopicsMapAndTypingInfo resolves twin's includes recursively. including is the chain of
// twins whose includes are being resolved, outermost first, and is used to reject inclusion cycles:
// a cycle would otherwise recurse until the stack overflows, which kills the whole operator.
func computeTopicsMapAndTypingInfo(provider common.ConfigProvider, twin kdtv1.DigitalTwin, template kdtv1.Template, including []string) (TopicsMap, TypingInfo, error) {
	if err := validateTemplate(template); err != nil {
		return nil, nil, err
	}
	includedTopicMaps := map[string]TopicsMap{}
	includedTypingInfo := map[string]TypingInfo{}
	chain := append(slices.Clone(including), twin.Name)

	for _, name := range twin.Spec.Includes {
		if slices.Contains(chain, name) {
			cycle := append(chain[slices.Index(chain, name):], name)
			return nil, nil, fmt.Errorf("DigitalTwin inclusion cycle: %s", strings.Join(cycle, " -> "))
		}
		twin, err := provider.GetDigitalTwin(name)
		if err != nil {
			return nil, nil, err
		}
		template, err := provider.GetTemplate(twin.Spec.Template.Name)
		if err != nil {
			return nil, nil, err
		}
		topicsMap, typingInfo, err := computeTopicsMapAndTypingInfo(provider, *twin, *template, chain)
		if err != nil {
			return nil, nil, err
		}
		// An included twin only offers the properties its Template exposes.
		exposed := TopicsMap{}
		for _, property := range template.Spec.Properties {
			if topic, ok := topicsMap[property.Name]; ok && property.Exposed {
				exposed[property.Name] = topic
			}
		}
		includedTopicMaps[name] = exposed
		includedTypingInfo[name] = typingInfo
	}

	typingInfo := TypingInfo{}
	for _, property := range template.Spec.Properties {
		typingInfo[property.Name] = property.Source.Type.ToAst()
	}

	topicsMap := TopicsMap{}
	for _, property := range template.Spec.Properties {
		if property.Source.Kind == kdtv1.SourceSlot {
			if sourceIdentifier, ok := twin.Spec.Template.With[property.Name]; ok {
				invalid := fmt.Errorf("invalid source identifier '%s' for slot '%s': expected '<source>/<measure>', "+
					"'<source>' (for a Source providing one measure) or 'includes/<twin>.<property>'",
					sourceIdentifier, property.Name)
				pieces := strings.Split(sourceIdentifier, "/")
				if pieces[0] == "includes" {
					if len(pieces) != 2 {
						return nil, nil, invalid
					}
					// Twin names may contain dots, property names may not.
					dot := strings.LastIndex(pieces[1], ".")
					if dot <= 0 || dot == len(pieces[1])-1 {
						return nil, nil, invalid
					}
					twinName := pieces[1][:dot]
					includedPropertyName := pieces[1][dot+1:]
					includedTopicMap, ok := includedTopicMaps[twinName]
					if !ok {
						return nil, nil, errors.New(fmt.Sprintf("DigitalTwin %s was not found in included DTs", twinName))
					}
					includedTopic, ok := includedTopicMap[includedPropertyName]
					if !ok {
						return nil, nil, errors.New(fmt.Sprintf("DigitalTwin %s does not expose property %s", twinName, includedPropertyName))
					}
					includedType := includedTypingInfo[twinName][includedPropertyName]
					if includedType != typingInfo[property.Name] {
						return nil, nil, errors.New(fmt.Sprintf("Type mismatch in property %s: expected %s, found %s",
							property.Name, typingInfo[property.Name].ToString(), includedType.ToString()))
					}
					topicsMap[property.Name] = includedTopic
				} else {
					if len(pieces) > 2 || pieces[0] == "" || (len(pieces) == 2 && pieces[1] == "") {
						return nil, nil, invalid
					}
					source, err := provider.GetSource(pieces[0])
					if err != nil {
						klog.Errorf("DigitalTwin %s references unknown Source %s", twin.Name, pieces[0])
						return nil, nil, err
					}
					// Sources publish each measure on its own topic, so a bare Source name is only
					// unambiguous when it provides a single measure.
					var measure string
					if len(pieces) == 2 {
						measure = pieces[1]
					} else if len(source.Spec.Provides) == 1 {
						measure = source.Spec.Provides[0].Name
					} else {
						return nil, nil, fmt.Errorf("source '%s' provides %d measures: pick one for slot '%s' with '%s/<measure>'",
							pieces[0], len(source.Spec.Provides), property.Name, pieces[0])
					}
					found := false
					for _, s := range source.Spec.Provides {
						if s.Name == measure {
							found = true
							if s.Type != property.Source.Type {
								return nil, nil, errors.New(fmt.Sprintf("Type mismatch: property '%s' of source has type %s, but %s was expected", s.Name, s.Type, property.Source.Type))
							}
						}
					}
					if !found {
						return nil, nil, errors.New(fmt.Sprintf("Source '%s' does not provide measure %s", pieces[0], measure))
					}
					topicsMap[property.Name] = sourceBaseTopic(source) + "/" + measure
				}
			} else {
				return nil, nil, errors.New(fmt.Sprintf("A source that fills the '%s' slot was not provided", property.Name))
			}
		} else if property.Source.Kind == kdtv1.SourceExpression || property.Source.Kind == kdtv1.SourceExternalLogic {
			topicsMap[property.Name] = fmt.Sprintf("%s/%s", computedPropertiesBaseTopic(&twin), property.Name)
		}
	}
	return topicsMap, typingInfo, nil
}

// validateTemplate rejects Templates the rest of the builder cannot handle: every property needs
// a source, with what its kind requires. The CRD already requires the source, but Templates
// created before that, or read by dtc without going through the API server, may not have one.
func validateTemplate(template kdtv1.Template) error {
	for _, property := range template.Spec.Properties {
		source := property.Source
		switch {
		case source == nil:
			return fmt.Errorf("property '%s' of Template '%s' has no source", property.Name, template.Name)
		case source.Kind == kdtv1.SourceExpression && source.Expression == nil:
			// It would still get a topic, which nothing would ever publish on.
			return fmt.Errorf("property '%s' of Template '%s' has kind Expression but no expression",
				property.Name, template.Name)
		case source.Kind == kdtv1.SourceExternalLogic && source.Image == nil:
			return fmt.Errorf("property '%s' of Template '%s' has kind ExternalLogic but no image",
				property.Name, template.Name)
		}
	}
	return nil
}

// twinLabels returns the labels shared by every pod rendered for a DigitalTwin.
func twinLabels(dt kdtv1.DigitalTwin) map[string]string {
	return map[string]string{"template": labelValue(dt.Spec.Template.Name)}
}

// evaluatorMeta returns the labels for the pod evaluating every computed property of a
// DigitalTwin. It carries no PropertyAnnotation, so its workload is named after the twin alone
// ("<twin>-evaluator") and keeps its name when the twin's computed properties change.
func evaluatorMeta(properties []string) metav1.ObjectMeta {
	labels := map[string]string{}
	labels["properties"] = labelValue(strings.Join(properties, ","))
	return metav1.ObjectMeta{Labels: labels}
}

// propertyMeta returns the labels and annotations for a pod computing a single property of a
// DigitalTwin. The exact property name is in PropertyAnnotation, from which its workload is named.
func propertyMeta(dt kdtv1.DigitalTwin, property string) metav1.ObjectMeta {
	labels := twinLabels(dt)
	labels["properties"] = labelValue(property)
	return metav1.ObjectMeta{
		Labels:      labels,
		Annotations: map[string]string{PropertyAnnotation: property},
	}
}
