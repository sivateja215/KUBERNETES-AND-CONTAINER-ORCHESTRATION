/*
Round-trip tests for v1alpha1 <-> v1beta1 conversion – KL University (Week 6, Practical 1).
Copy into api/v1alpha1/ and run: go test ./api/...   (also runs with make test)
A conversion is correct only if converting there and back gives back the original.
*/

package v1alpha1

import (
	"reflect" // deep comparison of structs and maps
	"testing" // Go's built-in test framework

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	webv1beta1 "klu.edu/website-operator/api/v1beta1"
)

// v1alpha1 -> v1beta1 -> v1alpha1 must return the same spec and annotations.
func TestSpokeHubSpoke(t *testing.T) {
	two := int32(2)
	orig := &Website{
		ObjectMeta: metav1.ObjectMeta{Name: "home", Annotations: map[string]string{themeAnnotation: "dark"}},
		Spec:       WebsiteSpec{Message: "Welcome", Replicas: &two, Environment: "prod"},
	}

	hub := &webv1beta1.Website{}
	if err := orig.ConvertTo(hub); err != nil {
		t.Fatal(err)
	}
	if hub.Spec.Page.Heading != "Welcome" || hub.Spec.Page.Theme != "dark" {
		t.Fatalf("wrong hub spec: %+v", hub.Spec)
	}
	if _, found := hub.Annotations[themeAnnotation]; found {
		t.Fatal("theme annotation must not be copied into v1beta1")
	}

	back := &Website{}
	if err := back.ConvertFrom(hub); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(orig.Spec, back.Spec) || !reflect.DeepEqual(orig.Annotations, back.Annotations) {
		t.Fatalf("round trip lost data:\n got  %+v %v\n want %+v %v", back.Spec, back.Annotations, orig.Spec, orig.Annotations)
	}
}

// v1beta1 -> v1alpha1 -> v1beta1 must keep the new theme field.
func TestHubSpokeHub(t *testing.T) {
	one := int32(1)
	orig := &webv1beta1.Website{Spec: webv1beta1.WebsiteSpec{
		Page:        webv1beta1.PageSpec{Heading: "Blog", Theme: "dark"},
		Replicas:    &one,
		Environment: "dev",
	}}

	spoke := &Website{}
	if err := spoke.ConvertFrom(orig); err != nil {
		t.Fatal(err)
	}
	again := &webv1beta1.Website{}
	if err := spoke.ConvertTo(again); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(orig.Spec, again.Spec) {
		t.Fatalf("theme lost in round trip: got %+v, want %+v", again.Spec, orig.Spec)
	}
}
