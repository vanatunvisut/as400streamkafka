// Package services provides business logic services.
package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/connectorclient"
	"github.com/datasync/internal/debezium"
	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
	"github.com/datasync/pkg/utils"
)

// InitialLoadService handles initial load job business logic.
// Initial load uses Debezium's snapshot mode to load data to Kafka.
type InitialLoadService struct {
	config          *config.Config
	jobRepo         *repository.InitialLoadJobRepository
	streamRepo      *repository.StreamRepository
	sourceRepo      *repository.SourceRepository
	debeziumClient  *debezium.ConnectClient
	connectorClient connectorclient.Client
	alertService    *AlertService
	cdcRepo         *repository.CDCJobRepository
	logger          zerolog.Logger

	// Running jobs tracking
	runningJobs map[uuid.UUID]context.CancelFunc
	jobsMu      sync.RWMutex
}

// NewInitialLoadService creates a new initial load service.
func NewInitialLoadService(cfg *config.Config, db *repository.DB, logger zerolog.Logger) *InitialLoadService {
	debeziumClient := debezium.NewConnectClient(cfg.Debezium.ConnectURL, logger)
	return &InitialLoadService{
		config:          cfg,
		jobRepo:         repository.NewInitialLoadJobRepository(db, logger),
		streamRepo:      repository.NewStreamRepository(db, logger),
		sourceRepo:      repository.NewSourceRepository(db, logger),
		debeziumClient:  debeziumClient,
		connectorClient: connectorclient.New(logger),
		alertService:    nil,
		cdcRepo:         repository.NewCDCJobRepository(db, logger),
		logger:          logger.With().Str("component", "initial_load_service").Logger(),
		runningJobs:     make(map[uuid.UUID]context.CancelFunc),
	}
}

// SetAlertService sets the alert service for sending notifications.
func (s *InitialLoadService) SetAlertService(alertService *AlertService) {
	s.alertService = alertService
}

// CreateJobRequest represents a request to create an initial load job.
type CreateJobRequest struct {
	Name               string      `json:"name"`
	SourceConnectionID uuid.UUID   `json:"source_connection_id"`
	StreamIDs          []uuid.UUID `json:"stream_ids"`
	BatchSize          int         `json:"batch_size,omitempty"`
	ParallelTables     int         `json:"parallel_tables,omitempty"`
}

// CreateJob creates a new initial load job for streaming to Kafka.
func (s *InitialLoadService) CreateJob(req CreateJobRequest, createdBy uuid.UUID) (*models.InitialLoadJob, error) {
	// Validate streams exist
	if len(req.StreamIDs) == 0 {
		return nil, errors.New("at least one stream is required")
	}

	// Verify all streams exist and belong to the source connection
	for _, streamID := range req.StreamIDs {
		stream, err := s.streamRepo.GetByID(streamID)
		if err != nil {
			return nil, fmt.Errorf("failed to get stream %s: %w", streamID.String(), err)
		}
		if stream == nil {
			return nil, fmt.Errorf("stream %s not found", streamID.String())
		}
		if stream.SourceConnectionID != req.SourceConnectionID {
			return nil, fmt.Errorf("stream %s does not belong to the specified source connection", streamID.String())
		}
	}

	// Build config
	configData := map[string]interface{}{
		"batch_size":      req.BatchSize,
		"parallel_tables": req.ParallelTables,
		"stream_ids":      req.StreamIDs,
	}
	if req.BatchSize == 0 {
		configData["batch_size"] = s.config.InitialLoad.BatchSize
	}
	if req.ParallelTables == 0 {
		configData["parallel_tables"] = s.config.InitialLoad.Workers
	}

	configJSON, _ := json.Marshal(configData)

	// Generate job name if not provided
	name := req.Name
	if name == "" {
		name = fmt.Sprintf("Initial Load %s", time.Now().Format("2006-01-02 15:04"))
	}

	// Use first stream's ID for stream_id field
	var streamID *uuid.UUID
	if len(req.StreamIDs) > 0 {
		streamID = &req.StreamIDs[0]
	}

	job := &models.InitialLoadJob{
		ID:                 uuid.New(),
		Name:               name,
		Status:             "pending",
		SourceConnectionID: req.SourceConnectionID,
		StreamID:           streamID,
		Config:             string(configJSON),
		TotalTables:        len(req.StreamIDs),
		CreatedBy:          createdBy,
	}

	if err := s.jobRepo.Create(job); err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	s.logger.Info().
		Str("id", job.ID.String()).
		Int("streams", len(req.StreamIDs)).
		Msg("Initial load job created (Kafka-only)")

	return job, nil
}

