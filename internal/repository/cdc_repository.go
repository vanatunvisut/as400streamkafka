package repository

import (
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
)

// CDCJobRepository handles CDC job data access.
type CDCJobRepository struct {
	db     *DB
	logger zerolog.Logger
}

// NewCDCJobRepository creates a new CDC job repository.
func NewCDCJobRepository(db *DB, logger zerolog.Logger) *CDCJobRepository {
	return &CDCJobRepository{
		db:     db,
		logger: logger.With().Str("component", "cdc_job_repository").Logger(),
	}
}

// GetByID retrieves a CDC job by ID.
func (r *CDCJobRepository) GetByID(id uuid.UUID) (*models.CDCJob, error) {
	query := `
		SELECT id, name, status, stream_id,
		       source_connection_id, tables, snapshot_mode, connector_name,
		       journal_name, journal_library, last_journal_position, last_kafka_offset,
		       started_at, stopped_at, error_message, created_by, created_at
		FROM cdc_jobs
		WHERE id = $1
	`

	var job models.CDCJob
	var lastPosition, lastKafkaOffset, connectorName, tables, snapshotMode sql.NullString
	var sourceConnID, streamID sql.NullString
	var startedAt, stoppedAt sql.NullTime
	var errorMsg sql.NullString

	err := r.db.QueryRow(query, id).Scan(
		&job.ID,
		&job.Name,
		&job.Status,
		&streamID,
		&sourceConnID,
		&tables,
		&snapshotMode,
		&connectorName,
		&job.JournalName,
		&job.JournalLibrary,
		&lastPosition,
		&lastKafkaOffset,
		&startedAt,
		&stoppedAt,
		&errorMsg,
		&job.CreatedBy,
		&job.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if streamID.Valid {
		uid, _ := uuid.Parse(streamID.String)
		job.StreamID = &uid
	}
	if sourceConnID.Valid {
		uid, _ := uuid.Parse(sourceConnID.String)
		job.SourceConnectionID = &uid
	}
	if tables.Valid {
		job.Tables = &tables.String
	}
	if snapshotMode.Valid {
		job.SnapshotMode = &snapshotMode.String
	}
	if connectorName.Valid {
		job.ConnectorName = &connectorName.String
	}
	if lastPosition.Valid {
		job.LastJournalPosition = &lastPosition.String
	}
	if lastKafkaOffset.Valid {
		job.LastKafkaOffset = &lastKafkaOffset.String
	}
	if startedAt.Valid {
		job.StartedAt = &startedAt.Time
	}
	if stoppedAt.Valid {
		job.StoppedAt = &stoppedAt.Time
	}
	if errorMsg.Valid {
		job.ErrorMessage = &errorMsg.String
	}

	return &job, nil
}

// List retrieves all CDC jobs.
func (r *CDCJobRepository) List(limit, offset int) ([]*models.CDCJob, error) {
	query := `
		SELECT id, name, status, stream_id,
		       source_connection_id, tables, snapshot_mode, connector_name,
		       journal_name, journal_library, last_journal_position, last_kafka_offset,
		       started_at, stopped_at, error_message, created_by, created_at
		FROM cdc_jobs
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*models.CDCJob
	for rows.Next() {
		var job models.CDCJob
		var lastPosition, lastKafkaOffset, connectorName, tables, snapshotMode sql.NullString
		var sourceConnID, streamID sql.NullString
		var startedAt, stoppedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&job.ID,
			&job.Name,
			&job.Status,
			&streamID,
			&sourceConnID,
			&tables,
			&snapshotMode,
			&connectorName,
			&job.JournalName,
			&job.JournalLibrary,
			&lastPosition,
			&lastKafkaOffset,
			&startedAt,
			&stoppedAt,
			&errorMsg,
			&job.CreatedBy,
			&job.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if streamID.Valid {
			uid, _ := uuid.Parse(streamID.String)
			job.StreamID = &uid
		}
		if sourceConnID.Valid {
			uid, _ := uuid.Parse(sourceConnID.String)
			job.SourceConnectionID = &uid
		}
		if tables.Valid {
			job.Tables = &tables.String
		}
		if snapshotMode.Valid {
			job.SnapshotMode = &snapshotMode.String
		}
		if connectorName.Valid {
			job.ConnectorName = &connectorName.String
		}
		if lastPosition.Valid {
			job.LastJournalPosition = &lastPosition.String
		}
		if lastKafkaOffset.Valid {
			job.LastKafkaOffset = &lastKafkaOffset.String
		}
		if startedAt.Valid {
			job.StartedAt = &startedAt.Time
		}
		if stoppedAt.Valid {
			job.StoppedAt = &stoppedAt.Time
		}
		if errorMsg.Valid {
			job.ErrorMessage = &errorMsg.String
		}

		jobs = append(jobs, &job)
	}

	return jobs, rows.Err()
}

// CreateCDCJobInput represents input for creating a CDC job with all fields.
type CreateCDCJobInput struct {
	ID                 uuid.UUID
	Name               string
	StreamID           *uuid.UUID
	SourceConnectionID *uuid.UUID
	Tables             []string
	SnapshotMode       string
	JournalName        string
	JournalLibrary     string
	CreatedBy          uuid.UUID
}

// Create creates a new CDC job.
func (r *CDCJobRepository) Create(job *models.CDCJob) error {
	// Convert tables slice to JSON if present
	var tablesJSON *string
	if job.Tables != nil {
		tablesJSON = job.Tables
	}

	query := `
		INSERT INTO cdc_jobs (id, name, status, stream_id,
		                      source_connection_id, tables, snapshot_mode,
		                      journal_name, journal_library, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at
	`

	return r.db.QueryRow(
		query,
		job.ID,
		job.Name,
		job.Status,
		job.StreamID,
		job.SourceConnectionID,
		tablesJSON,
		job.SnapshotMode,
		job.JournalName,
		job.JournalLibrary,
		job.CreatedBy,
	).Scan(&job.CreatedAt)
}

// CreateWithTables creates a new CDC job with a table list.
func (r *CDCJobRepository) CreateWithTables(input CreateCDCJobInput) (*models.CDCJob, error) {
	// Convert tables to JSON
	var tablesJSON *string
	if len(input.Tables) > 0 {
		data, err := json.Marshal(input.Tables)
		if err != nil {
			return nil, err
		}
		s := string(data)
		tablesJSON = &s
	}

	snapshotMode := input.SnapshotMode
	if snapshotMode == "" {
		snapshotMode = "initial"
	}

	job := &models.CDCJob{
		ID:                 input.ID,
		Name:               input.Name,
		Status:             "stopped",
		StreamID:           input.StreamID,
		SourceConnectionID: input.SourceConnectionID,
		Tables:             tablesJSON,
		SnapshotMode:       &snapshotMode,
		JournalName:        input.JournalName,
		JournalLibrary:     input.JournalLibrary,
		CreatedBy:          input.CreatedBy,
	}

	if err := r.Create(job); err != nil {
		return nil, err
	}

	return job, nil
}

// UpdateStatus updates CDC job status.
func (r *CDCJobRepository) UpdateStatus(id uuid.UUID, status string) error {
	var query string
	if status == "running" {
		query = `
			UPDATE cdc_jobs
			SET status = $2, started_at = CURRENT_TIMESTAMP, stopped_at = NULL, error_message = NULL
			WHERE id = $1
		`
	} else if status == "stopped" || status == "paused" {
		query = `
			UPDATE cdc_jobs
			SET status = $2, stopped_at = CURRENT_TIMESTAMP
			WHERE id = $1
		`
	} else {
		query = `
			UPDATE cdc_jobs
			SET status = $2
			WHERE id = $1
		`
	}

	_, err := r.db.Exec(query, id, status)
	return err
}

// UpdateStatusWithError updates CDC job status with an error message.
func (r *CDCJobRepository) UpdateStatusWithError(id uuid.UUID, status, errorMsg string) error {
	query := `
		UPDATE cdc_jobs
		SET status = $2, error_message = $3, stopped_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, status, errorMsg)
	return err
}

// UpdateConnectorName updates the Debezium connector name for a CDC job.
func (r *CDCJobRepository) UpdateConnectorName(id uuid.UUID, connectorName string) error {
	query := `
		UPDATE cdc_jobs
		SET connector_name = $2
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, connectorName)
	return err
}

// UpdateJournalPosition updates the last journal position.
func (r *CDCJobRepository) UpdateJournalPosition(id uuid.UUID, position string) error {
	query := `
		UPDATE cdc_jobs
		SET last_journal_position = $2
		WHERE id = $1
	`

	_, err := r.db.Exec(query, id, position)
	return err
}

// UpdateKafkaOffset updates the last Kafka offset.
func (r *CDCJobRepository) UpdateKafkaOffset(id uuid.UUID, offset string) error {
	query := `
		UPDATE cdc_jobs
		SET last_kafka_offset = $2
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, offset)
	return err
}

