// Package services provides business logic services.
package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/debezium"
	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
	"github.com/datasync/pkg/utils"
)

// CDCService handles CDC job business logic for streaming to Kafka.
type CDCService struct {
	config         *config.Config
	cdcRepo        *repository.CDCJobRepository
	streamRepo     *repository.StreamRepository
	sourceRepo     *repository.SourceRepository
	debeziumClient *debezium.ConnectClient
	healthMonitor  *HealthMonitor
	logger         zerolog.Logger
}

// NewCDCService creates a new CDC service.
func NewCDCService(cfg *config.Config, db *repository.DB, logger zerolog.Logger) *CDCService {
	debeziumClient := debezium.NewConnectClient(cfg.Debezium.ConnectURL, logger)
	cdcRepo := repository.NewCDCJobRepository(db, logger)
	healthMonitor := NewHealthMonitor(cfg, cdcRepo, debeziumClient, logger, db)

	return &CDCService{
		config:         cfg,
		cdcRepo:        cdcRepo,
		streamRepo:     repository.NewStreamRepository(db, logger),
		sourceRepo:     repository.NewSourceRepository(db, logger),
		debeziumClient: debeziumClient,
		healthMonitor:  healthMonitor,
		logger:         logger.With().Str("component", "cdc_service").Logger(),
	}
}

// CreateJobInput represents input for creating a CDC job.
type CreateJobInput struct {
	Name               string
	StreamID           uuid.UUID
	SourceConnectionID uuid.UUID
	Tables             []string
	SnapshotMode       string
	JournalName        string
	JournalLibrary     string
	CreatedBy          uuid.UUID
}

// CreateJob creates a new CDC job from a stream.
func (s *CDCService) CreateJob(streamID uuid.UUID, journalName, journalLibrary string, createdBy uuid.UUID) (*models.CDCJob, error) {
	// Get stream to get source connection
	stream, err := s.streamRepo.GetByID(streamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get stream: %w", err)
	}
	if stream == nil {
		return nil, errors.New("stream not found")
	}

	// Check for existing active CDC job on this stream
	existingJob, err := s.cdcRepo.GetActiveJobByStreamID(streamID)
	if err != nil {
		return nil, fmt.Errorf("failed to check for existing CDC jobs: %w", err)
	}
	if existingJob != nil {
		return nil, fmt.Errorf("stream is already in use by CDC job \"%s\" (status: %s)", existingJob.Name, existingJob.Status)
	}

	// Build tables list from stream
	tables := []string{stream.SourceTable}
	tablesJSON, _ := json.Marshal(tables)
	tablesStr := string(tablesJSON)
	snapshotMode := "initial"

	job := &models.CDCJob{
		ID:                 uuid.New(),
		Name:               fmt.Sprintf("CDC-%s", uuid.New().String()[:8]),
		Status:             "stopped",
		StreamID:           &streamID,
		SourceConnectionID: &stream.SourceConnectionID,
		Tables:             &tablesStr,
		SnapshotMode:       &snapshotMode,
		JournalName:        journalName,
		JournalLibrary:     journalLibrary,
		CreatedBy:          createdBy,
	}

	if err := s.cdcRepo.Create(job); err != nil {
		return nil, fmt.Errorf("failed to create CDC job: %w", err)
	}

	s.logger.Info().
		Str("id", job.ID.String()).
		Str("stream_id", streamID.String()).
		Str("source_id", stream.SourceConnectionID.String()).
		Msg("CDC job created")

	return job, nil
}