// List retrieves all initial load jobs.
func (s *InitialLoadService) List(limit, offset int) ([]*models.InitialLoadJob, int, error) {
	jobs, err := s.jobRepo.List(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.jobRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	return jobs, total, nil
}

// Get retrieves an initial load job by ID.
func (s *InitialLoadService) Get(id uuid.UUID) (*models.InitialLoadJob, error) {
	return s.jobRepo.GetByID(id)
}

// StartJob starts an initial load job.
func (s *InitialLoadService) StartJob(id uuid.UUID) error {
	job, err := s.jobRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get job: %w", err)
	}
	if job == nil {
		return errors.New("initial load job not found")
	}

	if job.Status != "pending" && job.Status != "paused" {
		return fmt.Errorf("job cannot be started from status: %s", job.Status)
	}

	// Check if already running
	s.jobsMu.RLock()
	if _, running := s.runningJobs[id]; running {
		s.jobsMu.RUnlock()
		return errors.New("job is already running")
	}
	s.jobsMu.RUnlock()

	// Update status to running
	if err := s.jobRepo.UpdateStatus(id, "running"); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	// Start the job in a goroutine
	ctx, cancel := context.WithCancel(context.Background())

	s.jobsMu.Lock()
	s.runningJobs[id] = cancel
	s.jobsMu.Unlock()

	go s.runJob(ctx, id)

	s.logger.Info().Str("id", id.String()).Msg("Initial load job started")

	return nil
}

