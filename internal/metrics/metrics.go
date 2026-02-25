package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	ReconcileCounter = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "sdao_reconcile_total",
			Help: "Total number of reconciliation loops",
		},
	)
)

func Init() {
	prometheus.MustRegister(ReconcileCounter)
}