// CreateJobAdvanced creates a new CDC job with full configuration.
func (s *CDCService) CreateJobAdvanced(input CreateJobInput) (*models.CDCJob, error) {
	// Stream is required
	if input.StreamID == uuid.Nil {
		return nil, errors.New("stream_id is required")
	}

	// Validate stream exists
	stream, err := s.streamRepo.GetByID(input.StreamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get stream: %w", err)
	}
	if stream == nil {
		return nil, errors.New("stream not found - please refresh the page and try again")
	}

	// Validate source connection
	source, err := s.sourceRepo.GetByID(input.SourceConnectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get source connection: %w", err)
	}
	if source == nil {
		return nil, errors.New("source connection not found")
	}

	// Check for existing active CDC job on this stream
	existingJob, err := s.cdcRepo.GetActiveJobByStreamID(input.StreamID)
	if err != nil {
		return nil, fmt.Errorf("failed to check for existing CDC jobs: %w", err)
	}
	if existingJob != nil {
		return nil, fmt.Errorf("stream is already in use by CDC job \"%s\" (status: %s)", existingJob.Name, existingJob.Status)
	}

	// Build tables JSON
	var tablesStr *string
	if len(input.Tables) > 0 {
		tablesJSON, _ := json.Marshal(input.Tables)
		s := string(tablesJSON)
		tablesStr = &s
	}

	snapshotMode := input.SnapshotMode
	if snapshotMode == "" {
		snapshotMode = "initial"
	}

	name := input.Name
	if name == "" {
		name = fmt.Sprintf("CDC-%s", uuid.New().String()[:8])
	}

	job := &models.CDCJob{
		ID:                 uuid.New(),
		Name:               name,
		Status:             "stopped",
		StreamID:           &input.StreamID,
		SourceConnectionID: &input.SourceConnectionID,
		Tables:             tablesStr,
		SnapshotMode:       &snapshotMode,
		JournalName:        input.JournalName,
		JournalLibrary:     input.JournalLibrary,
		CreatedBy:          input.CreatedBy,
	}

	if err := s.cdcRepo.Create(job); err != nil {
		return nil, fmt.Errorf("failed to create CDC job: %w", err)
	}

	s.logger.Info().
		Str("id", job.ID.String()).
		Str("name", name).
		Int("tables", len(input.Tables)).
		Msg("CDC job created (advanced)")

	return job, nil
}

// StartJob starts a CDC job by creating/resuming Debezium source connector.
func (s *CDCService) StartJob(id uuid.UUID) error {
	job, err := s.cdcRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get CDC job: %w", err)
	}
	if job == nil {
		return errors.New("CDC job not found")
	}

	if job.Status == "running" {
		return errors.New("CDC job is already running")
	}

	// Get source connection for Debezium configuration
	var sourceConnID uuid.UUID
	if job.SourceConnectionID != nil {
		sourceConnID = *job.SourceConnectionID
	} else if job.StreamID != nil {
		// Get from stream
		stream, err := s.streamRepo.GetByID(*job.StreamID)
		if err != nil {
			return fmt.Errorf("failed to get stream: %w", err)
		}
		if stream == nil {
			return errors.New("stream not found")
		}
		sourceConnID = stream.SourceConnectionID
	} else {
		return errors.New("no source connection associated with job")
	}

	source, err := s.sourceRepo.GetByID(sourceConnID)
	if err != nil {
		return fmt.Errorf("failed to get source connection: %w", err)
	}
	if source == nil {
		return errors.New("source connection not found")
	}

	// Check if connector already exists, if so resume it
	if job.ConnectorName != nil && *job.ConnectorName != "" {
		ctx := context.Background()
		status, err := s.debeziumClient.GetConnectorStatus(ctx, *job.ConnectorName)
		if err == nil && status != nil {
			// Connector exists, resume it
			if err := s.debeziumClient.ResumeConnector(ctx, *job.ConnectorName); err != nil {
				s.logger.Warn().Err(err).Str("connector", *job.ConnectorName).Msg("Failed to resume connector, will recreate")
			} else {
				if err := s.cdcRepo.UpdateStatus(id, "running"); err != nil {
					return fmt.Errorf("failed to update job status: %w", err)
				}
				s.logger.Info().Str("id", id.String()).Str("connector", *job.ConnectorName).Msg("CDC job resumed")
				return nil
			}
		}
	}

	// Create new Debezium source connector
	connectorName := fmt.Sprintf("400stream-%s", job.ID.String()[:8])

	// Decrypt source password
	password, err := utils.Decrypt(source.PasswordEncrypt, s.config.Encryption.Key)
	if err != nil {
		_ = s.cdcRepo.UpdateStatusWithError(id, "error", fmt.Sprintf("Failed to decrypt source password: %s", err.Error()))
		return fmt.Errorf("failed to decrypt source password: %w", err)
	}

	// Build connector configuration
	connectorCfg := debezium.NewAS400ConnectorConfig(connectorName).
		WithConnection(source.Host, source.Port, source.Username, password).
		WithLibrary(source.Library).
		WithTopicPrefix(s.config.Debezium.TopicPrefix).
		WithPollInterval(s.config.Debezium.PollIntervalMs)

	// Set snapshot mode
	if job.SnapshotMode != nil && *job.SnapshotMode != "" {
		connectorCfg.WithSnapshotMode(*job.SnapshotMode)
	} else {
		connectorCfg.WithSnapshotMode(s.config.Debezium.SnapshotMode)
	}

	// Set journal configuration
	if job.JournalName != "" {
		connectorCfg.WithJournal(job.JournalName, job.JournalLibrary)
	}

	// Parse and set tables
	if job.Tables != nil && *job.Tables != "" {
		tables := parseTables(*job.Tables)
		if len(tables) > 0 {
			// Qualify table names with library
			qualifiedTables := make([]string, len(tables))
			for i, t := range tables {
				if !strings.Contains(t, ".") {
					qualifiedTables[i] = fmt.Sprintf("%s.%s", source.Library, t)
				} else {
					qualifiedTables[i] = t
				}
			}
			connectorCfg.WithTables(qualifiedTables)
		}
	}

	// Create the source connector in Kafka Connect
	ctx := context.Background()
	_, err = s.debeziumClient.CreateConnector(ctx, connectorCfg.ToConnectorConfig())
	if err != nil {
		_ = s.cdcRepo.UpdateStatusWithError(id, "error", fmt.Sprintf("Failed to create Debezium source connector: %s", err.Error()))
		return fmt.Errorf("failed to create Debezium source connector: %w", err)
	}

	// Update job with connector name
	if err := s.cdcRepo.UpdateConnectorName(id, connectorName); err != nil {
		s.logger.Warn().Err(err).Msg("Failed to save connector name")
	}

	if err := s.cdcRepo.UpdateStatus(id, "running"); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	// Start health monitoring for the job (source connector only)
	s.healthMonitor.StartMonitoring(id, connectorName)

	s.logger.Info().
		Str("id", id.String()).
		Str("connector", connectorName).
		Msg("CDC job started - streaming to Kafka")

	return nil
}

