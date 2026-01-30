package repository

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
)

// InitialLoadJobRepository handles initial load job data access.
type InitialLoadJobRepository struct {
	db     *DB
	logger zerolog.Logger
}

// NewInitialLoadJobRepository creates a new initial load job repository.
func NewInitialLoadJobRepository(db *DB, logger zerolog.Logger) *InitialLoadJobRepository {
	return &InitialLoadJobRepository{
		db:     db,
		logger: logger.With().Str("component", "initial_load_job_repository").Logger(),
	}
}

// GetByID retrieves an initial load job by ID.
func (r *InitialLoadJobRepository) GetByID(id uuid.UUID) (*models.InitialLoadJob, error) {
	query := `
		SELECT id, name, status, source_connection_id, stream_id, config,
		       total_tables, completed_tables, total_rows, processed_rows,
		       started_at, completed_at, error_message, created_by, created_at
		FROM initial_load_jobs
		WHERE id = $1
	`

	var job models.InitialLoadJob
	var configJSON sql.NullString
	var streamID sql.NullString
	var startedAt, completedAt sql.NullTime
	var errorMsg sql.NullString

	err := r.db.QueryRow(query, id).Scan(
		&job.ID,
		&job.Name,
		&job.Status,
		&job.SourceConnectionID,
		&streamID,
		&configJSON,
		&job.TotalTables,
		&job.CompletedTables,
		&job.TotalRows,
		&job.ProcessedRows,
		&startedAt,
		&completedAt,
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
	if configJSON.Valid {
		job.Config = configJSON.String
	}
	if startedAt.Valid {
		job.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		job.CompletedAt = &completedAt.Time
	}
	if errorMsg.Valid {
		job.ErrorMessage = &errorMsg.String
	}

	return &job, nil
}

// List retrieves all initial load jobs.
func (r *InitialLoadJobRepository) List(limit, offset int) ([]*models.InitialLoadJob, error) {
	query := `
		SELECT id, name, status, source_connection_id, stream_id, config,
		       total_tables, completed_tables, total_rows, processed_rows,
		       started_at, completed_at, error_message, created_by, created_at
		FROM initial_load_jobs
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*models.InitialLoadJob
	for rows.Next() {
		var job models.InitialLoadJob
		var configJSON sql.NullString
		var streamID sql.NullString
		var startedAt, completedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&job.ID,
			&job.Name,
			&job.Status,
			&job.SourceConnectionID,
			&streamID,
			&configJSON,
			&job.TotalTables,
			&job.CompletedTables,
			&job.TotalRows,
			&job.ProcessedRows,
			&startedAt,
			&completedAt,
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
		if configJSON.Valid {
			job.Config = configJSON.String
		}
		if startedAt.Valid {
			job.StartedAt = &startedAt.Time
		}
		if completedAt.Valid {
			job.CompletedAt = &completedAt.Time
		}
		if errorMsg.Valid {
			job.ErrorMessage = &errorMsg.String
		}

		jobs = append(jobs, &job)
	}

	return jobs, rows.Err()
}

// Create creates a new initial load job.
func (r *InitialLoadJobRepository) Create(job *models.InitialLoadJob) error {
	query := `
		INSERT INTO initial_load_jobs (id, name, status, source_connection_id, stream_id, config, total_tables, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at
	`

	return r.db.QueryRow(
		query,
		job.ID,
		job.Name,
		job.Status,
		job.SourceConnectionID,
		job.StreamID,
		job.Config,
		job.TotalTables,
		job.CreatedBy,
	).Scan(&job.CreatedAt)
}

// UpdateStatus updates job status.
func (r *InitialLoadJobRepository) UpdateStatus(id uuid.UUID, status string) error {
	var query string
	if status == "running" {
		query = `
			UPDATE initial_load_jobs
			SET status = $2, started_at = CURRENT_TIMESTAMP
			WHERE id = $1
		`
	} else if status == "completed" || status == "failed" || status == "cancelled" {
		query = `
			UPDATE initial_load_jobs
			SET status = $2, completed_at = CURRENT_TIMESTAMP
			WHERE id = $1
		`
	} else {
		query = `
			UPDATE initial_load_jobs
			SET status = $2
			WHERE id = $1
		`
	}

	_, err := r.db.Exec(query, id, status)
	return err
}

// UpdateProgress updates job progress (processed_rows and completed_tables).
func (r *InitialLoadJobRepository) UpdateProgress(id uuid.UUID, processedRows int64, completedTables int) error {
	query := `
		UPDATE initial_load_jobs
		SET processed_rows = $2,
		    completed_tables = $3
		WHERE id = $1
	`

	_, err := r.db.Exec(query, id, processedRows, completedTables)
	return err
}

// UpdateTotalRows updates the total rows count for a job.
func (r *InitialLoadJobRepository) UpdateTotalRows(id uuid.UUID, totalRows int64) error {
	query := `
		UPDATE initial_load_jobs
		SET total_rows = $2
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, totalRows)
	return err
}

// SetError sets an error message on a job.
func (r *InitialLoadJobRepository) SetError(id uuid.UUID, errorMsg string) error {
	query := `
		UPDATE initial_load_jobs
		SET status = 'failed', error_message = $2, completed_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, errorMsg)
	return err
}

// Count returns the total number of initial load jobs.
func (r *InitialLoadJobRepository) Count() (int, error) {
	query := `SELECT COUNT(*) FROM initial_load_jobs`
	var count int
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

// Delete deletes an initial load job.
func (r *InitialLoadJobRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM initial_load_jobs WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// GetActiveJobsByStreamID retrieves active initial load jobs for a given stream.
func (r *InitialLoadJobRepository) GetActiveJobsByStreamID(streamID uuid.UUID) ([]*models.InitialLoadJob, error) {
	query := `
		SELECT id, name, status, source_connection_id, stream_id, config,
		       total_tables, completed_tables, total_rows, processed_rows,
		       started_at, completed_at, error_message, created_by, created_at
		FROM initial_load_jobs
		WHERE stream_id = $1 AND status IN ('running', 'pending', 'paused')
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, streamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*models.InitialLoadJob
	for rows.Next() {
		var job models.InitialLoadJob
		var configJSON sql.NullString
		var sID sql.NullString
		var startedAt, completedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&job.ID,
			&job.Name,
			&job.Status,
			&job.SourceConnectionID,
			&sID,
			&configJSON,
			&job.TotalTables,
			&job.CompletedTables,
			&job.TotalRows,
			&job.ProcessedRows,
			&startedAt,
			&completedAt,
			&errorMsg,
			&job.CreatedBy,
			&job.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if sID.Valid {
			uid, _ := uuid.Parse(sID.String)
			job.StreamID = &uid
		}
		if configJSON.Valid {
			job.Config = configJSON.String
		}
		if startedAt.Valid {
			job.StartedAt = &startedAt.Time
		}
		if completedAt.Valid {
			job.CompletedAt = &completedAt.Time
		}
		if errorMsg.Valid {
			job.ErrorMessage = &errorMsg.String
		}

		jobs = append(jobs, &job)
	}

	return jobs, rows.Err()
}
