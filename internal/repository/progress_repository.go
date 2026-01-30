package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
)

// ProgressRepository handles job progress data access.
type ProgressRepository struct {
	db     *DB
	logger zerolog.Logger
}

// NewProgressRepository creates a new progress repository.
func NewProgressRepository(db *DB, logger zerolog.Logger) *ProgressRepository {
	return &ProgressRepository{
		db:     db,
		logger: logger.With().Str("component", "progress_repository").Logger(),
	}
}

// GetByID retrieves a job progress entry by ID.
func (r *ProgressRepository) GetByID(id uuid.UUID) (*models.JobProgress, error) {
	query := `
		SELECT id, job_id, job_type, table_name, source_row_count, processed_rows,
		       kafka_topic, kafka_partition, kafka_offset, started_at, completed_at,
		       last_updated_at, status, error_message
		FROM job_progress
		WHERE id = $1
	`

	var p models.JobProgress
	var sourceRowCount, processedRows sql.NullInt64
	var kafkaTopic sql.NullString
	var kafkaPartition sql.NullInt32
	var kafkaOffset sql.NullInt64
	var startedAt, completedAt sql.NullTime
	var errorMsg sql.NullString

	err := r.db.QueryRow(query, id).Scan(
		&p.ID,
		&p.JobID,
		&p.JobType,
		&p.TableName,
		&sourceRowCount,
		&processedRows,
		&kafkaTopic,
		&kafkaPartition,
		&kafkaOffset,
		&startedAt,
		&completedAt,
		&p.LastUpdatedAt,
		&p.Status,
		&errorMsg,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if sourceRowCount.Valid {
		p.SourceRowCount = &sourceRowCount.Int64
	}
	if processedRows.Valid {
		p.ProcessedRows = processedRows.Int64
	}
	if kafkaTopic.Valid {
		p.KafkaTopic = &kafkaTopic.String
	}
	if kafkaPartition.Valid {
		val := int(kafkaPartition.Int32)
		p.KafkaPartition = &val
	}
	if kafkaOffset.Valid {
		p.KafkaOffset = &kafkaOffset.Int64
	}
	if startedAt.Valid {
		p.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		p.CompletedAt = &completedAt.Time
	}
	if errorMsg.Valid {
		p.ErrorMessage = &errorMsg.String
	}

	return &p, nil
}

// GetByJobID retrieves all progress entries for a job.
func (r *ProgressRepository) GetByJobID(jobID uuid.UUID) ([]*models.JobProgress, error) {
	query := `
		SELECT id, job_id, job_type, table_name, source_row_count, processed_rows,
		       kafka_topic, kafka_partition, kafka_offset, started_at, completed_at,
		       last_updated_at, status, error_message
		FROM job_progress
		WHERE job_id = $1
		ORDER BY table_name
	`

	rows, err := r.db.Query(query, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProgressRows(rows)
}

// GetByJobIDAndTable retrieves a progress entry for a specific job and table.
func (r *ProgressRepository) GetByJobIDAndTable(jobID uuid.UUID, tableName string) (*models.JobProgress, error) {
	query := `
		SELECT id, job_id, job_type, table_name, source_row_count, processed_rows,
		       kafka_topic, kafka_partition, kafka_offset, started_at, completed_at,
		       last_updated_at, status, error_message
		FROM job_progress
		WHERE job_id = $1 AND table_name = $2
	`

	var p models.JobProgress
	var sourceRowCount, processedRows sql.NullInt64
	var kafkaTopic sql.NullString
	var kafkaPartition sql.NullInt32
	var kafkaOffset sql.NullInt64
	var startedAt, completedAt sql.NullTime
	var errorMsg sql.NullString

	err := r.db.QueryRow(query, jobID, tableName).Scan(
		&p.ID,
		&p.JobID,
		&p.JobType,
		&p.TableName,
		&sourceRowCount,
		&processedRows,
		&kafkaTopic,
		&kafkaPartition,
		&kafkaOffset,
		&startedAt,
		&completedAt,
		&p.LastUpdatedAt,
		&p.Status,
		&errorMsg,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if sourceRowCount.Valid {
		p.SourceRowCount = &sourceRowCount.Int64
	}
	if processedRows.Valid {
		p.ProcessedRows = processedRows.Int64
	}
	if kafkaTopic.Valid {
		p.KafkaTopic = &kafkaTopic.String
	}
	if kafkaPartition.Valid {
		val := int(kafkaPartition.Int32)
		p.KafkaPartition = &val
	}
	if kafkaOffset.Valid {
		p.KafkaOffset = &kafkaOffset.Int64
	}
	if startedAt.Valid {
		p.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		p.CompletedAt = &completedAt.Time
	}
	if errorMsg.Valid {
		p.ErrorMessage = &errorMsg.String
	}

	return &p, nil
}

// Create creates a new job progress entry.
func (r *ProgressRepository) Create(p *models.JobProgress) error {
	query := `
		INSERT INTO job_progress (id, job_id, job_type, table_name, source_row_count,
		                          kafka_topic, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING last_updated_at
	`

	return r.db.QueryRow(
		query,
		p.ID,
		p.JobID,
		p.JobType,
		p.TableName,
		p.SourceRowCount,
		p.KafkaTopic,
		p.Status,
	).Scan(&p.LastUpdatedAt)
}

// Upsert creates or updates a progress entry based on job_id and table_name.
func (r *ProgressRepository) Upsert(p *models.JobProgress) error {
	query := `
		INSERT INTO job_progress (id, job_id, job_type, table_name, processed_rows,
		                          kafka_topic, kafka_offset, status, last_updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (job_id, table_name) DO UPDATE SET
			processed_rows = EXCLUDED.processed_rows,
			kafka_offset = EXCLUDED.kafka_offset,
			last_updated_at = EXCLUDED.last_updated_at
	`

	_, err := r.db.Exec(
		query,
		p.ID,
		p.JobID,
		p.JobType,
		p.TableName,
		p.ProcessedRows,
		p.KafkaTopic,
		p.KafkaOffset,
		p.Status,
		p.LastUpdatedAt,
	)
	return err
}

// UpdateProcessedRows updates the processed row count and optionally the Kafka offset.
func (r *ProgressRepository) UpdateProcessedRows(id uuid.UUID, processedRows int64, kafkaPartition *int, kafkaOffset *int64) error {
	query := `
		UPDATE job_progress
		SET processed_rows = $2, kafka_partition = $3, kafka_offset = $4
		WHERE id = $1
	`

	_, err := r.db.Exec(query, id, processedRows, kafkaPartition, kafkaOffset)
	return err
}

// UpdateStatus updates the status of a progress entry.
func (r *ProgressRepository) UpdateStatus(id uuid.UUID, status string) error {
	var query string
	if status == "running" {
		query = `
			UPDATE job_progress
			SET status = $2, started_at = CURRENT_TIMESTAMP
			WHERE id = $1
		`
	} else if status == "completed" || status == "failed" || status == "cancelled" {
		query = `
			UPDATE job_progress
			SET status = $2, completed_at = CURRENT_TIMESTAMP
			WHERE id = $1
		`
	} else {
		query = `
			UPDATE job_progress
			SET status = $2
			WHERE id = $1
		`
	}

	_, err := r.db.Exec(query, id, status)
	return err
}

// SetError sets an error message on a progress entry.
func (r *ProgressRepository) SetError(id uuid.UUID, errorMsg string) error {
	query := `
		UPDATE job_progress
		SET status = 'failed', error_message = $2, completed_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, errorMsg)
	return err
}

// UpdateSourceRowCount updates the source row count for a progress entry.
func (r *ProgressRepository) UpdateSourceRowCount(id uuid.UUID, sourceRowCount int64) error {
	query := `
		UPDATE job_progress
		SET source_row_count = $2
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, sourceRowCount)
	return err
}

// Delete deletes a job progress entry.
func (r *ProgressRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM job_progress WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// DeleteByJobID deletes all progress entries for a job.
func (r *ProgressRepository) DeleteByJobID(jobID uuid.UUID) error {
	query := `DELETE FROM job_progress WHERE job_id = $1`
	_, err := r.db.Exec(query, jobID)
	return err
}

// GetSummaryByJobID returns aggregated progress for a job.
func (r *ProgressRepository) GetSummaryByJobID(jobID uuid.UUID) (*models.JobProgressSummary, error) {
	query := `
		SELECT
			COUNT(*) as total_tables,
			COUNT(CASE WHEN status = 'completed' THEN 1 END) as completed_tables,
			COUNT(CASE WHEN status = 'running' THEN 1 END) as running_tables,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed_tables,
			COALESCE(SUM(source_row_count), 0) as total_source_rows,
			COALESCE(SUM(processed_rows), 0) as total_processed_rows
		FROM job_progress
		WHERE job_id = $1
	`

	var summary models.JobProgressSummary
	err := r.db.QueryRow(query, jobID).Scan(
		&summary.TotalTables,
		&summary.CompletedTables,
		&summary.RunningTables,
		&summary.FailedTables,
		&summary.TotalSourceRows,
		&summary.TotalProcessedRows,
	)

	if err != nil {
		return nil, err
	}

	summary.JobID = jobID

	// Calculate progress percentage
	if summary.TotalSourceRows > 0 {
		summary.ProgressPercent = float64(summary.TotalProcessedRows) / float64(summary.TotalSourceRows) * 100
	}

	return &summary, nil
}

// ListByStatus retrieves progress entries by status.
func (r *ProgressRepository) ListByStatus(status string, limit, offset int) ([]*models.JobProgress, error) {
	query := `
		SELECT id, job_id, job_type, table_name, source_row_count, processed_rows,
		       kafka_topic, kafka_partition, kafka_offset, started_at, completed_at,
		       last_updated_at, status, error_message
		FROM job_progress
		WHERE status = $1
		ORDER BY last_updated_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(query, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProgressRows(rows)
}

// scanProgressRows scans multiple rows into JobProgress structs.
func (r *ProgressRepository) scanProgressRows(rows *sql.Rows) ([]*models.JobProgress, error) {
	var progress []*models.JobProgress

	for rows.Next() {
		var p models.JobProgress
		var sourceRowCount, processedRows sql.NullInt64
		var kafkaTopic sql.NullString
		var kafkaPartition sql.NullInt32
		var kafkaOffset sql.NullInt64
		var startedAt, completedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&p.ID,
			&p.JobID,
			&p.JobType,
			&p.TableName,
			&sourceRowCount,
			&processedRows,
			&kafkaTopic,
			&kafkaPartition,
			&kafkaOffset,
			&startedAt,
			&completedAt,
			&p.LastUpdatedAt,
			&p.Status,
			&errorMsg,
		)
		if err != nil {
			return nil, err
		}

		if sourceRowCount.Valid {
			p.SourceRowCount = &sourceRowCount.Int64
		}
		if processedRows.Valid {
			p.ProcessedRows = processedRows.Int64
		}
		if kafkaTopic.Valid {
			p.KafkaTopic = &kafkaTopic.String
		}
		if kafkaPartition.Valid {
			val := int(kafkaPartition.Int32)
			p.KafkaPartition = &val
		}
		if kafkaOffset.Valid {
			p.KafkaOffset = &kafkaOffset.Int64
		}
		if startedAt.Valid {
			p.StartedAt = &startedAt.Time
		}
		if completedAt.Valid {
			p.CompletedAt = &completedAt.Time
		}
		if errorMsg.Valid {
			p.ErrorMessage = &errorMsg.String
		}

		progress = append(progress, &p)
	}

	return progress, rows.Err()
}

// IncrementProcessedRows atomically increments the processed rows count.
func (r *ProgressRepository) IncrementProcessedRows(id uuid.UUID, increment int64) error {
	query := `
		UPDATE job_progress
		SET processed_rows = processed_rows + $2
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, increment)
	return err
}

// BatchUpdateProcessedRows updates processed rows for multiple entries in a transaction.
func (r *ProgressRepository) BatchUpdateProcessedRows(updates map[uuid.UUID]int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE job_progress
		SET processed_rows = $2
		WHERE id = $1
	`

	stmt, err := tx.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for id, processedRows := range updates {
		if _, err := stmt.Exec(id, processedRows); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetRunningProgressForJob returns all running progress entries for a job.
func (r *ProgressRepository) GetRunningProgressForJob(jobID uuid.UUID) ([]*models.JobProgress, error) {
	query := `
		SELECT id, job_id, job_type, table_name, source_row_count, processed_rows,
		       kafka_topic, kafka_partition, kafka_offset, started_at, completed_at,
		       last_updated_at, status, error_message
		FROM job_progress
		WHERE job_id = $1 AND status = 'running'
		ORDER BY table_name
	`

	rows, err := r.db.Query(query, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProgressRows(rows)
}

// GetRecentlyUpdated returns progress entries updated within the given duration.
func (r *ProgressRepository) GetRecentlyUpdated(since time.Duration, limit int) ([]*models.JobProgress, error) {
	query := `
		SELECT id, job_id, job_type, table_name, source_row_count, processed_rows,
		       kafka_topic, kafka_partition, kafka_offset, started_at, completed_at,
		       last_updated_at, status, error_message
		FROM job_progress
		WHERE last_updated_at > NOW() - $1::interval
		ORDER BY last_updated_at DESC
		LIMIT $2
	`

	rows, err := r.db.Query(query, since.String(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanProgressRows(rows)
}