// StopJob stops a CDC job by pausing/deleting Debezium connector.
func (s *CDCService) StopJob(id uuid.UUID) error {
	job, err := s.cdcRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get CDC job: %w", err)
	}
	if job == nil {
		return errors.New("CDC job not found")
	}

	ctx := context.Background()

	// Pause or delete source connector if it exists
	if job.ConnectorName != nil && *job.ConnectorName != "" {
		if err := s.debeziumClient.PauseConnector(ctx, *job.ConnectorName); err != nil {
			s.logger.Warn().Err(err).Str("connector", *job.ConnectorName).Msg("Failed to pause connector")
			if err := s.debeziumClient.DeleteConnector(ctx, *job.ConnectorName); err != nil {
				s.logger.Warn().Err(err).Str("connector", *job.ConnectorName).Msg("Failed to delete connector")
			}
		}
	}

	if err := s.cdcRepo.UpdateStatus(id, "stopped"); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	// Stop health monitoring for the job
	s.healthMonitor.StopMonitoring(id)

	s.logger.Info().Str("id", id.String()).Msg("CDC job stopped")

	return nil
}

// PauseJob pauses a CDC job.
func (s *CDCService) PauseJob(id uuid.UUID) error {
	job, err := s.cdcRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get CDC job: %w", err)
	}
	if job == nil {
		return errors.New("CDC job not found")
	}

	ctx := context.Background()

	// Pause source connector
	if job.ConnectorName != nil && *job.ConnectorName != "" {
		if err := s.debeziumClient.PauseConnector(ctx, *job.ConnectorName); err != nil {
			return fmt.Errorf("failed to pause connector: %w", err)
		}
	}

	if err := s.cdcRepo.UpdateStatus(id, "paused"); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	s.logger.Info().Str("id", id.String()).Msg("CDC job paused")
	return nil
}

// ResumeJob resumes a paused CDC job.
func (s *CDCService) ResumeJob(id uuid.UUID) error {
	job, err := s.cdcRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get CDC job: %w", err)
	}
	if job == nil {
		return errors.New("CDC job not found")
	}

	ctx := context.Background()

	// Resume source connector
	if job.ConnectorName != nil && *job.ConnectorName != "" {
		if err := s.debeziumClient.ResumeConnector(ctx, *job.ConnectorName); err != nil {
			return fmt.Errorf("failed to resume connector: %w", err)
		}
	}

	if err := s.cdcRepo.UpdateStatus(id, "running"); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	s.logger.Info().Str("id", id.String()).Msg("CDC job resumed")
	return nil
}

