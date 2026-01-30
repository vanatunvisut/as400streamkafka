// Package services provides business logic services.
package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/debezium"
	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
)

// HealthMonitor monitors CDC job connector health and collects metrics.
type HealthMonitor struct {
	config          *config.Config
	cdcRepo         *repository.CDCJobRepository
	dlqRepo         *repository.DLQRepository
	debeziumClient  *debezium.ConnectClient
	alertService    *AlertService
	logger          zerolog.Logger

	// Job tracking
	mu              sync.RWMutex
	monitoredJobs   map[uuid.UUID]*jobMonitor

	// Shutdown
	ctx             context.Context
	cancel          context.CancelFunc
	wg              sync.WaitGroup
}

// jobMonitor tracks monitoring state for a single CDC job.
type jobMonitor struct {
	jobID         uuid.UUID
	connectorName string
	ctx           context.Context
	cancel        context.CancelFunc
	failureCount  int
	lastHealthy   time.Time
	lastMetrics   time.Time
}

// HealthStatus represents the current health status of a CDC job.
type HealthStatus struct {
	JobID           uuid.UUID                 `json:"job_id"`
	ConnectorStatus *debezium.ConnectorStatus `json:"connector_status,omitempty"`
	IsHealthy       bool                      `json:"is_healthy"`
	LastHealthCheck time.Time                 `json:"last_health_check"`
	FailureCount    int                       `json:"failure_count"`
	LastError       string                    `json:"last_error,omitempty"`
	LatestMetrics   *models.CDCMetrics        `json:"latest_metrics,omitempty"`
}

// NewHealthMonitor creates a new CDC health monitor.
func NewHealthMonitor(cfg *config.Config, cdcRepo *repository.CDCJobRepository, debeziumClient *debezium.ConnectClient, logger zerolog.Logger, db *repository.DB) *HealthMonitor {
	ctx, cancel := context.WithCancel(context.Background())

	return &HealthMonitor{
		config:         cfg,
		cdcRepo:        cdcRepo,
		dlqRepo:        repository.NewDLQRepository(db, logger),
		debeziumClient: debeziumClient,
		alertService:   nil, // Will be set via SetAlertService
		logger:         logger.With().Str("component", "cdc_health_monitor").Logger(),
		monitoredJobs:  make(map[uuid.UUID]*jobMonitor),
		ctx:            ctx,
		cancel:         cancel,
	}
}

// SetAlertService sets the alert service for sending notifications.
func (h *HealthMonitor) SetAlertService(alertService *AlertService) {
	h.alertService = alertService
}

// StartMonitoring starts monitoring a CDC job.
func (h *HealthMonitor) StartMonitoring(jobID uuid.UUID, connectorName string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Check if already monitoring
	if _, exists := h.monitoredJobs[jobID]; exists {
		h.logger.Warn().Str("job_id", jobID.String()).Msg("Job is already being monitored")
		return
	}

	// Create job monitor context
	jobCtx, jobCancel := context.WithCancel(h.ctx)

	monitor := &jobMonitor{
		jobID:        jobID,
		connectorName: connectorName,
		ctx:          jobCtx,
		cancel:       jobCancel,
		failureCount: 0,
		lastHealthy:  time.Now(),
		lastMetrics:  time.Now(),
	}

	h.monitoredJobs[jobID] = monitor

	// Start monitoring goroutine
	h.wg.Add(1)
	go h.monitorJob(monitor)

	h.logger.Info().
		Str("job_id", jobID.String()).
		Str("connector", connectorName).
		Msg("Started health monitoring for CDC job")
}

// StopMonitoring stops monitoring a CDC job.
func (h *HealthMonitor) StopMonitoring(jobID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	monitor, exists := h.monitoredJobs[jobID]
	if !exists {
		return
	}

	// Cancel job context
	monitor.cancel()

	// Remove from monitored jobs
	delete(h.monitoredJobs, jobID)

	h.logger.Info().
		Str("job_id", jobID.String()).
		Msg("Stopped health monitoring for CDC job")
}

