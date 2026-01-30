// Package metrics provides Prometheus metrics for 400Stream.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// CDC Job Metrics
	CDCJobsTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "datasync_cdc_jobs_total",
			Help: "Total number of CDC jobs by status",
		},
		[]string{"status"},
	)

	CDCLagMilliseconds = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "datasync_cdc_lag_milliseconds",
			Help: "Current replication lag in milliseconds per CDC job",
		},
		[]string{"job_id", "job_name"},
	)

	CDCEventsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "datasync_cdc_events_total",
			Help: "Total number of CDC events processed by type",
		},
		[]string{"job_id", "job_name", "event_type"},
	)

	CDCErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "datasync_cdc_errors_total",
			Help: "Total number of CDC errors",
		},
		[]string{"job_id", "job_name", "error_type"},
	)

	// Initial Load Metrics
	InitialLoadJobsTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "datasync_initial_load_jobs_total",
			Help: "Total number of initial load jobs by status",
		},
		[]string{"status"},
	)

	InitialLoadProgress = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "datasync_initial_load_progress",
			Help: "Initial load progress percentage (0-100)",
		},
		[]string{"job_id", "job_name"},
	)

	InitialLoadRowsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "datasync_initial_load_rows_total",
			Help: "Total number of rows processed in initial loads",
		},
		[]string{"job_id", "job_name"},
	)

	// API Metrics
	APIRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "datasync_api_requests_total",
			Help: "Total number of API requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	APIRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "datasync_api_request_duration_seconds",
			Help:    "API request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// Connection Pool Metrics
	DBConnectionsActive = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "datasync_db_connections_active",
			Help: "Number of active database connections",
		},
	)

	DBConnectionsIdle = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "datasync_db_connections_idle",
			Help: "Number of idle database connections",
		},
	)

	DBConnectionsWaiting = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "datasync_db_connections_waiting",
			Help: "Number of connections waiting for a database connection",
		},
	)

	// System Metrics
	GoroutinesCount = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "datasync_goroutines_count",
			Help: "Number of goroutines",
		},
	)

	MemoryUsageBytes = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "datasync_memory_usage_bytes",
			Help: "Memory usage in bytes",
		},
	)

	// Stream Metrics
	StreamsActive = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "stream400_streams_active",
			Help: "Number of active streams",
		},
	)

	// Connector Metrics
	ConnectorRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "datasync_connector_requests_total",
			Help: "Total number of JT400 connector requests",
		},
		[]string{"operation", "status"},
	)

	ConnectorRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "datasync_connector_request_duration_seconds",
			Help:    "JT400 connector request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)
)

// RecordCDCEvent records a CDC event metric
func RecordCDCEvent(jobID, jobName, eventType string, count int64) {
	CDCEventsTotal.WithLabelValues(jobID, jobName, eventType).Add(float64(count))
}

// RecordCDCError records a CDC error metric
func RecordCDCError(jobID, jobName, errorType string) {
	CDCErrorsTotal.WithLabelValues(jobID, jobName, errorType).Inc()
}

// UpdateCDCJobStatus updates the CDC job status gauge
func UpdateCDCJobStatus(status string, count float64) {
	CDCJobsTotal.WithLabelValues(status).Set(count)
}

// UpdateCDCLag updates the CDC lag gauge
func UpdateCDCLag(jobID, jobName string, lagMS float64) {
	CDCLagMilliseconds.WithLabelValues(jobID, jobName).Set(lagMS)
}

// UpdateInitialLoadJobStatus updates the initial load job status gauge
func UpdateInitialLoadJobStatus(status string, count float64) {
	InitialLoadJobsTotal.WithLabelValues(status).Set(count)
}

// UpdateInitialLoadProgress updates the initial load progress gauge
func UpdateInitialLoadProgress(jobID, jobName string, progress float64) {
	InitialLoadProgress.WithLabelValues(jobID, jobName).Set(progress)
}

// RecordInitialLoadRows records rows processed in initial load
func RecordInitialLoadRows(jobID, jobName string, count int64) {
	InitialLoadRowsTotal.WithLabelValues(jobID, jobName).Add(float64(count))
}

// RecordAPIRequest records an API request metric
func RecordAPIRequest(method, endpoint, status string, duration float64) {
	APIRequestsTotal.WithLabelValues(method, endpoint, status).Inc()
	APIRequestDuration.WithLabelValues(method, endpoint).Observe(duration)
}

// UpdateDBConnectionMetrics updates database connection pool metrics
func UpdateDBConnectionMetrics(active, idle, waiting int) {
	DBConnectionsActive.Set(float64(active))
	DBConnectionsIdle.Set(float64(idle))
	DBConnectionsWaiting.Set(float64(waiting))
}

// UpdateSystemMetrics updates system metrics
func UpdateSystemMetrics(goroutines int, memoryBytes uint64) {
	GoroutinesCount.Set(float64(goroutines))
	MemoryUsageBytes.Set(float64(memoryBytes))
}

// UpdateStreamsActive updates the active streams count
func UpdateStreamsActive(count int) {
	StreamsActive.Set(float64(count))
}

// RecordConnectorRequest records a connector request metric
func RecordConnectorRequest(operation, status string, duration float64) {
	ConnectorRequestsTotal.WithLabelValues(operation, status).Inc()
	ConnectorRequestDuration.WithLabelValues(operation).Observe(duration)
}
