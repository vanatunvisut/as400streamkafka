// Package services provides business logic services.
package services

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
)

// StreamService handles stream business logic.
type StreamService struct {
	config       *config.Config
	streamRepo   *repository.StreamRepository
	sourceRepo   *repository.SourceRepository
	auditService *AuditService
	logger       zerolog.Logger
}

// NewStreamService creates a new stream service.
func NewStreamService(cfg *config.Config, db *repository.DB, logger zerolog.Logger) *StreamService {
	return &StreamService{
		config:       cfg,
		streamRepo:   repository.NewStreamRepository(db, logger),
		sourceRepo:   repository.NewSourceRepository(db, logger),
		auditService: NewAuditService(db, logger),
		logger:       logger.With().Str("component", "stream_service").Logger(),
	}
}

// StreamFilter defines filter options for listing streams.
type StreamFilter struct {
	Name               *string
	SourceConnectionID *uuid.UUID
	IsActive           *bool
	Limit              int
	Offset             int
}

// List retrieves streams with filtering and pagination.
func (s *StreamService) List(filter StreamFilter) ([]*models.Stream, int, error) {
	streams, err := s.streamRepo.List(repository.StreamFilter{
		Name:               filter.Name,
		SourceConnectionID: filter.SourceConnectionID,
		IsActive:           filter.IsActive,
		Limit:              filter.Limit,
		Offset:             filter.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	total, err := s.streamRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	return streams, total, nil
}

// Get retrieves a stream by ID.
func (s *StreamService) Get(id uuid.UUID) (*models.Stream, error) {
	return s.streamRepo.GetByID(id)
}

// GetBySourceTable retrieves a stream by source connection and table.
func (s *StreamService) GetBySourceTable(sourceConnectionID uuid.UUID, sourceTable string) (*models.Stream, error) {
	return s.streamRepo.GetBySourceTable(sourceConnectionID, sourceTable)
}

// GetByKafkaTopic retrieves a stream by its Kafka topic.
func (s *StreamService) GetByKafkaTopic(kafkaTopic string) (*models.Stream, error) {
	return s.streamRepo.GetByKafkaTopic(kafkaTopic)
}

// kafkaTopicRegex validates Kafka topic names
var kafkaTopicRegex = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

// GenerateKafkaTopic generates a Kafka topic name from source table.
// Format: 400stream.<library>.<table>
func (s *StreamService) GenerateKafkaTopic(sourceTable string) string {
	// Replace dots with underscores and sanitize
	topic := strings.ReplaceAll(sourceTable, ".", "_")
	topic = strings.ToLower(topic)
	return fmt.Sprintf("400stream.%s", topic)
}

// validateKafkaTopic validates a Kafka topic name.
func validateKafkaTopic(topic string) error {
	if topic == "" {
		return errors.New("kafka topic is required")
	}
	if len(topic) > 255 {
		return errors.New("kafka topic must be 255 characters or less")
	}
	if !kafkaTopicRegex.MatchString(topic) {
		return errors.New("kafka topic must contain only alphanumeric characters, dots, underscores, or hyphens")
	}
	return nil
}

// Create creates a new stream.
func (s *StreamService) Create(name, sourceTable, kafkaTopic string, sourceConnectionID uuid.UUID, createdBy uuid.UUID) (*models.Stream, error) {
	// Validate source connection exists
	sourceConn, err := s.sourceRepo.GetByID(sourceConnectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get source connection: %w", err)
	}
	if sourceConn == nil {
		return nil, errors.New("source connection not found")
	}

	// Check if stream already exists for this source table
	exists, err := s.streamRepo.ExistsBySourceTable(sourceConnectionID, sourceTable)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing stream: %w", err)
	}
	if exists {
		return nil, errors.New("a stream for this source table already exists")
	}

	// Generate Kafka topic if not provided
	if kafkaTopic == "" {
		kafkaTopic = s.GenerateKafkaTopic(sourceTable)
	}

	// Validate Kafka topic
	if err := validateKafkaTopic(kafkaTopic); err != nil {
		return nil, err
	}

	// Check if Kafka topic is already in use
	existingStream, err := s.streamRepo.GetByKafkaTopic(kafkaTopic)
	if err != nil {
		return nil, fmt.Errorf("failed to check kafka topic: %w", err)
	}
	if existingStream != nil {
		return nil, errors.New("kafka topic is already in use by another stream")
	}

	stream := &models.Stream{
		ID:                 uuid.New(),
		Name:               name,
		SourceConnectionID: sourceConnectionID,
		SourceTable:        sourceTable,
		KafkaTopic:         kafkaTopic,
		IsActive:           true,
		CreatedBy:          createdBy,
	}

	if err := s.streamRepo.Create(stream); err != nil {
		return nil, fmt.Errorf("failed to create stream: %w", err)
	}

	s.logger.Info().
		Str("id", stream.ID.String()).
		Str("name", name).
		Str("source_table", sourceTable).
		Str("kafka_topic", kafkaTopic).
		Msg("Stream created")

	// Audit log
	_ = s.auditService.LogCreate(&createdBy, EntityStream, stream.ID, map[string]interface{}{
		"name":                 name,
		"source_connection_id": sourceConnectionID,
		"source_table":         sourceTable,
		"kafka_topic":          kafkaTopic,
	}, "")

	return stream, nil
}

// Update updates an existing stream.
func (s *StreamService) Update(id uuid.UUID, name, sourceTable, kafkaTopic string, isActive bool, userID *uuid.UUID) (*models.Stream, error) {
	stream, err := s.streamRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get stream: %w", err)
	}
	if stream == nil {
		return nil, errors.New("stream not found")
	}

	// Capture before state for audit
	before := map[string]interface{}{
		"name":         stream.Name,
		"source_table": stream.SourceTable,
		"kafka_topic":  stream.KafkaTopic,
		"is_active":    stream.IsActive,
	}

	// Check if source table changed and new one is already in use
	if sourceTable != stream.SourceTable {
		exists, err := s.streamRepo.ExistsBySourceTable(stream.SourceConnectionID, sourceTable)
		if err != nil {
			return nil, fmt.Errorf("failed to check existing stream: %w", err)
		}
		if exists {
			return nil, errors.New("a stream for this source table already exists")
		}
	}

	// Check if Kafka topic changed and new one is already in use
	if kafkaTopic != stream.KafkaTopic {
		if err := validateKafkaTopic(kafkaTopic); err != nil {
			return nil, err
		}
		existingStream, err := s.streamRepo.GetByKafkaTopic(kafkaTopic)
		if err != nil {
			return nil, fmt.Errorf("failed to check kafka topic: %w", err)
		}
		if existingStream != nil && existingStream.ID != id {
			return nil, errors.New("kafka topic is already in use by another stream")
		}
	}

	// Update fields
	stream.Name = name
	stream.SourceTable = sourceTable
	stream.KafkaTopic = kafkaTopic
	stream.IsActive = isActive

	if err := s.streamRepo.Update(stream); err != nil {
		return nil, fmt.Errorf("failed to update stream: %w", err)
	}

	s.logger.Info().Str("id", id.String()).Msg("Stream updated")

	// Audit log
	after := map[string]interface{}{
		"name":         name,
		"source_table": sourceTable,
		"kafka_topic":  kafkaTopic,
		"is_active":    isActive,
	}
	_ = s.auditService.LogUpdate(userID, EntityStream, id, before, after, "")

	return stream, nil
}