// GetHealthStatus returns the current health status for a CDC job.
func (h *HealthMonitor) GetHealthStatus(jobID uuid.UUID) (*HealthStatus, error) {
	h.mu.RLock()
	monitor, exists := h.monitoredJobs[jobID]
	h.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("job is not being monitored")
	}

	status := &HealthStatus{
		JobID:           jobID,
		IsHealthy:       true,
		LastHealthCheck: monitor.lastHealthy,
		FailureCount:    monitor.failureCount,
	}

	// Get connector status
	if monitor.connectorName != "" {
		connStatus, err := h.debeziumClient.GetConnectorStatus(h.ctx, monitor.connectorName)
		if err != nil {
			status.IsHealthy = false
			status.LastError = err.Error()
		} else {
			status.ConnectorStatus = connStatus
			if connStatus.Connector.State != "RUNNING" {
				status.IsHealthy = false
				status.LastError = fmt.Sprintf("Source connector state: %s", connStatus.Connector.State)
			}
		}
	}

	// Get latest metrics
	metrics, err := h.cdcRepo.GetLatestMetrics(jobID)
	if err != nil {
		h.logger.Warn().Err(err).Msg("Failed to get latest metrics")
	} else {
		status.LatestMetrics = metrics
	}

	return status, nil
}

// Shutdown gracefully shuts down the health monitor.
func (h *HealthMonitor) Shutdown() {
	h.logger.Info().Msg("Shutting down health monitor")

	// Cancel main context
	h.cancel()

	// Stop all job monitors
	h.mu.Lock()
	for jobID, monitor := range h.monitoredJobs {
		monitor.cancel()
		h.logger.Debug().Str("job_id", jobID.String()).Msg("Cancelled job monitor")
	}
	h.mu.Unlock()

	// Wait for all goroutines to finish
	h.wg.Wait()

	h.logger.Info().Msg("Health monitor shutdown complete")
}

// monitorJob monitors a single CDC job in a background goroutine.
func (h *HealthMonitor) monitorJob(monitor *jobMonitor) {
	defer h.wg.Done()

	// Poll interval from config (default 30 seconds)
	pollInterval := h.config.CDC.HealthCheckInterval
	if pollInterval == 0 {
		pollInterval = 30 * time.Second
	}
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	// Metrics collection interval from config (default 60 seconds)
	metricsInterval := h.config.CDC.MetricsInterval
	if metricsInterval == 0 {
		metricsInterval = 60 * time.Second
	}
	metricsTicker := time.NewTicker(metricsInterval)
	defer metricsTicker.Stop()

	h.logger.Debug().
		Str("job_id", monitor.jobID.String()).
		Str("connector", monitor.connectorName).
		Dur("health_check_interval", pollInterval).
		Dur("metrics_interval", metricsInterval).
		Msg("Job monitoring goroutine started")

	for {
		select {
		case <-monitor.ctx.Done():
			h.logger.Debug().Str("job_id", monitor.jobID.String()).Msg("Job monitoring goroutine stopped")
			return

		case <-ticker.C:
			// Perform health check
			h.checkJobHealth(monitor)

		case <-metricsTicker.C:
			// Collect and store metrics
			h.collectMetrics(monitor)
		}
	}
}

