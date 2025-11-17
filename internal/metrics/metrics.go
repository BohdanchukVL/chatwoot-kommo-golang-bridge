package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	JobsOKTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "bridge_jobs_ok_total",
			Help: "Total number of successfully processed jobs",
		},
		[]string{"type"},
	)

	JobsFailedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "bridge_jobs_failed_total",
			Help: "Total number of failed jobs",
		},
		[]string{"type", "error"},
	)

	JobDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "bridge_job_duration_seconds",
			Help:    "Duration of job processing in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"type"},
	)

	HTTPDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "bridge_http_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint", "status"},
	)

	QueueSize = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "bridge_queue_size",
			Help: "Current queue size",
		},
		[]string{"queue"},
	)

	ClustersTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "bridge_clusters_total",
			Help: "Total number of clusters created",
		},
		[]string{"status"},
	)
)

