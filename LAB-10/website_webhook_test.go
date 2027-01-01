/*
Website webhook unit tests – KL University (Week 5, Practical 2).
Replace internal/webhook/v1alpha1/website_webhook_test.go with this file and run: make test
These tests call Default/Validate directly with a fake client (no API server needed for them).
*/

package v1alpha1

import (
	"context"

	. "github.com/onsi/ginkgo/v2" // Describe, It (test structure)
	. "github.com/onsi/gomega"    // Expect (assertions)

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	webv1alpha1 "klu.edu/website-operator/api/v1alpha1"
)

// newSite builds a Website for tests.
func newSite(name, env string, replicas *int32) *webv1alpha1.Website {
	return &webv1alpha1.Website{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       webv1alpha1.WebsiteSpec{Message: "hello", Environment: env, Replicas: replicas},
	}
}

var _ = Describe("Website Webhook", func() {
	ctx := context.Background()
	defaulter := WebsiteDefaulter{}

	Context("Defaulting", func() {
		It("sets 1 replica for dev and adds the environment label", func() {
			site := newSite("a", "dev", nil)
			Expect(defaulter.Default(ctx, site)).To(Succeed())
			Expect(*site.Spec.Replicas).To(Equal(int32(1)))
			Expect(site.Labels).To(HaveKeyWithValue("web.klu.edu/environment", "dev"))
		})
		It("sets 2 replicas for prod", func() {
			site := newSite("b", "prod", nil)
			Expect(defaulter.Default(ctx, site)).To(Succeed())
			Expect(*site.Spec.Replicas).To(Equal(int32(2)))
		})
		It("keeps a value the user chose", func() {
			four := int32(4)
			site := newSite("c", "prod", &four)
			Expect(defaulter.Default(ctx, site)).To(Succeed())
			Expect(*site.Spec.Replicas).To(Equal(int32(4)))
		})
	})

	Context("Validation", func() {
		var scheme *runtime.Scheme
		BeforeEach(func() {
			scheme = runtime.NewScheme()
			Expect(webv1alpha1.AddToScheme(scheme)).To(Succeed())
		})

		It("allows a Website when the namespace has fewer than 3", func() {
			reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(newSite("one", "dev", nil)).Build()
			v := WebsiteValidator{Reader: reader}
			_, err := v.ValidateCreate(ctx, newSite("new", "dev", nil))
			Expect(err).NotTo(HaveOccurred())
		})
		It("rejects the 4th Website in a namespace", func() {
			reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
				newSite("one", "dev", nil), newSite("two", "dev", nil), newSite("three", "dev", nil)).Build()
			v := WebsiteValidator{Reader: reader}
			_, err := v.ValidateCreate(ctx, newSite("four", "dev", nil))
			Expect(err).To(MatchError(ContainSubstring("already has 3 Websites")))
		})
		It("warns when replicas is more than 3", func() {
			v := WebsiteValidator{Reader: fake.NewClientBuilder().WithScheme(scheme).Build()}
			five := int32(5)
			warnings, err := v.ValidateUpdate(ctx, nil, newSite("big", "dev", &five))
			Expect(err).NotTo(HaveOccurred())
			Expect(warnings).To(ContainElement(ContainSubstring("HorizontalPodAutoscaler")))
		})
	})
})