// runJob runs the initial load job using Debezium's snapshot mode to Kafka.
func (s *InitialLoadService) runJob(ctx context.Context, jobID uuid.UUID) {
	defer func() {
		s.jobsMu.Lock()
		delete(s.runningJobs, jobID)
		s.jobsMu.Unlock()
	}()

	job, err := s.jobRepo.GetByID(jobID)
	if err != nil {
		s.logger.Error().Err(err).Str("job_id", jobID.String()).Msg("Failed to get job for execution")
		_ = s.jobRepo.SetError(jobID, err.Error())
		return
	}

	// Parse config to get stream IDs
	var configData map[string]interface{}
	if err := json.Unmarshal([]byte(job.Config), &configData); err != nil {
		s.logger.Error().Err(err).Msg("Failed to parse job config")
		_ = s.jobRepo.SetError(jobID, "Failed to parse job config")
		return
	}

	streamIDsRaw, ok := configData["stream_ids"].([]interface{})
	if !ok || len(streamIDsRaw) == 0 {
		s.logger.Warn().Str("job_id", jobID.String()).Msg("No streams to process")
		_ = s.jobRepo.UpdateStatus(jobID, "completed")
		return
	}

	// Get source connection
	source, err := s.sourceRepo.GetByID(job.SourceConnectionID)
	if err != nil || source == nil {
		s.logger.Error().Err(err).Msg("Failed to get source connection")
		_ = s.jobRepo.SetError(jobID, "Source connection not found")
		return
	}

	// Decrypt source password
	sourcePassword, err := utils.Decrypt(source.PasswordEncrypt, s.config.Encryption.Key)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to decrypt source password")
		_ = s.jobRepo.SetError(jobID, "Failed to decrypt source password")
		return
	}

	// Collect table names from streams
	var tableNames []string
	for _, streamIDRaw := range streamIDsRaw {
		streamIDStr, ok := streamIDRaw.(string)
		if !ok {
			continue
		}
		streamID, err := uuid.Parse(streamIDStr)
		if err != nil {
			continue
		}
		stream, err := s.streamRepo.GetByID(streamID)
		if err != nil || stream == nil {
			s.logger.Warn().Str("stream_id", streamIDStr).Msg("Stream not found, skipping")
			continue
		}
		// Qualify table name with library
		if strings.Contains(stream.SourceTable, ".") {
			tableNames = append(tableNames, stream.SourceTable)
		} else {
			tableNames = append(tableNames, fmt.Sprintf("%s.%s", source.Library, stream.SourceTable))
		}
	}

	if len(tableNames) == 0 {
		s.logger.Warn().Str("job_id", jobID.String()).Msg("No valid tables to process")
		_ = s.jobRepo.UpdateStatus(jobID, "completed")
		return
	}

	s.logger.Info().
		Str("job_id", jobID.String()).
		Int("tables", len(tableNames)).
		Msg("Starting initial load via Debezium snapshot to Kafka")

	// Query source row counts for progress tracking
	var sourceTotalRows int64
	for _, tableName := range tableNames {
		parts := strings.Split(tableName, ".")
		sourceTable := parts[len(parts)-1]
		rowCount, err := s.connectorClient.GetTableRowCount(ctx, job.SourceConnectionID, sourceTable)
		if err != nil {
			s.logger.Warn().Err(err).Str("table", sourceTable).Msg("Failed to get source row count")
		} else if rowCount != nil {
			sourceTotalRows += rowCount.RowCount
			s.logger.Info().Str("table", sourceTable).Int64("rows", rowCount.RowCount).Msg("Source table row count")
		}
	}
	if sourceTotalRows > 0 {
		if err := s.jobRepo.UpdateTotalRows(jobID, sourceTotalRows); err != nil {
			s.logger.Warn().Err(err).Int64("total", sourceTotalRows).Msg("Failed to set total rows")
		}
	}

	// Create Debezium source connector with snapshot mode
	shortID := jobID.String()[:8]
	sourceConnName := fmt.Sprintf("400stream-il-%s", shortID)

	// Use configured batch size for snapshot fetch size (higher = faster initial load)
	snapshotFetchSize := s.config.InitialLoad.BatchSize
	if snapshotFetchSize == 0 {
		snapshotFetchSize = 50000 // default for fast initial load
	}

	connectorCfg := debezium.NewAS400ConnectorConfig(sourceConnName).
		WithConnection(source.Host, source.Port, source.Username, sourcePassword).
		WithLibrary(source.Library).
		WithTables(tableNames).
		WithTopicPrefix(s.config.Debezium.TopicPrefix).
		WithSnapshotMode(debezium.SnapshotModeInitial).
		WithSnapshotFetchSize(snapshotFetchSize).
		WithPollInterval(s.config.Debezium.PollIntervalMs)

	_, err = s.debeziumClient.CreateConnector(ctx, connectorCfg.ToConnectorConfig())
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to create source connector")
		_ = s.jobRepo.SetError(jobID, fmt.Sprintf("Failed to create source connector: %s", err.Error()))
		return
	}

	s.logger.Info().
		Str("job_id", jobID.String()).
		Str("connector", sourceConnName).
		Int("tables", len(tableNames)).
		Msg("Debezium source connector created for initial load")

	// Monitor snapshot progress
	s.monitorInitialLoadProgress(ctx, jobID, sourceConnName, sourceTotalRows)
}