// checkJobHealth performs a health check on a CDC job.
func (h *HealthMonitor) checkJobHealth(monitor *jobMonitor) {
	logger := h.logger.With().
		Str("job_id", monitor.jobID.String()).
		Str("connector", monitor.connectorName).
		Logger()

	logger.Debug().Msg("Performing health check")

	// Get connector status
	status, err := h.debeziumClient.GetConnectorStatus(monitor.ctx, monitor.connectorName)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to get connector status")
		h.handleConnectorFailure(monitor, fmt.Sprintf("Failed to get connector status: %s", err.Error()))
		return
	}

	// Check connector state
	connectorState := status.Connector.State
	logger.Debug().Str("state", connectorState).Msg("Connector state")

	switch connectorState {
	case "RUNNING":
		// Connector is healthy
		if monitor.failureCount > 0 {
			logger.Info().Msg("Connector recovered")
		}
		monitor.failureCount = 0
		monitor.lastHealthy = time.Now()

		// Clear error message in database
		if err := h.cdcRepo.UpdateStatusWithError(monitor.jobID, "running", ""); err != nil {
			logger.Warn().Err(err).Msg("Failed to clear error message")
		}

	case "FAILED":
		// Connector has failed
		logger.Warn().Msg("Connector has failed")
		h.handleConnectorFailure(monitor, fmt.Sprintf("Connector state: FAILED"))

		// Attempt automatic restart if under retry limit
		if monitor.failureCount <= h.config.CDC.MaxRetries {
			logger.Info().Int("attempt", monitor.failureCount).Msg("Attempting to restart connector")
			if err := h.debeziumClient.RestartConnector(monitor.ctx, monitor.connectorName); err != nil {
				logger.Error().Err(err).Msg("Failed to restart connector")
			} else {
				logger.Info().Msg("Connector restart initiated")
			}
		} else {
			logger.Error().
				Int("failure_count", monitor.failureCount).
				Int("max_retries", h.config.CDC.MaxRetries).
				Msg("Max retries exceeded, connector will not be restarted automatically")
		}

	case "PAUSED":
		logger.Info().Msg("Connector is paused")
		// Don't count as failure, job is intentionally paused

	case "UNASSIGNED":
		logger.Warn().Msg("Connector is unassigned")
		h.handleConnectorFailure(monitor, "Connector state: UNASSIGNED")

	default:
		logger.Warn().Str("state", connectorState).Msg("Unexpected connector state")
	}

}

// handleConnectorFailure handles a connector failure.
func (h *HealthMonitor) handleConnectorFailure(monitor *jobMonitor, errorMsg string) {
	monitor.failureCount++

	logger := h.logger.With().
		Str("job_id", monitor.jobID.String()).
		Str("connector", monitor.connectorName).
		Int("failure_count", monitor.failureCount).
		Logger()

	logger.Warn().Str("error", errorMsg).Msg("Connector failure detected")

	// Update job status in database
	status := "error"
	if monitor.failureCount <= h.config.CDC.MaxRetries {
		status = "running" // Keep as running if we're retrying
		errorMsg = fmt.Sprintf("%s (retry %d/%d)", errorMsg, monitor.failureCount, h.config.CDC.MaxRetries)
	} else {
		errorMsg = fmt.Sprintf("%s (max retries exceeded)", errorMsg)

		// Trigger alert if max retries exceeded
		if h.alertService != nil {
			// Get job details for alert
			job, err := h.cdcRepo.GetByID(monitor.jobID)
			if err == nil && job != nil {
				h.alertService.TriggerConnectorHealthAlert(
					monitor.connectorName,
					"Debezium",
					errorMsg,
				)
			}
		}
	}

	if err := h.cdcRepo.UpdateStatusWithError(monitor.jobID, status, errorMsg); err != nil {
		logger.Error().Err(err).Msg("Failed to update job status with error")
	}
}

