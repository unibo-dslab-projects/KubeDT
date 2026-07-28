/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"errors"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"unibo-dslab-projects.github.io/dsddt/expressions"
	protoconfig "unibo-dslab-projects.github.io/dsddt/proto"

	dsddtv1 "unibo-dslab-projects.github.io/dsddt/api/v1"
)

type TopicsMap map[string]string
type TypingInfo map[string]expressions.ExpressionType

// DigitalTwinReconciler reconciles a DigitalTwin object
type DigitalTwinReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=dsddt.unibo-dslab-projects.github.io,resources=digitaltwins,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=dsddt.unibo-dslab-projects.github.io,resources=digitaltwins/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=dsddt.unibo-dslab-projects.github.io,resources=digitaltwins/finalizers,verbs=update
// +kubebuilder:rbac:groups=dsddt.unibo-dslab-projects.github.io,resources=sources,verbs=get;list;watch
// +kubebuilder:rbac:groups=dsddt.unibo-dslab-projects.github.io,resources=templates,verbs=get;list;watch
// +kubebuilder:rbac:groups=dsddt.unibo-dslab-projects.github.io,resources=sources/status,verbs=get
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments/status,verbs=get

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the DigitalTwin object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.1/pkg/reconcile
func (r *DigitalTwinReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)
	digitalTwin, template, err := r.getTwinAndTemplate(ctx, req.NamespacedName)
	if err != nil {
		if apierrors.IsNotFound(err) {
			// If the custom resource is not found then it usually means that it was deleted or not created
			// In this way, we will stop the reconciliation
			log.Info("Resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		// Error reading the object - requeue the request.
		log.Error(err, "Failed to get DigitalTwin")
		return ctrl.Result{}, err
	}

	if len(digitalTwin.Status.Conditions) == 0 {
		meta.SetStatusCondition(&digitalTwin.Status.Conditions, metav1.Condition{
			Type:    typeProgressing,
			Status:  metav1.ConditionUnknown,
			Reason:  "Reconciling",
			Message: "Starting reconciliation",
		})
		if err := r.Status().Update(ctx, digitalTwin); err != nil {
			log.Error(err, "Failed to update DigitalTwin status")
			return ctrl.Result{}, err
		}

		// Re-fetch the DigitalTwin after updating the status
		if err := r.Get(ctx, req.NamespacedName, digitalTwin); err != nil {
			log.Error(err, "Failed to re-fetch DigitalTwin")
			return ctrl.Result{}, err
		}
	}

	topicsMap, typingInfo, err := r.computeTopicsMapAndTypingInfo(ctx, *digitalTwin, *template)
	if err != nil {
		return ctrl.Result{}, err
	}

	for _, property := range template.Spec.Properties {
		if property.Source.Kind == dsddtv1.SourceExpression && property.Source.Expression != nil {
			v := expressions.ExpressionVisitorImpl{Variables: typingInfo}
			ast, err := parseExpression(*property.Source.Expression, v)
			if err != nil {
				return ctrl.Result{}, err
			}
			if ast.GetType() != *property.Source.Type.ToAst().ToProtobuf() {
				return ctrl.Result{}, errors.New(fmt.Sprintf(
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

			labels := map[string]string{
				"twinName": digitalTwin.Spec.Template.Name,
				"property": property.Name,
			}

			expressionEvaluatorSpec := appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{
					Name:      digitalTwin.Name + "-" + property.Name + "-evaluator",
					Namespace: digitalTwin.Namespace,
					Labels:    labels,
				},
				Spec: appsv1.DeploymentSpec{
					Replicas: ptr.To(int32(1)),
					Selector: &metav1.LabelSelector{
						MatchLabels: labels,
					},
					Strategy: appsv1.DeploymentStrategy{
						Type: appsv1.RollingUpdateDeploymentStrategyType,
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: labels,
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  "source",
									Image: "busybox:latest",
									Env: []corev1.EnvVar{{
										Name:  DSDDT_CONFIG_KEY,
										Value: encodedContext,
									}, {
										Name:  DSDDT_TOPIC_KEY,
										Value: topicsMap[property.Name],
									}},
								},
							},
						},
					},
				},
			}
			err = upsertDeployment(ctx, r.Client, &expressionEvaluatorSpec)
		}
	}

	var providedProperties map[string]string // Map between properties and their topics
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
	_, err = SerializeForEnvVar(properties)
	if err != nil {
		return ctrl.Result{}, err
	}

	// TODO instantiate DT

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *DigitalTwinReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&dsddtv1.DigitalTwin{}).
		Owns(&appsv1.Deployment{}). // Watch the secondary resource (Deployment)
		Named("digitaltwin").
		Complete(r)
}

