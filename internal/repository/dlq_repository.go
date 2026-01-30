package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
)

// DLQRepository handles Dead Letter Queue data access.
type DLQRepository struct {
	db     *DB
	logger zerolog.Logger
}

// NewDLQRepository creates a new DLQ repository.
func NewDLQRepository(db *DB, logger zerolog.Logger) *DLQRepository {
	return &DLQRepository{
		db:     db,
		logger: logger.With().Str("component", "dlq_repository").Logger(),
	}
}

// Create creates a new DLQ message.
func (r *DLQRepository) Create(msg *models.CDCDLQMessage) error {
	query := `
		INSERT INTO cdc_dlq (
			cdc_job_id, connector_name,
			kafka_topic, kafka_partition, kafka_offset, kafka_key, kafka_value, kafka_headers,
			error_type, error_message, error_stacktrace,
			retry_count, max_retries, next_retry_at,
			status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRow(
		query,
		msg.CDCJobID,
		msg.ConnectorName,
		msg.KafkaTopic,
		msg.KafkaPartition,
		msg.KafkaOffset,
		msg.KafkaKey,
		msg.KafkaValue,
		msg.KafkaHeaders,
		msg.ErrorType,
		msg.ErrorMessage,
		msg.ErrorStacktrace,
		msg.RetryCount,
		msg.MaxRetries,
		msg.NextRetryAt,
		msg.Status,
	).Scan(&msg.ID, &msg.CreatedAt, &msg.UpdatedAt)
}

// GetByID retrieves a DLQ message by ID.
func (r *DLQRepository) GetByID(id int64) (*models.CDCDLQMessage, error) {
	query := `
		SELECT id, cdc_job_id, connector_name,
		       kafka_topic, kafka_partition, kafka_offset, kafka_key, kafka_value, kafka_headers,
		       error_type, error_message, error_stacktrace,
		       retry_count, max_retries, last_retry_at, next_retry_at,
		       status, resolved_at, resolved_by,
		       created_at, updated_at
		FROM cdc_dlq
		WHERE id = $1
	`

	var msg models.CDCDLQMessage
	var kafkaKey, kafkaHeaders, errorStacktrace sql.NullString
	var lastRetryAt, nextRetryAt, resolvedAt sql.NullTime
	var resolvedBy sql.NullString

	err := r.db.QueryRow(query, id).Scan(
		&msg.ID,
		&msg.CDCJobID,
		&msg.ConnectorName,
		&msg.KafkaTopic,
		&msg.KafkaPartition,
		&msg.KafkaOffset,
		&kafkaKey,
		&msg.KafkaValue,
		&kafkaHeaders,
		&msg.ErrorType,
		&msg.ErrorMessage,
		&errorStacktrace,
		&msg.RetryCount,
		&msg.MaxRetries,
		&lastRetryAt,
		&nextRetryAt,
		&msg.Status,
		&resolvedAt,
		&resolvedBy,
		&msg.CreatedAt,
		&msg.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if kafkaKey.Valid {
		msg.KafkaKey = &kafkaKey.String
	}
	if kafkaHeaders.Valid {
		msg.KafkaHeaders = &kafkaHeaders.String
	}
	if errorStacktrace.Valid {
		msg.ErrorStacktrace = &errorStacktrace.String
	}
	if lastRetryAt.Valid {
		msg.LastRetryAt = &lastRetryAt.Time
	}
	if nextRetryAt.Valid {
		msg.NextRetryAt = &nextRetryAt.Time
	}
	if resolvedAt.Valid {
		msg.ResolvedAt = &resolvedAt.Time
	}
	if resolvedBy.Valid {
		uid, _ := uuid.Parse(resolvedBy.String)
		msg.ResolvedBy = &uid
	}

	return &msg, nil
}

// ListByJobID retrieves DLQ messages for a CDC job with pagination.
func (r *DLQRepository) ListByJobID(jobID uuid.UUID, limit, offset int) ([]*models.CDCDLQMessage, error) {
	query := `
		SELECT id, cdc_job_id, connector_name,
		       kafka_topic, kafka_partition, kafka_offset, kafka_key, kafka_value, kafka_headers,
		       error_type, error_message, error_stacktrace,
		       retry_count, max_retries, last_retry_at, next_retry_at,
		       status, resolved_at, resolved_by,
		       created_at, updated_at
		FROM cdc_dlq
		WHERE cdc_job_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(query, jobID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanMessages(rows)
}

// ListByStatus retrieves DLQ messages with a specific status.
func (r *DLQRepository) ListByStatus(status string, limit, offset int) ([]*models.CDCDLQMessage, error) {
	query := `
		SELECT id, cdc_job_id, connector_name,
		       kafka_topic, kafka_partition, kafka_offset, kafka_key, kafka_value, kafka_headers,
		       error_type, error_message, error_stacktrace,
		       retry_count, max_retries, last_retry_at, next_retry_at,
		       status, resolved_at, resolved_by,
		       created_at, updated_at
		FROM cdc_dlq
		WHERE status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(query, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanMessages(rows)
}

// GetPendingRetries retrieves DLQ messages ready for retry.
func (r *DLQRepository) GetPendingRetries(limit int) ([]*models.CDCDLQMessage, error) {
	query := `
		SELECT id, cdc_job_id, connector_name,
		       kafka_topic, kafka_partition, kafka_offset, kafka_key, kafka_value, kafka_headers,
		       error_type, error_message, error_stacktrace,
		       retry_count, max_retries, last_retry_at, next_retry_at,
		       status, resolved_at, resolved_by,
		       created_at, updated_at
		FROM cdc_dlq
		WHERE status = 'pending'
		  AND next_retry_at IS NOT NULL
		  AND next_retry_at <= CURRENT_TIMESTAMP
		  AND retry_count < max_retries
		ORDER BY next_retry_at ASC
		LIMIT $1
	`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanMessages(rows)
}

// UpdateStatus updates the status of a DLQ message.
func (r *DLQRepository) UpdateStatus(id int64, status string) error {
	query := `
		UPDATE cdc_dlq
		SET status = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, status)
	return err
}