// monitorInitialLoadProgress monitors the Debezium snapshot progress.
func (s *InitialLoadService) monitorInitialLoadProgress(ctx context.Context, jobID uuid.UUID, sourceConnectorName string, sourceTotalRows int64) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	snapshotStarted := false
	var snapshotStartTime time.Time
	var lastOffset string
	stableOffsetCount := 0
	maxStableOffsetChecks := 15 // 30 seconds (15 checks * 2 seconds) of no offset change = complete

	s.logger.Info().
		Str("job_id", jobID.String()).
		Str("connector", sourceConnectorName).
		Int64("expected_rows", sourceTotalRows).
		Msg("Starting initial load progress monitoring")

	for {
		select {
		case <-ctx.Done():
			s.logger.Info().Str("job_id", jobID.String()).Msg("Initial load monitoring cancelled")
			_ = s.debeziumClient.DeleteConnector(context.Background(), sourceConnectorName)
			return

		case <-ticker.C:
			// Check connector status
			status, err := s.debeziumClient.GetConnectorStatus(ctx, sourceConnectorName)
			if err != nil {
				errStr := err.Error()
				if strings.Contains(errStr, "404") || strings.Contains(errStr, "not found") {
					// Connector gone - check job status
					job, _ := s.jobRepo.GetByID(jobID)
					if job != nil && (job.Status == "completed" || job.Status == "cancelled" || job.Status == "failed") {
						return
					}
				}
				s.logger.Warn().Err(err).Msg("Failed to get connector status")
				continue
			}

			connStatus := debezium.ParseConnectorStatus(status)

			// Check for failures
			if connStatus.FailedTasks > 0 {
				s.logger.Error().Str("error", connStatus.ErrorMessage).Msg("Connector task failed during initial load")
				_ = s.jobRepo.SetError(jobID, connStatus.ErrorMessage)
				_ = s.debeziumClient.DeleteConnector(context.Background(), sourceConnectorName)
				return
			}

			// Check if connector is running
			if connStatus.State != "RUNNING" || connStatus.RunningTasks == 0 {
				s.logger.Debug().Str("state", connStatus.State).Msg("Connector not running yet")
				continue
			}

			if !snapshotStarted {
				snapshotStarted = true
				snapshotStartTime = time.Now()
				s.logger.Info().Str("job_id", jobID.String()).Msg("Snapshot has started")
			}

			// Get connector offsets to detect snapshot completion
			offsets, err := s.debeziumClient.GetConnectorOffsets(ctx, sourceConnectorName)
			if err != nil {
				s.logger.Debug().Err(err).Msg("Failed to get connector offsets")
				// Continue monitoring even if offsets not available
			}

			// Check offset for snapshot completion
			currentOffset := ""
			snapshotComplete := false
			if offsets != nil && len(offsets.Offsets) > 0 {
				// Serialize offset for comparison
				offsetJSON, _ := json.Marshal(offsets.Offsets[0].Offset)
				currentOffset = string(offsetJSON)

				// Check if snapshot field indicates completion
				// Debezium sets snapshot=false or removes it after snapshot completes
				for _, o := range offsets.Offsets {
					if snapshot, ok := o.Offset["snapshot"]; ok {
						// snapshot=true means still in snapshot phase
						// snapshot=false or "last" means snapshot completing/completed
						if snapStr, isStr := snapshot.(string); isStr {
							if snapStr == "false" || snapStr == "last" {
								snapshotComplete = true
							}
						} else if snapBool, isBool := snapshot.(bool); isBool && !snapBool {
							snapshotComplete = true
						}
					} else {
						// No snapshot field means snapshot is complete (streaming mode)
						snapshotComplete = true
					}
				}
			}

			// If snapshot explicitly marked complete, finish immediately
			if snapshotComplete {
				elapsed := time.Since(snapshotStartTime)
				s.logger.Info().
					Str("job_id", jobID.String()).
					Dur("elapsed", elapsed).
					Msg("Snapshot marked complete in connector offsets")

				s.completeInitialLoad(jobID, sourceConnectorName, sourceTotalRows)
				return
			}

			// Track offset changes to detect when data loading stops
			if currentOffset != "" {
				if currentOffset == lastOffset {
					stableOffsetCount++
					s.logger.Debug().
						Int("stable_count", stableOffsetCount).
						Int("max_checks", maxStableOffsetChecks).
						Msg("Offset unchanged")
				} else {
					// Offset changed - reset counter, data still being loaded
					stableOffsetCount = 0
					lastOffset = currentOffset
					s.logger.Debug().Msg("Offset changed - data still loading")
				}
			}

			// Log progress periodically
			elapsed := time.Since(snapshotStartTime)
			if int(elapsed.Seconds())%10 == 0 {
				s.logger.Info().
					Str("job_id", jobID.String()).
					Dur("elapsed", elapsed).
					Int64("expected_rows", sourceTotalRows).
					Int("stable_checks", stableOffsetCount).
					Msg("Snapshot in progress")
			}

			// Completion detection: offset stable for extended period
			// This means connector finished reading source data
			if snapshotStarted && stableOffsetCount >= maxStableOffsetChecks {
				elapsed := time.Since(snapshotStartTime)
				s.logger.Info().
					Str("job_id", jobID.String()).
					Dur("elapsed", elapsed).
					Msg("Offset stable for 30 seconds - snapshot complete")

				s.completeInitialLoad(jobID, sourceConnectorName, sourceTotalRows)
				return
			}
		}
	}
}