func (r *DigitalTwinReconciler) getTwinAndTemplate(ctx context.Context, twin types.NamespacedName) (*dsddtv1.DigitalTwin, *dsddtv1.Template, error) {
	var digitalTwin dsddtv1.DigitalTwin
	if err := r.Get(ctx, twin, &digitalTwin); err != nil {
		return nil, nil, err
	}
	// Fetch template
	var template dsddtv1.Template
	if err := r.Get(ctx, types.NamespacedName{Namespace: twin.Namespace, Name: digitalTwin.Spec.Template.Name}, &template); err != nil {
		return nil, nil, err
	}
	return &digitalTwin, &template, nil
}

// Calculate **expected** topics map and typing info
func (r *DigitalTwinReconciler) computeTopicsMapAndTypingInfo(ctx context.Context, twin dsddtv1.DigitalTwin, template dsddtv1.Template) (TopicsMap, TypingInfo, error) {
	// Fetch included twins
	includedTopicMaps := map[string]TopicsMap{}
	includedTypingInfo := map[string]TypingInfo{}

	for _, name := range twin.Spec.Includes {
		twin, template, err := r.getTwinAndTemplate(ctx, types.NamespacedName{Namespace: twin.Namespace, Name: name})
		if err != nil {
			if apierrors.IsNotFound(err) {
				klog.Errorf("included DigitalTwin %s/%s not found", twin.Namespace, name)
			}
			return nil, nil, err
		}
		topicsMap, typingInfo, err := r.computeTopicsMapAndTypingInfo(ctx, *twin, *template)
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
		if property.Source.Kind == dsddtv1.SourceSlot {
			// Check if DT provides a property to fill the slot
			if sourceIdentifier, ok := twin.Spec.Template.With[property.Name]; ok {
				pieces := strings.Split(sourceIdentifier, "/")
				if pieces[0] == "includes" {
					pieces = strings.Split(pieces[1], ".")
					twinName := pieces[0]
					includedPropertyName := pieces[1]
					includedTopicMap, ok := includedTopicMaps[twinName]
					if !ok {
						return nil, nil, errors.New(fmt.Sprintf("Included DigitalTwin %s was not found", twinName))
					}
					includedTopic, ok := includedTopicMap[includedPropertyName]
					if !ok {
						return nil, nil, errors.New(fmt.Sprintf("DigitalTwin %s does not expose property %s", twinName, property.Name))
					}
					includedType := includedTypingInfo[twinName][property.Name]
					if includedType != typingInfo[property.Name] {
						return nil, nil, errors.New(fmt.Sprintf("Type mismatch in property %s: expected %s, found %s",
							property.Name, typingInfo[sourceIdentifier].ToString(), includedType.ToString()))
					}
					topicsMap[property.Name] = includedTopic
				} else {
					var source dsddtv1.Source
					if err := r.Get(ctx, types.NamespacedName{Namespace: twin.Namespace, Name: pieces[0]}, &source); err != nil {
						klog.Errorf("DigitalTwin %s extends the template %s, but the latter was not found", twin.Name, twin.Spec.Template.Name)
						return nil, nil, err
					}
					found := false
					for _, s := range source.Spec.Provides {
						if s.Name == pieces[0] {
							found = true
							if s.Type != property.Source.Type {
								return nil, nil, errors.New(fmt.Sprintf("Type mismatch: property '%s' of source has type %s, but %s was expected", s.Name, s.Type, property.Source.Type))
							}
						}
					}
					if !found {
						return nil, nil, errors.New(fmt.Sprintf("Source '%s' was not found", sourceIdentifier))
					}
					// TODO log if source is unhealthy
					topicsMap[property.Name] = sourceBaseTopic(&source)
					if len(pieces) == 2 {
						topicsMap[property.Name] += "/" + pieces[1]
					} else if len(pieces) > 2 {
						return nil, nil, errors.New(fmt.Sprintf("Invalid source identifier: '%s'", sourceIdentifier))
					}
				}

			} else {
				return nil, nil, errors.New(fmt.Sprintf("A source that fills the '%s' slot was not provided", property.Name))
			}
		} else if property.Source.Kind == dsddtv1.SourceExpression || property.Source.Kind == dsddtv1.SourceExternalLogic {
			// Fill in topics for computed properties
			topicsMap[property.Name] = fmt.Sprintf("%s/%s", computedPropertiesBaseTopic(&twin), property.Name)
		}
	}
	return topicsMap, typingInfo, nil
}