// IncrementRetry increments retry count and updates next retry time.
func (r *DLQRepository) IncrementRetry(id int64, nextRetryAt time.Time) error {
	query := `
		UPDATE cdc_dlq
		SET retry_count = retry_count + 1,
		    last_retry_at = CURRENT_TIMESTAMP,
		    next_retry_at = $2,
		    status = 'pending',
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, nextRetryAt)
	return err
}

// MarkResolved marks a DLQ message as resolved.
func (r *DLQRepository) MarkResolved(id int64, resolvedBy uuid.UUID) error {
	query := `
		UPDATE cdc_dlq
		SET status = 'resolved',
		    resolved_at = CURRENT_TIMESTAMP,
		    resolved_by = $2,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, resolvedBy)
	return err
}

// MarkFailed marks a DLQ message as permanently failed.
func (r *DLQRepository) MarkFailed(id int64) error {
	query := `
		UPDATE cdc_dlq
		SET status = 'failed',
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id)
	return err
}

// CountByJobID returns the count of DLQ messages for a CDC job.
func (r *DLQRepository) CountByJobID(jobID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM cdc_dlq WHERE cdc_job_id = $1`
	var count int
	err := r.db.QueryRow(query, jobID).Scan(&count)
	return count, err
}

// CountByJobIDAndStatus returns the count of DLQ messages by status.
func (r *DLQRepository) CountByJobIDAndStatus(jobID uuid.UUID, status string) (int, error) {
	query := `SELECT COUNT(*) FROM cdc_dlq WHERE cdc_job_id = $1 AND status = $2`
	var count int
	err := r.db.QueryRow(query, jobID, status).Scan(&count)
	return count, err
}