// completeInitialLoad marks an initial load job as completed.
func (s *InitialLoadService) completeInitialLoad(jobID uuid.UUID, sourceConnectorName string, finalRowCount int64) {
	ctx := context.Background()

	s.logger.Info().
		Str("job_id", jobID.String()).
		Int64("rows", finalRowCount).
		Msg("Completing initial load job")

	// Delete the source connector
	if err := s.debeziumClient.DeleteConnector(ctx, sourceConnectorName); err != nil {
		s.logger.Warn().Err(err).Str("connector", sourceConnectorName).Msg("Failed to delete source connector")
	}

	// Update job with final progress
	if finalRowCount > 0 {
		if err := s.jobRepo.UpdateProgress(jobID, finalRowCount, 1); err != nil {
			s.logger.Warn().Err(err).Msg("Failed to update job progress")
		}
		if err := s.jobRepo.UpdateTotalRows(jobID, finalRowCount); err != nil {
			s.logger.Warn().Err(err).Msg("Failed to update total rows")
		}
	}

	// Mark job as completed
	if err := s.jobRepo.UpdateStatus(jobID, "completed"); err != nil {
		s.logger.Error().Err(err).Str("job_id", jobID.String()).Msg("Failed to update job status to completed")
		return
	}

	s.logger.Info().Str("job_id", jobID.String()).Int64("rows", finalRowCount).Msg("Initial load job completed successfully")
}

// PauseJob pauses an initial load job.
func (s *InitialLoadService) PauseJob(id uuid.UUID) error {
	job, err := s.jobRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get job: %w", err)
	}
	if job == nil {
		return errors.New("initial load job not found")
	}

	if job.Status != "running" {
		return fmt.Errorf("job cannot be paused from status: %s", job.Status)
	}

	// Cancel the running goroutine
	s.jobsMu.Lock()
	if cancel, exists := s.runningJobs[id]; exists {
		cancel()
		delete(s.runningJobs, id)
	}
	s.jobsMu.Unlock()

	// Pause Debezium connector
	ctx := context.Background()
	shortID := id.String()[:8]
	sourceConn := fmt.Sprintf("400stream-il-%s", shortID)
	if err := s.debeziumClient.PauseConnector(ctx, sourceConn); err != nil {
		s.logger.Warn().Err(err).Str("connector", sourceConn).Msg("Failed to pause source connector")
	}

	if err := s.jobRepo.UpdateStatus(id, "paused"); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	s.logger.Info().Str("id", id.String()).Msg("Initial load job paused")
	return nil
}

// ResumeJob resumes an initial load job.
func (s *InitialLoadService) ResumeJob(id uuid.UUID) error {
	job, err := s.jobRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get job: %w", err)
	}
	if job == nil {
		return errors.New("initial load job not found")
	}

	if job.Status != "paused" {
		return fmt.Errorf("job cannot be resumed from status: %s", job.Status)
	}

	// Resume Debezium connector
	ctx := context.Background()
	shortID := id.String()[:8]
	sourceConn := fmt.Sprintf("400stream-il-%s", shortID)
	if err := s.debeziumClient.ResumeConnector(ctx, sourceConn); err != nil {
		s.logger.Warn().Err(err).Str("connector", sourceConn).Msg("Failed to resume source connector")
	}

	// Update status
	if err := s.jobRepo.UpdateStatus(id, "running"); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	// Start monitoring goroutine
	monitorCtx, cancel := context.WithCancel(context.Background())

	s.jobsMu.Lock()
	s.runningJobs[id] = cancel
	s.jobsMu.Unlock()

	go s.monitorInitialLoadProgress(monitorCtx, id, sourceConn, job.TotalRows)

	s.logger.Info().Str("id", id.String()).Msg("Initial load job resumed")
	return nil
}

