/*
Website controller – KL University, Kubernetes and Container Orchestration (Week 3 version).
Basic reconcile: for every Website, make sure a ConfigMap, a Deployment and a Service exist.
Replace internal/controller/website_controller.go with this file, then run: make manifests
*/

package controller

import (
	"context" // carries cancellation into API calls

	appsv1 "k8s.io/api/apps/v1"                                    // Deployment type
	corev1 "k8s.io/api/core/v1"                                    // ConfigMap, Service, Pod types
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"                  // ObjectMeta
	"k8s.io/apimachinery/pkg/runtime"                              // Scheme (needed for owner references)
	"k8s.io/apimachinery/pkg/util/intstr"                          // port numbers for the Service
	ctrl "sigs.k8s.io/controller-runtime"                          // Manager, Request, Result
	"sigs.k8s.io/controller-runtime/pkg/client"                    // client: reads from cache, writes to API server
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil" // CreateOrUpdate, SetControllerReference
	logf "sigs.k8s.io/controller-runtime/pkg/log"                  // structured logging

	webv1alpha1 "klu.edu/website-operator/api/v1alpha1" // our Website type
)

// WebsiteReconciler reconciles a Website object.
type WebsiteReconciler struct {
	client.Client                 // embedded client: r.Get, r.Create, r.Update...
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
	site := &webv1alpha1.Website{}
	if err := r.Get(ctx, req.NamespacedName, site); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err) // deleted: children are removed by GC
	}

	// 2. CONFIGMAP holding the home page.
	cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: site.Name + "-html", Namespace: site.Namespace}}
	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, cm, func() error {
		cm.Data = map[string]string{"index.html": "<h1>" + site.Spec.Message + "</h1>\n"}
		return controllerutil.SetControllerReference(site, cm, r.Scheme) // Website owns the ConfigMap
	})
	if err != nil {
		return ctrl.Result{}, err // error: controller-runtime retries with back-off
	}
	log.Info("configmap reconciled", "operation", op) // op = created / updated / unchanged

	// 3. DEPLOYMENT running nginx with the ConfigMap mounted as the web root.
	labels := map[string]string{"app.kubernetes.io/name": "website", "app.kubernetes.io/instance": site.Name}
	dep := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: site.Name, Namespace: site.Namespace}}
	op, err = controllerutil.CreateOrUpdate(ctx, r.Client, dep, func() error {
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
	})
	if err != nil {
		return ctrl.Result{}, err
	}
	log.Info("deployment reconciled", "operation", op)

	// 4. SERVICE giving the website a stable name inside the cluster.
	svc := &corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: site.Name, Namespace: site.Namespace}}
	op, err = controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		svc.Spec.Selector = labels
		svc.Spec.Ports = []corev1.ServicePort{{
			Name: "http", Port: 80, TargetPort: intstr.FromInt32(80), Protocol: corev1.ProtocolTCP,
		}}
		return controllerutil.SetControllerReference(site, svc, r.Scheme) // Website owns the Service
	})
	if err != nil {
		return ctrl.Result{}, err
	}
	log.Info("service reconciled", "operation", op)

	return ctrl.Result{}, nil // success: wait for the next change
}

// SetupWithManager tells the Manager what to watch.
func (r *WebsiteReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&webv1alpha1.Website{}). // reconcile when a Website changes
		Owns(&corev1.ConfigMap{}).   // ...or a ConfigMap it owns changes (e.g. someone deletes it)
		Owns(&appsv1.Deployment{}).  // ...or a Deployment it owns changes
		Owns(&corev1.Service{}).     // ...or a Service it owns changes
		Named("website").
		Complete(r)
}