// Delete deletes a DLQ message.
func (r *DLQRepository) Delete(id int64) error {
	query := `DELETE FROM cdc_dlq WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// DeleteByJobID deletes all DLQ messages for a CDC job.
func (r *DLQRepository) DeleteByJobID(jobID uuid.UUID) error {
	query := `DELETE FROM cdc_dlq WHERE cdc_job_id = $1`
	_, err := r.db.Exec(query, jobID)
	return err
}

// CreateMetrics stores DLQ metrics snapshot.
func (r *DLQRepository) CreateMetrics(metrics *models.CDCDLQMetrics) error {
	query := `
		INSERT INTO cdc_dlq_metrics (cdc_job_id, timestamp, total_messages, pending_messages, failed_messages, resolved_messages)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (cdc_job_id, timestamp) DO UPDATE
		SET total_messages = EXCLUDED.total_messages,
		    pending_messages = EXCLUDED.pending_messages,
		    failed_messages = EXCLUDED.failed_messages,
		    resolved_messages = EXCLUDED.resolved_messages
		RETURNING id
	`
	return r.db.QueryRow(
		query,
		metrics.CDCJobID,
		metrics.Timestamp,
		metrics.TotalMessages,
		metrics.PendingMessages,
		metrics.FailedMessages,
		metrics.ResolvedMessages,
	).Scan(&metrics.ID)
}

// GetLatestMetrics returns the latest DLQ metrics for a job.
func (r *DLQRepository) GetLatestMetrics(jobID uuid.UUID) (*models.CDCDLQMetrics, error) {
	query := `
		SELECT id, cdc_job_id, timestamp, total_messages, pending_messages, failed_messages, resolved_messages
		FROM cdc_dlq_metrics
		WHERE cdc_job_id = $1
		ORDER BY timestamp DESC
		LIMIT 1
	`

	var metrics models.CDCDLQMetrics
	err := r.db.QueryRow(query, jobID).Scan(
		&metrics.ID,
		&metrics.CDCJobID,
		&metrics.Timestamp,
		&metrics.TotalMessages,
		&metrics.PendingMessages,
		&metrics.FailedMessages,
		&metrics.ResolvedMessages,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &metrics, nil
}

// scanMessages scans rows into DLQ messages.
func (r *DLQRepository) scanMessages(rows *sql.Rows) ([]*models.CDCDLQMessage, error) {
	var messages []*models.CDCDLQMessage

	for rows.Next() {
		var msg models.CDCDLQMessage
		var kafkaKey, kafkaHeaders, errorStacktrace sql.NullString
		var lastRetryAt, nextRetryAt, resolvedAt sql.NullTime
		var resolvedBy sql.NullString

		err := rows.Scan(
			&msg.ID,
			&msg.CDCJobID,
			&msg.ConnectorName,
			&msg.KafkaTopic,
			&msg.KafkaPartition,
			&msg.KafkaOffset,
			&kafkaKey,
			&msg.KafkaValue,
			&kafkaHeaders,
			&msg.ErrorType,
			&msg.ErrorMessage,
			&errorStacktrace,
			&msg.RetryCount,
			&msg.MaxRetries,
			&lastRetryAt,
			&nextRetryAt,
			&msg.Status,
			&resolvedAt,
			&resolvedBy,
			&msg.CreatedAt,
			&msg.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if kafkaKey.Valid {
			msg.KafkaKey = &kafkaKey.String
		}
		if kafkaHeaders.Valid {
			msg.KafkaHeaders = &kafkaHeaders.String
		}
		if errorStacktrace.Valid {
			msg.ErrorStacktrace = &errorStacktrace.String
		}
		if lastRetryAt.Valid {
			msg.LastRetryAt = &lastRetryAt.Time
		}
		if nextRetryAt.Valid {
			msg.NextRetryAt = &nextRetryAt.Time
		}
		if resolvedAt.Valid {
			msg.ResolvedAt = &resolvedAt.Time
		}
		if resolvedBy.Valid {
			uid, _ := uuid.Parse(resolvedBy.String)
			msg.ResolvedBy = &uid
		}

		messages = append(messages, &msg)
	}

	return messages, rows.Err()
}