// Count returns the total number of CDC jobs.
func (r *CDCJobRepository) Count() (int, error) {
	query := `SELECT COUNT(*) FROM cdc_jobs`
	var count int
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

// Delete deletes a CDC job by ID.
func (r *CDCJobRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM cdc_jobs WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// ListByStatus retrieves all CDC jobs with a specific status.
func (r *CDCJobRepository) ListByStatus(status string) ([]*models.CDCJob, error) {
	query := `
		SELECT id, name, status, stream_id,
		       source_connection_id, tables, snapshot_mode, connector_name,
		       journal_name, journal_library, last_journal_position, last_kafka_offset,
		       started_at, stopped_at, error_message, created_by, created_at
		FROM cdc_jobs
		WHERE status = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*models.CDCJob
	for rows.Next() {
		var job models.CDCJob
		var lastPosition, lastKafkaOffset, connectorName, tables, snapshotMode sql.NullString
		var sourceConnID, streamID sql.NullString
		var startedAt, stoppedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&job.ID,
			&job.Name,
			&job.Status,
			&streamID,
			&sourceConnID,
			&tables,
			&snapshotMode,
			&connectorName,
			&job.JournalName,
			&job.JournalLibrary,
			&lastPosition,
			&lastKafkaOffset,
			&startedAt,
			&stoppedAt,
			&errorMsg,
			&job.CreatedBy,
			&job.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if streamID.Valid {
			uid, _ := uuid.Parse(streamID.String)
			job.StreamID = &uid
		}
		if sourceConnID.Valid {
			uid, _ := uuid.Parse(sourceConnID.String)
			job.SourceConnectionID = &uid
		}
		if tables.Valid {
			job.Tables = &tables.String
		}
		if snapshotMode.Valid {
			job.SnapshotMode = &snapshotMode.String
		}
		if connectorName.Valid {
			job.ConnectorName = &connectorName.String
		}
		if lastPosition.Valid {
			job.LastJournalPosition = &lastPosition.String
		}
		if lastKafkaOffset.Valid {
			job.LastKafkaOffset = &lastKafkaOffset.String
		}
		if startedAt.Valid {
			job.StartedAt = &startedAt.Time
		}
		if stoppedAt.Valid {
			job.StoppedAt = &stoppedAt.Time
		}
		if errorMsg.Valid {
			job.ErrorMessage = &errorMsg.String
		}

		jobs = append(jobs, &job)
	}

	return jobs, rows.Err()
}

// GetActiveJobByStreamID retrieves an active CDC job (running, pending, or stopped) for a given stream.
func (r *CDCJobRepository) GetActiveJobByStreamID(streamID uuid.UUID) (*models.CDCJob, error) {
	query := `
		SELECT id, name, status, stream_id,
		       source_connection_id, tables, snapshot_mode, connector_name,
		       journal_name, journal_library, last_journal_position, last_kafka_offset,
		       started_at, stopped_at, error_message, created_by, created_at
		FROM cdc_jobs
		WHERE stream_id = $1 AND status IN ('running', 'pending', 'stopped', 'paused')
		LIMIT 1
	`

	var job models.CDCJob
	var lastPosition, lastKafkaOffset, connectorName, tables, snapshotMode sql.NullString
	var sourceConnID, sID sql.NullString
	var startedAt, stoppedAt sql.NullTime
	var errorMsg sql.NullString

	err := r.db.QueryRow(query, streamID).Scan(
		&job.ID,
		&job.Name,
		&job.Status,
		&sID,
		&sourceConnID,
		&tables,
		&snapshotMode,
		&connectorName,
		&job.JournalName,
		&job.JournalLibrary,
		&lastPosition,
		&lastKafkaOffset,
		&startedAt,
		&stoppedAt,
		&errorMsg,
		&job.CreatedBy,
		&job.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if sID.Valid {
		uid, _ := uuid.Parse(sID.String)
		job.StreamID = &uid
	}
	if sourceConnID.Valid {
		uid, _ := uuid.Parse(sourceConnID.String)
		job.SourceConnectionID = &uid
	}
	if tables.Valid {
		job.Tables = &tables.String
	}
	if snapshotMode.Valid {
		job.SnapshotMode = &snapshotMode.String
	}
	if connectorName.Valid {
		job.ConnectorName = &connectorName.String
	}
	if lastPosition.Valid {
		job.LastJournalPosition = &lastPosition.String
	}
	if lastKafkaOffset.Valid {
		job.LastKafkaOffset = &lastKafkaOffset.String
	}
	if startedAt.Valid {
		job.StartedAt = &startedAt.Time
	}
	if stoppedAt.Valid {
		job.StoppedAt = &stoppedAt.Time
	}
	if errorMsg.Valid {
		job.ErrorMessage = &errorMsg.String
	}

	return &job, nil
}

// CreateMetrics stores CDC job metrics.
func (r *CDCJobRepository) CreateMetrics(m *models.CDCMetrics) error {
	query := `
		INSERT INTO cdc_metrics (cdc_job_id, timestamp, lag_ms, inserts_count, updates_count, deletes_count, errors_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(query, m.CDCJobID, m.Timestamp, m.LagMs, m.InsertsCount, m.UpdatesCount, m.DeletesCount, m.ErrorsCount)
	return err
}

// GetLatestMetrics returns the most recent metrics for a CDC job.
func (r *CDCJobRepository) GetLatestMetrics(jobID uuid.UUID) (*models.CDCMetrics, error) {
	query := `
		SELECT id, cdc_job_id, timestamp, lag_ms, inserts_count, updates_count, deletes_count, errors_count
		FROM cdc_metrics
		WHERE cdc_job_id = $1
		ORDER BY timestamp DESC
		LIMIT 1
	`

	var m models.CDCMetrics
	err := r.db.QueryRow(query, jobID).Scan(
		&m.ID, &m.CDCJobID, &m.Timestamp, &m.LagMs,
		&m.InsertsCount, &m.UpdatesCount, &m.DeletesCount, &m.ErrorsCount,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}
