// Package metrics provides Prometheus metrics for 400Stream.
package metrics

import (
	"context"
	"runtime"
	"time"

	"github.com/rs/zerolog"

	"github.com/datasync/internal/repository"
)

// Collector periodically collects and updates metrics
type Collector struct {
	db     *repository.DB
	logger zerolog.Logger
	cancel context.CancelFunc
}

// NewCollector creates a new metrics collector
func NewCollector(db *repository.DB, logger zerolog.Logger) *Collector {
	return &Collector{
		db:     db,
		logger: logger,
	}
}

// Start begins collecting metrics at regular intervals
func (c *Collector) Start(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	c.cancel = cancel

	// Collect metrics every 15 seconds
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	// Initial collection
	c.collectMetrics()

	for {
		select {
		case <-ctx.Done():
			c.logger.Info().Msg("Metrics collector stopped")
			return
		case <-ticker.C:
			c.collectMetrics()
		}
	}
}

// Stop stops the metrics collector
func (c *Collector) Stop() {
	if c.cancel != nil {
		c.cancel()
	}
}

// collectMetrics collects all metrics
func (c *Collector) collectMetrics() {
	c.collectCDCMetrics()
	c.collectInitialLoadMetrics()
	c.collectStreamMetrics()
	c.collectSystemMetrics()
	c.collectDBConnectionMetrics()
}

// collectCDCMetrics collects CDC job metrics
func (c *Collector) collectCDCMetrics() {
	// Count jobs by status
	statuses := []string{"pending", "running", "stopped", "paused", "error", "completed"}
	for _, status := range statuses {
		var count int
		err := c.db.QueryRow(`SELECT COUNT(*) FROM cdc_jobs WHERE status = $1`, status).Scan(&count)
		if err != nil {
			c.logger.Warn().Err(err).Str("status", status).Msg("Failed to count CDC jobs")
			continue
		}
		UpdateCDCJobStatus(status, float64(count))
	}

	// Get lag and event counts for running jobs
	rows, err := c.db.Query(`
		SELECT id, name FROM cdc_jobs WHERE status = 'running'
	`)
	if err != nil {
		c.logger.Warn().Err(err).Msg("Failed to query running CDC jobs")
		return
	}
	defer rows.Close()

	for rows.Next() {
		var jobID, jobName string
		if err := rows.Scan(&jobID, &jobName); err != nil {
			continue
		}

		// Get latest metrics for this job
		var inserts, updates, deletes, errors int64
		err := c.db.QueryRow(`
			SELECT
				COALESCE(SUM(inserts_count), 0),
				COALESCE(SUM(updates_count), 0),
				COALESCE(SUM(deletes_count), 0),
				COALESCE(SUM(errors_count), 0)
			FROM cdc_metrics
			WHERE cdc_job_id = $1 AND timestamp > NOW() - INTERVAL '15 seconds'
		`, jobID).Scan(&inserts, &updates, &deletes, &errors)

		if err == nil {
			// Update event counters (these are incremental)
			if inserts > 0 {
				RecordCDCEvent(jobID, jobName, "insert", inserts)
			}
			if updates > 0 {
				RecordCDCEvent(jobID, jobName, "update", updates)
			}
			if deletes > 0 {
				RecordCDCEvent(jobID, jobName, "delete", deletes)
			}
			if errors > 0 {
				RecordCDCError(jobID, jobName, "replication_error")
			}
		}

		// Get lag from connector status (if available)
		// For now, we'll set a placeholder value
		// In production, this would query Kafka Connect for actual lag
		UpdateCDCLag(jobID, jobName, 0)
	}
}

// collectInitialLoadMetrics collects initial load job metrics
func (c *Collector) collectInitialLoadMetrics() {
	// Count jobs by status
	statuses := []string{"pending", "running", "completed", "failed", "cancelled"}
	for _, status := range statuses {
		var count int
		err := c.db.QueryRow(`SELECT COUNT(*) FROM initial_load_jobs WHERE status = $1`, status).Scan(&count)
		if err != nil {
			c.logger.Warn().Err(err).Str("status", status).Msg("Failed to count initial load jobs")
			continue
		}
		UpdateInitialLoadJobStatus(status, float64(count))
	}

	// Get progress for running jobs
	rows, err := c.db.Query(`
		SELECT id, name FROM initial_load_jobs WHERE status = 'running'
	`)
	if err != nil {
		c.logger.Warn().Err(err).Msg("Failed to query running initial load jobs")
		return
	}
	defer rows.Close()

	for rows.Next() {
		var jobID, jobName string
		if err := rows.Scan(&jobID, &jobName); err != nil {
			continue
		}

		// Calculate progress (placeholder - would need actual table counts)
		// For now, assume 50% progress for running jobs
		UpdateInitialLoadProgress(jobID, jobName, 50.0)
	}
}

// collectStreamMetrics collects stream metrics
func (c *Collector) collectStreamMetrics() {
	var count int
	err := c.db.QueryRow(`SELECT COUNT(*) FROM streams WHERE is_active = true`).Scan(&count)
	if err != nil {
		c.logger.Warn().Err(err).Msg("Failed to count active streams")
		return
	}
	UpdateStreamsActive(count)
}

// collectSystemMetrics collects system metrics
func (c *Collector) collectSystemMetrics() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	goroutines := runtime.NumGoroutine()
	memoryBytes := m.Alloc

	UpdateSystemMetrics(goroutines, memoryBytes)
}

// collectDBConnectionMetrics collects database connection pool metrics
func (c *Collector) collectDBConnectionMetrics() {
	stats := c.db.Stats()
	UpdateDBConnectionMetrics(stats.InUse, stats.Idle, int(stats.WaitCount))
}
