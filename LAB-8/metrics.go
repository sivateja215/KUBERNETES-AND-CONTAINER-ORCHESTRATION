/*
Custom metric for the Website operator – KL University (Week 4, Practical 2, Step 3).
Copy into internal/controller/ and add this line in Reconcile, just after meta.SetStatusCondition(...):
	websiteAvailability.WithLabelValues(string(cond.Status)).Inc()
*/

package controller

import (
	"github.com/prometheus/client_golang/prometheus" // Prometheus client library
	"sigs.k8s.io/controller-runtime/pkg/metrics"     // the Manager's metrics registry (/metrics)
)

// websiteAvailability counts reconciles, labelled by the Available condition's status.
var websiteAvailability = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "website_reconcile_available_total",                              // metric name on /metrics
		Help: "Website reconciles, labelled by the Available condition status", // description
	},
	[]string{"status"}, // label values: "True" or "False"
)

func init() {
	metrics.Registry.MustRegister(websiteAvailability) // register once, at program start
}
