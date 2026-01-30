package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
)

// DLQService handles Dead Letter Queue operations.
type DLQService struct {
	config    *config.Config
	dlqRepo   *repository.DLQRepository
	cdcRepo   *repository.CDCJobRepository
	logger    zerolog.Logger
}

// NewDLQService creates a new DLQ service.
func NewDLQService(cfg *config.Config, db *repository.DB, logger zerolog.Logger) *DLQService {
	return &DLQService{
		config:  cfg,
		dlqRepo: repository.NewDLQRepository(db, logger),
		cdcRepo: repository.NewCDCJobRepository(db, logger),
		logger:  logger.With().Str("component", "dlq_service").Logger(),
	}
}

// CreateDLQMessage creates a new DLQ message for a failed record.
func (s *DLQService) CreateDLQMessage(msg *models.CDCDLQMessage) error {
	// Set defaults
	if msg.MaxRetries == 0 {
		msg.MaxRetries = s.config.CDC.MaxRetries
	}
	if msg.Status == "" {
		msg.Status = models.DLQStatusPending
	}

	// Calculate next retry time based on retry count and exponential backoff
	if models.IsRetryableError(msg.ErrorType) && msg.RetryCount < msg.MaxRetries {
		msg.NextRetryAt = s.calculateNextRetryTime(msg.RetryCount)
	}

	// Create the DLQ message
	if err := s.dlqRepo.Create(msg); err != nil {
		return fmt.Errorf("failed to create DLQ message: %w", err)
	}

	s.logger.Warn().
		Str("job_id", msg.CDCJobID.String()).
		Str("topic", msg.KafkaTopic).
		Int64("offset", msg.KafkaOffset).
		Str("error_type", msg.ErrorType).
		Msg("Message sent to DLQ")

	// Check if DLQ threshold exceeded and alert
	go s.checkDLQThreshold(msg.CDCJobID)

	return nil
}

// GetDLQMessage retrieves a DLQ message by ID.
func (s *DLQService) GetDLQMessage(id int64) (*models.CDCDLQMessage, error) {
	return s.dlqRepo.GetByID(id)
}

// ListDLQMessages retrieves DLQ messages for a CDC job with pagination.
func (s *DLQService) ListDLQMessages(jobID uuid.UUID, limit, offset int) ([]*models.CDCDLQMessage, int, error) {
	messages, err := s.dlqRepo.ListByJobID(jobID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.dlqRepo.CountByJobID(jobID)
	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

// ListDLQMessagesByStatus retrieves DLQ messages by status.
func (s *DLQService) ListDLQMessagesByStatus(status string, limit, offset int) ([]*models.CDCDLQMessage, error) {
	return s.dlqRepo.ListByStatus(status, limit, offset)
}

// RetryDLQMessage attempts to retry a specific DLQ message.
func (s *DLQService) RetryDLQMessage(id int64) error {
	msg, err := s.dlqRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get DLQ message: %w", err)
	}
	if msg == nil {
		return fmt.Errorf("DLQ message not found")
	}

	// Check if message is retryable
	if !models.IsRetryableError(msg.ErrorType) {
		return fmt.Errorf("error type %s is not retryable", msg.ErrorType)
	}

	if msg.RetryCount >= msg.MaxRetries {
		return fmt.Errorf("max retries (%d) exceeded", msg.MaxRetries)
	}

	// Update retry status
	if err := s.dlqRepo.UpdateStatus(id, models.DLQStatusRetrying); err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	// TODO: Implement actual retry logic by republishing to Kafka topic
	// For now, we'll schedule it for next retry
	nextRetryAt := s.calculateNextRetryTime(msg.RetryCount)
	if err := s.dlqRepo.IncrementRetry(id, *nextRetryAt); err != nil {
		return fmt.Errorf("failed to increment retry: %w", err)
	}

	s.logger.Info().
		Int64("dlq_id", id).
		Str("job_id", msg.CDCJobID.String()).
		Int("retry_count", msg.RetryCount+1).
		Time("next_retry", *nextRetryAt).
		Msg("DLQ message scheduled for retry")

	return nil
}

// ResolveDLQMessage marks a DLQ message as resolved.
func (s *DLQService) ResolveDLQMessage(id int64, resolvedBy uuid.UUID) error {
	if err := s.dlqRepo.MarkResolved(id, resolvedBy); err != nil {
		return fmt.Errorf("failed to mark as resolved: %w", err)
	}

	s.logger.Info().
		Int64("dlq_id", id).
		Str("resolved_by", resolvedBy.String()).
		Msg("DLQ message resolved")

	return nil
}

// DeleteDLQMessage deletes a DLQ message.
func (s *DLQService) DeleteDLQMessage(id int64) error {
	return s.dlqRepo.Delete(id)
}

// ProcessPendingRetries processes DLQ messages that are ready for retry.
func (s *DLQService) ProcessPendingRetries(ctx context.Context, batchSize int) error {
	messages, err := s.dlqRepo.GetPendingRetries(batchSize)
	if err != nil {
		return fmt.Errorf("failed to get pending retries: %w", err)
	}

	if len(messages) == 0 {
		return nil
	}

	s.logger.Info().Int("count", len(messages)).Msg("Processing pending DLQ retries")

	for _, msg := range messages {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := s.RetryDLQMessage(msg.ID); err != nil {
			s.logger.Error().
				Err(err).
				Int64("dlq_id", msg.ID).
				Msg("Failed to retry DLQ message")

			// Mark as failed if max retries exceeded
			if msg.RetryCount >= msg.MaxRetries {
				if err := s.dlqRepo.MarkFailed(msg.ID); err != nil {
					s.logger.Error().Err(err).Int64("dlq_id", msg.ID).Msg("Failed to mark as failed")
				}
			}
		}
	}

	return nil
}

// GetDLQMetrics returns DLQ metrics for a CDC job.
func (s *DLQService) GetDLQMetrics(jobID uuid.UUID) (*models.CDCDLQMetrics, error) {
	return s.dlqRepo.GetLatestMetrics(jobID)
}

// CollectDLQMetrics collects and stores DLQ metrics for a CDC job.
func (s *DLQService) CollectDLQMetrics(jobID uuid.UUID) error {
	totalCount, err := s.dlqRepo.CountByJobID(jobID)
	if err != nil {
		return fmt.Errorf("failed to count total messages: %w", err)
	}

	pendingCount, err := s.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusPending)
	if err != nil {
		return fmt.Errorf("failed to count pending messages: %w", err)
	}

	failedCount, err := s.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusFailed)
	if err != nil {
		return fmt.Errorf("failed to count failed messages: %w", err)
	}

	resolvedCount, err := s.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusResolved)
	if err != nil {
		return fmt.Errorf("failed to count resolved messages: %w", err)
	}

	metrics := &models.CDCDLQMetrics{
		CDCJobID:         jobID,
		Timestamp:        time.Now(),
		TotalMessages:    totalCount,
		PendingMessages:  pendingCount,
		FailedMessages:   failedCount,
		ResolvedMessages: resolvedCount,
	}

	if err := s.dlqRepo.CreateMetrics(metrics); err != nil {
		return fmt.Errorf("failed to store DLQ metrics: %w", err)
	}

	return nil
}