// CancelJob cancels an initial load job.
func (s *InitialLoadService) CancelJob(id uuid.UUID) error {
	job, err := s.jobRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get job: %w", err)
	}
	if job == nil {
		return errors.New("initial load job not found")
	}

	if job.Status == "completed" || job.Status == "cancelled" {
		return fmt.Errorf("job is already %s", job.Status)
	}

	// Cancel the running goroutine if exists
	s.jobsMu.Lock()
	if cancel, exists := s.runningJobs[id]; exists {
		cancel()
		delete(s.runningJobs, id)
	}
	s.jobsMu.Unlock()

	// Delete Debezium connector
	ctx := context.Background()
	shortID := id.String()[:8]
	sourceConn := fmt.Sprintf("400stream-il-%s", shortID)
	_ = s.debeziumClient.DeleteConnector(ctx, sourceConn)

	if err := s.jobRepo.UpdateStatus(id, "cancelled"); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	s.logger.Info().Str("id", id.String()).Msg("Initial load job cancelled")
	return nil
}

// DeleteJob deletes an initial load job.
func (s *InitialLoadService) DeleteJob(id uuid.UUID) error {
	job, err := s.jobRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get job: %w", err)
	}
	if job == nil {
		return errors.New("initial load job not found")
	}

	// Don't delete running jobs
	if job.Status == "running" {
		return errors.New("cannot delete a running job, cancel it first")
	}

	// Delete Debezium connector if it exists
	ctx := context.Background()
	shortID := id.String()[:8]
	sourceConn := fmt.Sprintf("400stream-il-%s", shortID)
	_ = s.debeziumClient.DeleteConnector(ctx, sourceConn)

	if err := s.jobRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete job: %w", err)
	}

	s.logger.Info().Str("id", id.String()).Msg("Initial load job deleted")
	return nil
}

// GetJobProgress retrieves the progress information for a job.
func (s *InitialLoadService) GetJobProgress(jobID uuid.UUID) (*JobProgress, error) {
	job, err := s.jobRepo.GetByID(jobID)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, errors.New("job not found")
	}

	progress := &JobProgress{
		JobID:              jobID,
		Status:             job.Status,
		TotalTables:        job.TotalTables,
		CompletedTables:    job.CompletedTables,
		TotalRows:          job.TotalRows,
		ProcessedRows:      job.ProcessedRows,
		StartedAt:          job.StartedAt,
		CompletedAt:        job.CompletedAt,
		ProgressPercentage: 0,
		ETA:                "",
		ErrorMessage:       job.ErrorMessage,
	}

	// Calculate progress percentage
	if job.TotalRows > 0 && job.TotalRows >= job.ProcessedRows {
		progress.ProgressPercentage = float64(job.ProcessedRows) / float64(job.TotalRows) * 100
	} else if job.TotalTables > 0 {
		progress.ProgressPercentage = float64(job.CompletedTables) / float64(job.TotalTables) * 100
	}

	// Calculate ETA if job is running
	if job.Status == "running" && job.StartedAt != nil && job.ProcessedRows > 0 && job.TotalRows > 0 {
		elapsed := time.Since(*job.StartedAt).Seconds()
		if elapsed > 0 {
			rowsPerSecond := float64(job.ProcessedRows) / elapsed
			remainingRows := job.TotalRows - job.ProcessedRows
			if rowsPerSecond > 0 && remainingRows > 0 {
				etaSeconds := float64(remainingRows) / rowsPerSecond
				progress.ETA = formatDuration(time.Duration(etaSeconds) * time.Second)
			}
		}
	}

	return progress, nil
}

// JobProgress represents detailed progress information for a job.
type JobProgress struct {
	JobID              uuid.UUID  `json:"job_id"`
	Status             string     `json:"status"`
	TotalTables        int        `json:"total_tables"`
	CompletedTables    int        `json:"completed_tables"`
	TotalRows          int64      `json:"total_rows"`
	ProcessedRows      int64      `json:"processed_rows"`
	ProgressPercentage float64    `json:"progress_percentage"`
	ETA                string     `json:"eta,omitempty"`
	StartedAt          *time.Time `json:"started_at,omitempty"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
	ErrorMessage       *string    `json:"error_message,omitempty"`
}

// formatDuration formats a duration into a human-readable string.
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d seconds", int(d.Seconds()))
	} else if d < time.Hour {
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	} else if d < 24*time.Hour {
		hours := int(d.Hours())
		minutes := int(d.Minutes()) % 60
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	return fmt.Sprintf("%dd %dh", days, hours)
}
