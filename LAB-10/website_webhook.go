/*
Website admission webhooks – KL University, Kubernetes and Container Orchestration (Week 5).
Created by: kubebuilder create webhook --group web --version v1alpha1 --kind Website --defaulting --programmatic-validation
Replace internal/webhook/v1alpha1/website_webhook.go with this file, then run: make manifests
*/

package v1alpha1

import (
	"context" // carries cancellation into API calls
	"fmt"     // builds error and warning messages

	ctrl "sigs.k8s.io/controller-runtime"                  // Manager and webhook builder
	"sigs.k8s.io/controller-runtime/pkg/client"            // client.Reader for listing Websites
	logf "sigs.k8s.io/controller-runtime/pkg/log"          // structured logging
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission" // admission.Warnings type

	webv1alpha1 "klu.edu/website-operator/api/v1alpha1" // our Website type
)

const maxWebsitesPerNamespace = 3 // our "quota": at most 3 Websites in one namespace

var websitelog = logf.Log.WithName("website-resource") // logger for this file

// SetupWebsiteWebhookWithManager registers both webhooks with the Manager's webhook server.
func SetupWebsiteWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &webv1alpha1.Website{}).
		WithDefaulter(&WebsiteDefaulter{}).                           // mutating webhook
		WithValidator(&WebsiteValidator{Reader: mgr.GetAPIReader()}). // validating webhook (reads API directly)
		Complete()
}

// ---------------------------------------------------------------- mutating (defaulting) webhook

// +kubebuilder:webhook:path=/mutate-web-klu-edu-v1alpha1-website,mutating=true,failurePolicy=fail,sideEffects=None,groups=web.klu.edu,resources=websites,verbs=create;update,versions=v1alpha1,name=mwebsite-v1alpha1.kb.io,admissionReviewVersions=v1

// WebsiteDefaulter fills in values the user left out.
// +kubebuilder:object:generate=false
type WebsiteDefaulter struct{}

// Default sets replicas from the environment and adds a label. It runs BEFORE validation.
func (d *WebsiteDefaulter) Default(_ context.Context, site *webv1alpha1.Website) error {
	websitelog.Info("defaulting", "name", site.GetName())

	if site.Spec.Replicas == nil { // only when the user did not choose
		replicas := int32(1) // dev default
		if site.Spec.Environment == "prod" {
			replicas = 2 // prod default: a static schema default cannot do this
		}
		site.Spec.Replicas = &replicas
	}

	if site.Labels == nil {
		site.Labels = map[string]string{}
	}
	site.Labels["web.klu.edu/environment"] = site.Spec.Environment // handy for kubectl get -l
	return nil
}

// ---------------------------------------------------------------- validating webhook

// +kubebuilder:webhook:path=/validate-web-klu-edu-v1alpha1-website,mutating=false,failurePolicy=fail,sideEffects=None,groups=web.klu.edu,resources=websites,verbs=create;update,versions=v1alpha1,name=vwebsite-v1alpha1.kb.io,admissionReviewVersions=v1

// WebsiteValidator checks rules the schema and CEL cannot express (they need other objects).
// +kubebuilder:object:generate=false
type WebsiteValidator struct {
	Reader client.Reader // reads the API server directly (not the cache) for an exact count
}

// ValidateCreate enforces the per-namespace limit by LISTING other Websites.
func (v *WebsiteValidator) ValidateCreate(ctx context.Context, site *webv1alpha1.Website) (admission.Warnings, error) {
	websitelog.Info("validate create", "name", site.GetName())

	existing := &webv1alpha1.WebsiteList{}
	if err := v.Reader.List(ctx, existing, client.InNamespace(site.Namespace)); err != nil {
		return nil, err // cannot check: fail safe (failurePolicy=fail)
	}
	if len(existing.Items) >= maxWebsitesPerNamespace {
		return nil, fmt.Errorf("namespace %q already has %d Websites (limit %d)",
			site.Namespace, len(existing.Items), maxWebsitesPerNamespace)
	}
	return warningsFor(site), nil // allowed, maybe with warnings
}

// ValidateUpdate only returns warnings: the quota is about creating new Websites.
func (v *WebsiteValidator) ValidateUpdate(_ context.Context, _, site *webv1alpha1.Website) (admission.Warnings, error) {
	websitelog.Info("validate update", "name", site.GetName())
	return warningsFor(site), nil
}

// ValidateDelete is not used (verbs=create;update), but the interface requires it.
func (v *WebsiteValidator) ValidateDelete(_ context.Context, _ *webv1alpha1.Website) (admission.Warnings, error) {
	return nil, nil
}

// warningsFor returns non-blocking advice that kubectl prints as "Warning: ...".
func warningsFor(site *webv1alpha1.Website) admission.Warnings {
	if site.Spec.Replicas != nil && *site.Spec.Replicas > 3 {
		return admission.Warnings{"more than 3 replicas: consider a HorizontalPodAutoscaler instead"}
	}
	return nil
}
