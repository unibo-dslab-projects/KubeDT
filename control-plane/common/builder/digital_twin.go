package builder

import (
	"errors"
	"fmt"
	"strings"

	v1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
	kdtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
	"unibo-dslab-projects.github.io/dsddt/common"
	"unibo-dslab-projects.github.io/dsddt/expressions"
	protoconfig "unibo-dslab-projects.github.io/dsddt/proto"
)

type TopicsMap map[string]string
type TypingInfo map[string]expressions.ExpressionType

func RenderDigitalTwin(provider common.ConfigProvider, dt kdtv1.DigitalTwin) (*[]v1.PodSpec, error) {
	pods := make([]v1.PodSpec, 0)
	template, err := provider.GetTemplate(dt.Spec.Template.Name)
	if err != nil {
		return nil, err
	}
	topicsMap, typingInfo, err := computeTopicsMapAndTypingInfo(provider, dt, *template)
	if err != nil {
		return nil, err
	}

	for _, property := range template.Spec.Properties {
		if property.Source.Kind == kdtv1.SourceExpression && property.Source.Expression != nil {
			v := expressions.ExpressionVisitorImpl{Variables: typingInfo}
			ast, err := parseExpression(*property.Source.Expression, &v)
			if err != nil {
				return nil, err
			}
			if ast.GetType() != *property.Source.Type.ToAst().ToProtobuf() {
				// TODO better error message
				return nil, errors.New(fmt.Sprintf(
					"Expected type %s (%d), found type %d",
					property.Source.Type,
					*property.Source.Type.ToAst().ToProtobuf(),
					ast.GetType()))
			}
			usedTopics := map[string]string{}
			for _, variable := range v.UsedVariables {
				usedTopics[variable] = topicsMap[variable]
			}
			evaluationContext := protoconfig.Context_builder{
				Expression: ast,
				Context:    usedTopics,
			}.Build()
			encodedContext, _ := SerializeForEnvVar(evaluationContext)

			/*labels := map[string]string{
				"twinName": dt.Spec.Template.Name,
				"property": property.Name,
			}*/
			evaluatorPod := v1.PodSpec{
				Containers: []v1.Container{
					{
						Name:  dt.Name + "-" + property.Name + "-evaluator",
						Image: KubeDtImage("application"), // FIXME why is the image named application?
						Env: []v1.EnvVar{{
							Name:  DSDDT_CONFIG_KEY,
							Value: encodedContext,
						}, {
							Name:  DSDDT_TOPIC_KEY,
							Value: topicsMap[property.Name],
						}},
					},
				},
			}
			pods = append(pods, evaluatorPod)
		} else if property.Source.Kind == kdtv1.SourceExternalLogic {
			logicPod := v1.PodSpec{
				Containers: []v1.Container{
					{
						Name:  dt.Name + "-" + property.Name + "-logic",
						Image: *property.Source.Image,
						Env: []v1.EnvVar{{
							Name:  DSDDT_TOPIC_KEY,
							Value: topicsMap[property.Name],
						}, {
							Name:  DSDDT_CONFIG_KEY,
							Value: "TODO",
						}},
					},
				},
			}
			pods = append(pods, logicPod)
		}
	}

	providedProperties := make(map[string]string) // Map between properties and their topics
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

	// TODO instantiate DT
	pods = append(pods, v1.PodSpec{
		Containers: []v1.Container{
			{
				Name:  "digitaltwin",
				Image: KubeDtImage("digitaltwin"),
				Env: []v1.EnvVar{
					{
						Name:  DSDDT_CONFIG_KEY,
						Value: config,
					},
				},
			},
		},
	})

	return &pods, nil
}

// Calculate **expected** topics map and typing info
func computeTopicsMapAndTypingInfo(provider common.ConfigProvider, twin kdtv1.DigitalTwin, template kdtv1.Template) (TopicsMap, TypingInfo, error) {
	// Fetch included twins
	includedTopicMaps := map[string]TopicsMap{}
	includedTypingInfo := map[string]TypingInfo{}

	for _, name := range twin.Spec.Includes {
		if name == twin.Name {
			return nil, nil, errors.New(fmt.Sprintf("DigitalTwin %s includes itself", twin.Name))
		}
		twin, err := provider.GetDigitalTwin(name)
		if err != nil {
			return nil, nil, err
		}
		template, err := provider.GetTemplate(twin.Spec.Template.Name)
		if err != nil {
			return nil, nil, err
		}
		topicsMap, typingInfo, err := computeTopicsMapAndTypingInfo(provider, *twin, *template)
		if err != nil {
			return nil, nil, err
		}
		includedTopicMaps[name] = topicsMap
		includedTypingInfo[name] = typingInfo
	}

	// Calculate property types
	typingInfo := TypingInfo{}
	for _, property := range template.Spec.Properties {
		typingInfo[property.Name] = property.Source.Type.ToAst()
	}

	// Check if the template can be instantiated (all slots must be filled)
	topicsMap := TopicsMap{} // Map between the slot name and its topic
	for _, property := range template.Spec.Properties {
		if property.Source.Kind == kdtv1.SourceSlot {
			// Check if DT provides a property to fill the slot
			if sourceIdentifier, ok := twin.Spec.Template.With[property.Name]; ok {
				pieces := strings.Split(sourceIdentifier, "/")
				if pieces[0] == "includes" {
					pieces = strings.Split(pieces[1], ".")
					twinName := pieces[0]
					includedPropertyName := pieces[1]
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
					if len(pieces) > 2 {
						return nil, nil, errors.New(fmt.Sprintf("Invalid source identifier: '%s'", sourceIdentifier))
					}

					source, err := provider.GetSource(pieces[0])
					if err != nil {
						klog.Errorf("DigitalTwin %s references unknown Source %s", twin.Name, pieces[0])
						return nil, nil, err
					}
					found := false
					for _, s := range source.Spec.Provides {
						if s.Name == pieces[1] {
							found = true
							if s.Type != property.Source.Type {
								return nil, nil, errors.New(fmt.Sprintf("Type mismatch: property '%s' of source has type %s, but %s was expected", s.Name, s.Type, property.Source.Type))
							}
						}
					}
					if !found {
						return nil, nil, errors.New(fmt.Sprintf("Source '%s' does not provide measure %s", pieces[0], pieces[1]))
					}
					// TODO log if source is unhealthy
					topicsMap[property.Name] = sourceBaseTopic(source)
					if len(pieces) == 2 {
						topicsMap[property.Name] += "/" + pieces[1]
					}
				}

			} else {
				return nil, nil, errors.New(fmt.Sprintf("A source that fills the '%s' slot was not provided", property.Name))
			}
		} else if property.Source.Kind == kdtv1.SourceExpression || property.Source.Kind == kdtv1.SourceExternalLogic {
			// Fill in topics for computed properties
			topicsMap[property.Name] = fmt.Sprintf("%s/%s", computedPropertiesBaseTopic(&twin), property.Name)
		}
	}
	return topicsMap, typingInfo, nil
}
