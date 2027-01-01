/*
Website API types – KL University, Kubernetes and Container Orchestration (Week 5 version).
New in Week 5: environment field, CEL validation rules, short name, scale subresource,
and replicas defaulting moved from the schema into the mutating webhook.
Replace api/v1alpha1/website_types.go with this file, then run: make manifests generate
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1" // ObjectMeta, Condition and other common types
	"k8s.io/apimachinery/pkg/runtime"             // Scheme, used to register our types
)

// WebsiteSpec is the DESIRED state, written by the user.
// The rule below is checked by the API server (CEL) on every create and update.
// +kubebuilder:validation:XValidation:rule="self.environment != 'prod' || (has(self.replicas) && self.replicas >= 2)",message="production websites need at least 2 replicas"
type WebsiteSpec struct {
	// message is the text shown on the home page (1 to 200 characters).
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=200
	// +required
	Message string `json:"message"`

	// replicas is how many web server Pods to run (1 to 5).
	// No schema default: the mutating webhook sets 1 (dev) or 2 (prod).
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=5
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// environment is dev or prod (default dev). It cannot be changed after creation.
	// +kubebuilder:validation:Enum=dev;prod
	// +kubebuilder:default=dev
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="environment is immutable"
	// +optional
	Environment string `json:"environment,omitempty"`
}

// WebsiteStatus is the OBSERVED state, written only by the operator.
type WebsiteStatus struct {
	// readyReplicas is how many web server Pods are ready.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// url is the address of the website inside the cluster.
	// +optional
	URL string `json:"url,omitempty"`

	// conditions report progress, e.g. type "Available".
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:shortName=ws,categories=klu
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.replicas,statuspath=.status.readyReplicas
// +kubebuilder:printcolumn:name="Env",type=string,JSONPath=`.spec.environment`
// +kubebuilder:printcolumn:name="Replicas",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Available",type=string,JSONPath=`.status.conditions[?(@.type=="Available")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Website is the Schema for the websites API.
type Website struct {
	metav1.TypeMeta   `json:",inline"`            // apiVersion and kind
	metav1.ObjectMeta `json:"metadata,omitempty"` // name, namespace, labels, finalizers...

	Spec   WebsiteSpec   `json:"spec"`             // desired state
	Status WebsiteStatus `json:"status,omitempty"` // observed state
}

// +kubebuilder:object:root=true

// WebsiteList contains a list of Website.
type WebsiteList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Website `json:"items"`
}

func init() {
	// register Website and WebsiteList so the client knows how to read and write them
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Website{}, &WebsiteList{})
		return nil
	})
}