// calculateNextRetryTime calculates the next retry time using exponential backoff.
func (s *DLQService) calculateNextRetryTime(retryCount int) *time.Time {
	// Calculate delay: base_delay * (multiplier ^ retry_count)
	baseDelay := s.config.CDC.RetryDelay
	multiplier := s.config.CDC.RetryBackoffMultiplier

	var delay time.Duration
	if retryCount == 0 {
		delay = baseDelay
	} else {
		// Exponential backoff: delay = baseDelay * multiplier^retryCount
		factor := 1.0
		for i := 0; i < retryCount; i++ {
			factor *= multiplier
		}
		delay = time.Duration(float64(baseDelay) * factor)
	}

	// Cap the maximum delay at 1 hour
	maxDelay := 1 * time.Hour
	if delay > maxDelay {
		delay = maxDelay
	}

	nextRetry := time.Now().Add(delay)
	return &nextRetry
}

// checkDLQThreshold checks if DLQ message count exceeds threshold and alerts.
func (s *DLQService) checkDLQThreshold(jobID uuid.UUID) {
	threshold := s.config.CDC.DLQAlertThreshold
	if threshold <= 0 {
		return // Threshold checking disabled
	}

	count, err := s.dlqRepo.CountByJobID(jobID)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to check DLQ threshold")
		return
	}

	if count >= threshold {
		s.logger.Warn().
			Str("job_id", jobID.String()).
			Int("count", count).
			Int("threshold", threshold).
			Msg("DLQ threshold exceeded - alerting required")

		// TODO: Trigger alert via alert service (email, Slack, etc.)
		// This would integrate with the existing AlertRule system
	}
}

// GetDLQSummary returns a summary of DLQ status for a CDC job.
func (s *DLQService) GetDLQSummary(jobID uuid.UUID) (map[string]interface{}, error) {
	totalCount, err := s.dlqRepo.CountByJobID(jobID)
	if err != nil {
		return nil, err
	}

	pendingCount, _ := s.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusPending)
	retryingCount, _ := s.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusRetrying)
	failedCount, _ := s.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusFailed)
	resolvedCount, _ := s.dlqRepo.CountByJobIDAndStatus(jobID, models.DLQStatusResolved)

	summary := map[string]interface{}{
		"total":    totalCount,
		"pending":  pendingCount,
		"retrying": retryingCount,
		"failed":   failedCount,
		"resolved": resolvedCount,
		"alert_threshold": s.config.CDC.DLQAlertThreshold,
		"threshold_exceeded": totalCount >= s.config.CDC.DLQAlertThreshold,
	}

	return summary, nil
}