// UpdateActive updates the active status of a stream.
func (s *StreamService) UpdateActive(id uuid.UUID, isActive bool, userID *uuid.UUID) error {
	stream, err := s.streamRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get stream: %w", err)
	}
	if stream == nil {
		return errors.New("stream not found")
	}

	if err := s.streamRepo.UpdateActive(id, isActive); err != nil {
		return fmt.Errorf("failed to update stream: %w", err)
	}

	s.logger.Info().
		Str("id", id.String()).
		Bool("is_active", isActive).
		Msg("Stream active status updated")

	// Audit log
	_ = s.auditService.LogUpdate(userID, EntityStream, id,
		map[string]interface{}{"is_active": !isActive},
		map[string]interface{}{"is_active": isActive}, "")

	return nil
}

// Delete deletes a stream.
func (s *StreamService) Delete(id uuid.UUID, userID *uuid.UUID) error {
	stream, err := s.streamRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get stream: %w", err)
	}
	if stream == nil {
		return errors.New("stream not found")
	}

	// TODO: Check if stream is being used by any active CDC or Initial Load jobs

	// Capture details before deletion for audit
	details := map[string]interface{}{
		"name":                 stream.Name,
		"source_connection_id": stream.SourceConnectionID,
		"source_table":         stream.SourceTable,
		"kafka_topic":          stream.KafkaTopic,
	}

	if err := s.streamRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete stream: %w", err)
	}

	s.logger.Info().Str("id", id.String()).Msg("Stream deleted")

	// Audit log
	_ = s.auditService.LogDelete(userID, EntityStream, id, details, "")

	return nil
}

// ListBySourceConnection retrieves all streams for a source connection.
func (s *StreamService) ListBySourceConnection(sourceConnectionID uuid.UUID) ([]*models.Stream, error) {
	return s.streamRepo.ListBySourceConnection(sourceConnectionID)
}

// ListActive retrieves all active streams.
func (s *StreamService) ListActive() ([]*models.Stream, error) {
	return s.streamRepo.ListActive()
}

// GetByIDs retrieves multiple streams by their IDs.
func (s *StreamService) GetByIDs(ids []uuid.UUID) ([]*models.Stream, error) {
	return s.streamRepo.GetByIDs(ids)
}

// CountActive returns the number of active streams.
func (s *StreamService) CountActive() (int, error) {
	return s.streamRepo.CountActive()
}

// EntityStream is the entity type for audit logging.
const EntityStream = "stream"
