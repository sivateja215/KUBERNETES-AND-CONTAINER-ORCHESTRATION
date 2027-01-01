/*
Website controller – KL University, Kubernetes and Container Orchestration (Week 6 version).
Week 4 version, now working with the v1beta1 HUB type: page.heading and page.theme.
Controllers should use the hub (storage) version; the API server converts other versions for them.
Replace internal/controller/website_controller.go with this file, then run: make manifests
*/

package controller

import (
	"context" // carries cancellation into API calls
	"fmt"     // builds strings such as the URL

	appsv1 "k8s.io/api/apps/v1"                                    // Deployment type
	corev1 "k8s.io/api/core/v1"                                    // ConfigMap, Service, Pod types
	"k8s.io/apimachinery/pkg/api/equality"                         // compares old and new status
	"k8s.io/apimachinery/pkg/api/meta"                             // SetStatusCondition helper
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"                  // ObjectMeta, Condition
	"k8s.io/apimachinery/pkg/runtime"                              // Scheme (needed for owner references)
	"k8s.io/apimachinery/pkg/types"                                // NamespacedName
	"k8s.io/apimachinery/pkg/util/intstr"                          // port numbers for the Service
	ctrl "sigs.k8s.io/controller-runtime"                          // Manager, Request, Result
	"sigs.k8s.io/controller-runtime/pkg/client"                    // client: reads from cache, writes to API server
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil" // CreateOrUpdate, finalizer helpers
	logf "sigs.k8s.io/controller-runtime/pkg/log"                  // structured logging

	webv1beta1 "klu.edu/website-operator/api/v1beta1" // our Website type (hub version)
)

const (
	finalizerName     = "web.klu.edu/registry-cleanup" // our finalizer (must be a qualified name)
	registryName      = "website-registry"             // central ConfigMap listing every Website
	registryNamespace = "default"                      // where the registry lives
)

// WebsiteReconciler reconciles a Website object.
type WebsiteReconciler struct {
	client.Client                 // embedded client: r.Get, r.Create, r.Update, r.Status()...
	Scheme        *runtime.Scheme // type registry, used by SetControllerReference
}

// RBAC markers: controller-gen turns these into the operator's ClusterRole (make manifests).
// +kubebuilder:rbac:groups=web.klu.edu,resources=websites,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=web.klu.edu,resources=websites/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=web.klu.edu,resources=websites/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=configmaps;services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete

// Reconcile makes the cluster match one Website's spec. It is called for every change.
func (r *WebsiteReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx) // logger that already includes the Website's name

	// 1. GET the Website from the cache.
	site := &webv1beta1.Website{}
	if err := r.Get(ctx, req.NamespacedName, site); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err) // deleted already: nothing to do
	}

	// 2. DELETION: if the Website is being deleted, run our clean-up, then remove the finalizer.
	if !site.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(site, finalizerName) {
			if err := r.removeFromRegistry(ctx, site); err != nil {
				return ctrl.Result{}, err // clean-up failed: retry, the object stays
			}
			controllerutil.RemoveFinalizer(site, finalizerName) // clean-up done
			if err := r.Update(ctx, site); err != nil {
				return ctrl.Result{}, err
			}
			log.Info("registry entry removed, finalizer released")
		}
		return ctrl.Result{}, nil // Kubernetes now deletes the Website and (via GC) its children
	}

	// 3. ADD our finalizer the first time we see the Website.
	if controllerutil.AddFinalizer(site, finalizerName) { // true = it was not there before
		if err := r.Update(ctx, site); err != nil {
			return ctrl.Result{}, err
		}
	}

	// 4. CONFIGMAP holding the home page.
	cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: site.Name + "-html", Namespace: site.Namespace}}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, cm, func() error {
		cm.Data = map[string]string{"index.html": pageHTML(site)}        // heading + theme from v1beta1
		return controllerutil.SetControllerReference(site, cm, r.Scheme) // Website owns the ConfigMap
	}); err != nil {
		return ctrl.Result{}, err
	}

	// 5. DEPLOYMENT running nginx with the ConfigMap mounted as the web root.
	labels := map[string]string{"app.kubernetes.io/name": "website", "app.kubernetes.io/instance": site.Name}
	dep := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: site.Name, Namespace: site.Namespace}}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, dep, func() error {
		dep.Spec.Replicas = site.Spec.Replicas                         // desired Pod count
		dep.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels} // which Pods belong to it
		dep.Spec.Template.Labels = labels
		if len(dep.Spec.Template.Spec.Containers) == 0 { // build the Pod template only once
			dep.Spec.Template.Spec.Containers = []corev1.Container{{
				Name:         "web",
				Image:        "nginx:1.27",
				Ports:        []corev1.ContainerPort{{ContainerPort: 80}},
				VolumeMounts: []corev1.VolumeMount{{Name: "html", MountPath: "/usr/share/nginx/html"}},
			}}
			dep.Spec.Template.Spec.Volumes = []corev1.Volume{{
				Name: "html",
				VolumeSource: corev1.VolumeSource{ConfigMap: &corev1.ConfigMapVolumeSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: cm.Name},
				}},
			}}
		}
		return controllerutil.SetControllerReference(site, dep, r.Scheme) // Website owns the Deployment
	}); err != nil {
		return ctrl.Result{}, err
	}

	// 6. SERVICE giving the website a stable name inside the cluster.
	svc := &corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: site.Name, Namespace: site.Namespace}}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		svc.Spec.Selector = labels
		svc.Spec.Ports = []corev1.ServicePort{{
			Name: "http", Port: 80, TargetPort: intstr.FromInt32(80), Protocol: corev1.ProtocolTCP,
		}}
		return controllerutil.SetControllerReference(site, svc, r.Scheme) // Website owns the Service
	}); err != nil {
		return ctrl.Result{}, err
	}

	// 7. REGISTRY: record this Website in the central ConfigMap (another namespace, so no owner reference).
	if err := r.addToRegistry(ctx, site); err != nil {
		return ctrl.Result{}, err
	}

	// 8. STATUS: report what we observe. Only write if something changed.
	oldStatus := site.Status.DeepCopy()
	desired := int32(1)
	if site.Spec.Replicas != nil {
		desired = *site.Spec.Replicas
	}
	site.Status.ReadyReplicas = dep.Status.ReadyReplicas
	site.Status.URL = websiteURL(site)
	cond := metav1.Condition{Type: "Available", ObservedGeneration: site.Generation}
	if dep.Status.ReadyReplicas >= desired {
		cond.Status, cond.Reason, cond.Message = metav1.ConditionTrue, "AllReplicasReady", "website is serving"
	} else {
		cond.Status, cond.Reason = metav1.ConditionFalse, "Progressing"
		cond.Message = fmt.Sprintf("%d of %d replicas ready", dep.Status.ReadyReplicas, desired)
	}
	meta.SetStatusCondition(&site.Status.Conditions, cond) // keeps lastTransitionTime if unchanged
	if !equality.Semantic.DeepEqual(oldStatus, &site.Status) {
		if err := r.Status().Update(ctx, site); err != nil { // status subresource: spec untouched
			return ctrl.Result{}, err
		}
	}
	return ctrl.Result{}, nil
}

// pageHTML builds the home page from spec.page (dark theme = dark background).
func pageHTML(site *webv1beta1.Website) string {
	style := "background:#ffffff;color:#000000" // light theme
	if site.Spec.Page.Theme == "dark" {
		style = "background:#111111;color:#eeeeee" // dark theme
	}
	return "<body style=\"" + style + "\"><h1>" + site.Spec.Page.Heading + "</h1></body>\n"
}

// websiteURL is the address of the website's Service inside the cluster.
func websiteURL(site *webv1beta1.Website) string {
	return fmt.Sprintf("http://%s.%s.svc.cluster.local", site.Name, site.Namespace)
}

// addToRegistry writes "<namespace>.<name>: <url>" into the central registry ConfigMap.
func (r *WebsiteReconciler) addToRegistry(ctx context.Context, site *webv1beta1.Website) error {
	reg := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: registryName, Namespace: registryNamespace}}
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, reg, func() error {
		if reg.Data == nil {
			reg.Data = map[string]string{}
		}
		reg.Data[site.Namespace+"."+site.Name] = websiteURL(site)
		return nil
	})
	return err
}

// removeFromRegistry deletes this Website's line from the registry (called by the finalizer).
func (r *WebsiteReconciler) removeFromRegistry(ctx context.Context, site *webv1beta1.Website) error {
	reg := &corev1.ConfigMap{}
	key := types.NamespacedName{Name: registryName, Namespace: registryNamespace}
	if err := r.Get(ctx, key, reg); err != nil {
		return client.IgnoreNotFound(err) // no registry: nothing to clean
	}
	delete(reg.Data, site.Namespace+"."+site.Name) // remove our line
	return r.Update(ctx, reg)
}

// SetupWithManager tells the Manager what to watch.
func (r *WebsiteReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&webv1beta1.Website{}). // reconcile when a Website changes
		Owns(&corev1.ConfigMap{}).  // ...or a ConfigMap it owns changes
		Owns(&appsv1.Deployment{}). // ...or a Deployment it owns changes (e.g. Pods become ready)
		Owns(&corev1.Service{}).    // ...or a Service it owns changes
		Named("website").
		Complete(r)
}
