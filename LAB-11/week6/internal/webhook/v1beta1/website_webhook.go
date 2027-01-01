/*
Conversion webhook registration for Website v1beta1 (the hub) – KL University (Week 6).
Scaffolded by: kubebuilder create webhook --group web --version v1beta1 --kind Website --conversion --spoke v1alpha1
controller-runtime serves /convert automatically for every type that implements Hub or Convertible.
*/

package v1beta1

import (
	ctrl "sigs.k8s.io/controller-runtime"

	webv1beta1 "klu.edu/website-operator/api/v1beta1"
)

// SetupWebsiteWebhookWithManager registers the conversion webhook for Website.
func SetupWebsiteWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &webv1beta1.Website{}).
		Complete()
}
