/*
v1alpha1 <-> v1beta1 conversion (v1alpha1 is a SPOKE) – KL University (Week 6).
Created by: kubebuilder create webhook --group web --version v1beta1 --kind Website --conversion --spoke v1alpha1
Rule: converting there and back must give the original object (a lossless round trip).
v1alpha1 has no "theme" field, so a non-default theme is kept in an annotation.
*/

package v1alpha1

import (
	"sigs.k8s.io/controller-runtime/pkg/conversion" // Hub interface

	webv1beta1 "klu.edu/website-operator/api/v1beta1" // the hub version
)

const themeAnnotation = "web.klu.edu/theme" // where v1alpha1 remembers the v1beta1 theme

// ConvertTo converts this v1alpha1 Website (spoke) to the v1beta1 hub.
func (src *Website) ConvertTo(dstRaw conversion.Hub) error {
	dst := dstRaw.(*webv1beta1.Website)

	dst.ObjectMeta = *src.ObjectMeta.DeepCopy() // name, namespace, labels, finalizers... (a copy, not shared)
	dst.Spec.Page.Heading = src.Spec.Message    // renamed and moved field
	dst.Spec.Page.Theme = "light"               // v1beta1 default
	if theme, ok := dst.Annotations[themeAnnotation]; ok {
		dst.Spec.Page.Theme = theme              // restore the theme saved by ConvertFrom
		delete(dst.Annotations, themeAnnotation) // v1beta1 has a real field, so drop the annotation
	}
	dst.Spec.Replicas = src.Spec.Replicas // unchanged fields are copied as they are
	dst.Spec.Environment = src.Spec.Environment

	dst.Status.ReadyReplicas = src.Status.ReadyReplicas // status is identical in both versions
	dst.Status.URL = src.Status.URL
	dst.Status.Conditions = src.Status.Conditions
	return nil
}

// ConvertFrom converts the v1beta1 hub to this v1alpha1 Website (spoke).
func (dst *Website) ConvertFrom(srcRaw conversion.Hub) error {
	src := srcRaw.(*webv1beta1.Website)

	dst.ObjectMeta = *src.ObjectMeta.DeepCopy()
	dst.Spec.Message = src.Spec.Page.Heading // heading goes back into message
	if src.Spec.Page.Theme != "" && src.Spec.Page.Theme != "light" {
		if dst.Annotations == nil {
			dst.Annotations = map[string]string{}
		}
		dst.Annotations[themeAnnotation] = src.Spec.Page.Theme // keep it so nothing is lost
	}
	dst.Spec.Replicas = src.Spec.Replicas
	dst.Spec.Environment = src.Spec.Environment

	dst.Status.ReadyReplicas = src.Status.ReadyReplicas
	dst.Status.URL = src.Status.URL
	dst.Status.Conditions = src.Status.Conditions
	return nil
}
