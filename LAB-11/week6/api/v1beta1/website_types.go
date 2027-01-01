/*
Website API types, version v1beta1 – KL University (Week 6).
Created by: kubebuilder create api --group web --version v1beta1 --kind Website --resource --controller=false
Change from v1alpha1: "message" became a structured "page" with a heading and a theme.
v1beta1 is the HUB and the STORAGE version (everything in etcd is saved as v1beta1).
*/

package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1" // ObjectMeta, Condition
	"k8s.io/apimachinery/pkg/runtime"             // Scheme registration
)

// PageSpec describes the home page.
type PageSpec struct {
	// heading is the main text of the page (was spec.message in v1alpha1).
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=200
	// +required
	Heading string `json:"heading"`

	// theme is light or dark (new in v1beta1, default light).
	// +kubebuilder:validation:Enum=light;dark
	// +kubebuilder:default=light
	// +optional
	Theme string `json:"theme,omitempty"`
}

// WebsiteSpec is the DESIRED state.
// +kubebuilder:validation:XValidation:rule="self.environment != 'prod' || (has(self.replicas) && self.replicas >= 2)",message="production websites need at least 2 replicas"
type WebsiteSpec struct {
	// page holds the content of the home page.
	// +required
	Page PageSpec `json:"page"`

	// replicas is how many web server Pods to run (1 to 5).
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

// WebsiteStatus is the OBSERVED state (unchanged from v1alpha1).
type WebsiteStatus struct {
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`
	// +optional
	URL string `json:"url,omitempty"`
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:resource:shortName=ws,categories=klu
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.replicas,statuspath=.status.readyReplicas
// +kubebuilder:printcolumn:name="Env",type=string,JSONPath=`.spec.environment`
// +kubebuilder:printcolumn:name="Theme",type=string,JSONPath=`.spec.page.theme`
// +kubebuilder:printcolumn:name="Replicas",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Available",type=string,JSONPath=`.status.conditions[?(@.type=="Available")].status`

// Website is the Schema for the websites API.
type Website struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   WebsiteSpec   `json:"spec"`
	Status WebsiteStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// WebsiteList contains a list of Website.
type WebsiteList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Website `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Website{}, &WebsiteList{})
		return nil
	})
}
