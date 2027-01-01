/*
Website controller tests – KL University (Week 6 version, for the v1beta1 controller).
Copy to internal/controller/website_controller_test.go and run: make test
envtest starts a real kube-apiserver + etcd (no kubelet, no garbage collector), so we call Reconcile directly.
*/

package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2" // Describe, It, By ... (test structure)
	. "github.com/onsi/gomega"    // Expect, Succeed ... (assertions)

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	webv1beta1 "klu.edu/website-operator/api/v1beta1" // the controller now works with v1beta1
)

var _ = Describe("Website Controller", func() {
	const name, namespace = "home", "default" // the test Website
	ctx := context.Background()
	key := types.NamespacedName{Name: name, Namespace: namespace}

	It("creates children, reports status and cleans up with the finalizer", func() {
		r := &WebsiteReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()} // the code under test

		By("creating a Website")
		site := &webv1beta1.Website{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
			Spec:       webv1beta1.WebsiteSpec{Page: webv1beta1.PageSpec{Heading: "Hello KLU"}},
		}
		Expect(k8sClient.Create(ctx, site)).To(Succeed())

		By("reconciling twice (the second run must change nothing)")
		for i := 0; i < 2; i++ {
			_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: key})
			Expect(err).NotTo(HaveOccurred())
		}

		By("checking the ConfigMap, Deployment and Service exist and are owned by the Website")
		cm := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name + "-html", Namespace: namespace}, cm)).To(Succeed())
		Expect(cm.Data["index.html"]).To(ContainSubstring("Hello KLU"))
		Expect(cm.OwnerReferences).To(HaveLen(1))
		Expect(k8sClient.Get(ctx, key, &appsv1.Deployment{})).To(Succeed())
		Expect(k8sClient.Get(ctx, key, &corev1.Service{})).To(Succeed())

		By("checking the finalizer and the status")
		Expect(k8sClient.Get(ctx, key, site)).To(Succeed())
		Expect(site.Finalizers).To(ContainElement(finalizerName))
		cond := meta.FindStatusCondition(site.Status.Conditions, "Available")
		Expect(cond).NotTo(BeNil())
		Expect(cond.Status).To(Equal(metav1.ConditionFalse)) // no kubelet in envtest: Pods never become ready
		Expect(site.Status.URL).To(Equal("http://home.default.svc.cluster.local"))

		By("checking the registry entry")
		reg := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: registryName, Namespace: registryNamespace}, reg)).To(Succeed())
		Expect(reg.Data).To(HaveKey("default.home"))

		By("deleting the Website: the finalizer must clean the registry, then let it go")
		Expect(k8sClient.Delete(ctx, site)).To(Succeed())
		_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: registryName, Namespace: registryNamespace}, reg)).To(Succeed())
		Expect(reg.Data).NotTo(HaveKey("default.home"))
		err = k8sClient.Get(ctx, key, &webv1beta1.Website{})
		Expect(apierrors.IsNotFound(err)).To(BeTrue()) // finalizer removed, object gone
	})
})
