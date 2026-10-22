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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// +kubebuilder:validation:Enum=Slot;ExternalLogic;Expression
type SourceKind string

const (
	SourceSlot          SourceKind = "Slot"
	SourceExternalLogic SourceKind = "ExternalLogic"
	SourceExpression    SourceKind = "Expression"
)

type PropertySource struct {
	Kind SourceKind `json:"kind"`
	// +optional
	Expression *string `json:"expression,omitempty"`
	// +optional
	Image   *string   `json:"image,omitempty"`
	Imports []string  `json:"imports,omitempty"`
	Type    ValueType `json:"type"`
}

type TemplateProperties struct {
	Name string `json:"name"`
	// +optional
	Exposed bool `json:"exposed"`
	// +optional
	Unit *string `json:"unit,omitempty"`
	// Where the property's value comes from.
	// +required
	Source *PropertySource `json:"source"`
}

// TemplateSpec defines the desired state of Template
type TemplateSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	// foo is an example field of Template. Edit template_types.go to remove/update
	Properties []TemplateProperties `json:"properties"`
}

// TemplateStatus defines the observed state of Template.
type TemplateStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the Template resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Template is the Schema for the parts API
type Template struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of Template
	// +required
	Spec TemplateSpec `json:"spec"`

	// status defines the observed state of Template
	// +optional
	Status TemplateStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// TemplateList contains a list of Template
type TemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Template `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Template{}, &TemplateList{})
}