// DeleteJob deletes a CDC job and its Debezium connector.
func (s *CDCService) DeleteJob(id uuid.UUID) error {
	job, err := s.cdcRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get CDC job: %w", err)
	}
	if job == nil {
		return errors.New("CDC job not found")
	}

	ctx := context.Background()

	// Delete connector if it exists
	if job.ConnectorName != nil && *job.ConnectorName != "" {
		if err := s.debeziumClient.DeleteConnector(ctx, *job.ConnectorName); err != nil {
			s.logger.Warn().Err(err).Str("connector", *job.ConnectorName).Msg("Failed to delete connector")
		}
	}

	if err := s.cdcRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete CDC job: %w", err)
	}

	s.logger.Info().Str("id", id.String()).Msg("CDC job deleted")
	return nil
}

// ResyncJob stops an existing CDC job and restarts with snapshot mode "initial".
func (s *CDCService) ResyncJob(id uuid.UUID) error {
	job, err := s.cdcRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get CDC job: %w", err)
	}
	if job == nil {
		return errors.New("CDC job not found")
	}

	ctx := context.Background()

	// Delete existing connector
	if job.ConnectorName != nil && *job.ConnectorName != "" {
		if err := s.debeziumClient.DeleteConnector(ctx, *job.ConnectorName); err != nil {
			s.logger.Warn().Err(err).Str("connector", *job.ConnectorName).Msg("Failed to delete connector during resync")
		}
	}

	// Stop health monitoring
	s.healthMonitor.StopMonitoring(id)

	// Clear connector name
	if err := s.cdcRepo.UpdateConnectorName(id, ""); err != nil {
		s.logger.Warn().Err(err).Msg("Failed to clear connector name")
	}

	// Reset snapshot mode to initial
	snapshotMode := "initial"
	job.SnapshotMode = &snapshotMode

	// Update job status to stopped before restart
	if err := s.cdcRepo.UpdateStatus(id, "stopped"); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	s.logger.Info().Str("id", id.String()).Msg("CDC job reset for resync, starting with fresh snapshot")

	// Start the job (this will create new connector with initial snapshot)
	return s.StartJob(id)
}

// List retrieves all CDC jobs.
func (s *CDCService) List(limit, offset int) ([]*models.CDCJob, int, error) {
	jobs, err := s.cdcRepo.List(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.cdcRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	return jobs, total, nil
}

// Get retrieves a CDC job by ID.
func (s *CDCService) Get(id uuid.UUID) (*models.CDCJob, error) {
	return s.cdcRepo.GetByID(id)
}

// GetConnectorStatus returns the Debezium connector status for a job.
func (s *CDCService) GetConnectorStatus(id uuid.UUID) (*debezium.ConnectorStatus, error) {
	job, err := s.cdcRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, errors.New("CDC job not found")
	}

	if job.ConnectorName == nil || *job.ConnectorName == "" {
		return nil, errors.New("no connector associated with this job")
	}

	ctx := context.Background()
	return s.debeziumClient.GetConnectorStatus(ctx, *job.ConnectorName)
}

// GetJobHealth returns the health status for a CDC job.
func (s *CDCService) GetJobHealth(id uuid.UUID) (*HealthStatus, error) {
	return s.healthMonitor.GetHealthStatus(id)
}

// GetAllJobsHealth returns health status for all monitored CDC jobs.
func (s *CDCService) GetAllJobsHealth() ([]*HealthStatus, error) {
	return s.healthMonitor.GetAllHealthStatuses()
}

// RestoreMonitoring restores health monitoring for all running CDC jobs.
// This should be called on service startup.
func (s *CDCService) RestoreMonitoring() error {
	return s.healthMonitor.RestoreMonitoring()
}

// Shutdown gracefully shuts down the CDC service and health monitor.
func (s *CDCService) Shutdown() {
	s.logger.Info().Msg("Shutting down CDC service")
	s.healthMonitor.Shutdown()
}

// SetAlertService sets the alert service for the health monitor.
func (s *CDCService) SetAlertService(alertService *AlertService) {
	s.healthMonitor.SetAlertService(alertService)
}

// parseTables parses a JSON array of table names.
func parseTables(tables string) []string {
	tables = strings.TrimSpace(tables)
	if tables == "" {
		return nil
	}

	// Try JSON parsing first
	var result []string
	if err := json.Unmarshal([]byte(tables), &result); err == nil {
		return result
	}

	// Fallback: simple parsing
	tables = strings.TrimPrefix(tables, "[")
	tables = strings.TrimSuffix(tables, "]")
	tables = strings.ReplaceAll(tables, "\"", "")

	if tables == "" {
		return nil
	}

	parts := strings.Split(tables, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