// collectMetrics collects and stores CDC metrics.
func (h *HealthMonitor) collectMetrics(monitor *jobMonitor) {
	logger := h.logger.With().
		Str("job_id", monitor.jobID.String()).
		Logger()

	logger.Debug().Msg("Collecting metrics")

	// Get connector status for metrics
	status, err := h.debeziumClient.GetConnectorStatus(monitor.ctx, monitor.connectorName)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to get connector status for metrics")
		return
	}

	// Calculate metrics
	metrics := &models.CDCMetrics{
		CDCJobID:     monitor.jobID,
		Timestamp:    time.Now(),
		LagMs:        0, // TODO: Calculate actual lag from Kafka topic offsets
		InsertsCount: 0, // TODO: Extract from connector metrics
		UpdatesCount: 0, // TODO: Extract from connector metrics
		DeletesCount: 0, // TODO: Extract from connector metrics
		ErrorsCount:  monitor.failureCount,
	}

	// Check for task failures
	for _, task := range status.Tasks {
		if task.State == "FAILED" {
			metrics.ErrorsCount++
		}
	}

	// Store metrics
	if err := h.cdcRepo.CreateMetrics(metrics); err != nil {
		logger.Error().Err(err).Msg("Failed to store CDC metrics")
	} else {
		logger.Debug().
			Int("errors", metrics.ErrorsCount).
			Msg("Metrics stored successfully")
		monitor.lastMetrics = time.Now()
	}

	// Collect DLQ metrics if DLQ is enabled
	if h.config.CDC.DLQEnabled {
		h.collectDLQMetrics(monitor.jobID)
	}
}

// collectDLQMetrics collects DLQ metrics for a job.
func (h *HealthMonitor) collectDLQMetrics(jobID uuid.UUID) {
	logger := h.logger.With().Str("job_id", jobID.String()).Logger()

	// Get DLQ counts
	totalCount, err := h.dlqRepo.CountByJobID(jobID)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to count DLQ messages")
		return
	}

	if totalCount == 0 {
		return // No DLQ messages, skip
	}

	pendingCount, _ := h.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusPending)
	failedCount, _ := h.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusFailed)
	resolvedCount, _ := h.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusResolved)

	// Store DLQ metrics
	dlqMetrics := &models.CDCDLQMetrics{
		CDCJobID:         jobID,
		Timestamp:        time.Now(),
		TotalMessages:    totalCount,
		PendingMessages:  pendingCount,
		FailedMessages:   failedCount,
		ResolvedMessages: resolvedCount,
	}

	if err := h.dlqRepo.CreateMetrics(dlqMetrics); err != nil {
		logger.Error().Err(err).Msg("Failed to store DLQ metrics")
	} else {
		logger.Debug().
			Int("total", totalCount).
			Int("pending", pendingCount).
			Int("failed", failedCount).
			Msg("DLQ metrics collected")
	}
}

// RestoreMonitoring restores monitoring for all running CDC jobs (call on startup).
func (h *HealthMonitor) RestoreMonitoring() error {
	h.logger.Info().Msg("Restoring health monitoring for running CDC jobs")

	// Get all running CDC jobs
	runningJobs, err := h.cdcRepo.ListByStatus("running")
	if err != nil {
		return fmt.Errorf("failed to list running CDC jobs: %w", err)
	}

	h.logger.Info().Int("count", len(runningJobs)).Msg("Found running CDC jobs")

	// Start monitoring for each running job
	for _, job := range runningJobs {
		if job.ConnectorName == nil || *job.ConnectorName == "" {
			h.logger.Warn().
				Str("job_id", job.ID.String()).
				Msg("Running job has no connector name, skipping")
			continue
		}

		h.StartMonitoring(job.ID, *job.ConnectorName)
	}

	return nil
}

// GetAllHealthStatuses returns health status for all monitored jobs.
func (h *HealthMonitor) GetAllHealthStatuses() ([]*HealthStatus, error) {
	h.mu.RLock()
	jobIDs := make([]uuid.UUID, 0, len(h.monitoredJobs))
	for jobID := range h.monitoredJobs {
		jobIDs = append(jobIDs, jobID)
	}
	h.mu.RUnlock()

	statuses := make([]*HealthStatus, 0, len(jobIDs))
	for _, jobID := range jobIDs {
		status, err := h.GetHealthStatus(jobID)
		if err != nil {
			h.logger.Warn().Err(err).Str("job_id", jobID.String()).Msg("Failed to get health status")
			continue
		}
		statuses = append(statuses, status)
	}

	return statuses, nil
}
