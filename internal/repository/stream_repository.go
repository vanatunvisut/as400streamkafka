package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
)

// StreamRepository handles stream data access.
type StreamRepository struct {
	db     *DB
	logger zerolog.Logger
}

// NewStreamRepository creates a new stream repository.
func NewStreamRepository(db *DB, logger zerolog.Logger) *StreamRepository {
	return &StreamRepository{
		db:     db,
		logger: logger.With().Str("component", "stream_repository").Logger(),
	}
}

// GetByID retrieves a stream by ID.
func (r *StreamRepository) GetByID(id uuid.UUID) (*models.Stream, error) {
	query := `
		SELECT id, name, source_connection_id, source_table, kafka_topic,
		       is_active, created_by, created_at, updated_at
		FROM streams
		WHERE id = $1
	`

	var stream models.Stream
	err := r.db.QueryRow(query, id).Scan(
		&stream.ID,
		&stream.Name,
		&stream.SourceConnectionID,
		&stream.SourceTable,
		&stream.KafkaTopic,
		&stream.IsActive,
		&stream.CreatedBy,
		&stream.CreatedAt,
		&stream.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &stream, nil
}

// GetBySourceTable retrieves a stream by source connection and table.
func (r *StreamRepository) GetBySourceTable(sourceConnectionID uuid.UUID, sourceTable string) (*models.Stream, error) {
	query := `
		SELECT id, name, source_connection_id, source_table, kafka_topic,
		       is_active, created_by, created_at, updated_at
		FROM streams
		WHERE source_connection_id = $1 AND source_table = $2
	`

	var stream models.Stream
	err := r.db.QueryRow(query, sourceConnectionID, sourceTable).Scan(
		&stream.ID,
		&stream.Name,
		&stream.SourceConnectionID,
		&stream.SourceTable,
		&stream.KafkaTopic,
		&stream.IsActive,
		&stream.CreatedBy,
		&stream.CreatedAt,
		&stream.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &stream, nil
}

// StreamFilter defines filter options for listing streams.
type StreamFilter struct {
	Name               *string
	SourceConnectionID *uuid.UUID
	IsActive           *bool
	Limit              int
	Offset             int
}

// List retrieves streams with optional filtering.
func (r *StreamRepository) List(filter StreamFilter) ([]*models.Stream, error) {
	query := `
		SELECT id, name, source_connection_id, source_table, kafka_topic,
		       is_active, created_by, created_at, updated_at
		FROM streams
		WHERE 1=1
	`
	args := []interface{}{}
	argNum := 1

	if filter.Name != nil && *filter.Name != "" {
		query += fmt.Sprintf(" AND name ILIKE $%d", argNum)
		args = append(args, "%"+*filter.Name+"%")
		argNum++
	}

	if filter.SourceConnectionID != nil {
		query += fmt.Sprintf(" AND source_connection_id = $%d", argNum)
		args = append(args, *filter.SourceConnectionID)
		argNum++
	}

	if filter.IsActive != nil {
		query += fmt.Sprintf(" AND is_active = $%d", argNum)
		args = append(args, *filter.IsActive)
		argNum++
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argNum)
		args = append(args, filter.Limit)
		argNum++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argNum)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var streams []*models.Stream
	for rows.Next() {
		var stream models.Stream
		err := rows.Scan(
			&stream.ID,
			&stream.Name,
			&stream.SourceConnectionID,
			&stream.SourceTable,
			&stream.KafkaTopic,
			&stream.IsActive,
			&stream.CreatedBy,
			&stream.CreatedAt,
			&stream.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		streams = append(streams, &stream)
	}

	return streams, rows.Err()
}

// ListBySourceConnection retrieves all streams for a source connection.
func (r *StreamRepository) ListBySourceConnection(sourceConnectionID uuid.UUID) ([]*models.Stream, error) {
	return r.List(StreamFilter{
		SourceConnectionID: &sourceConnectionID,
	})
}

// ListActive retrieves all active streams.
func (r *StreamRepository) ListActive() ([]*models.Stream, error) {
	active := true
	return r.List(StreamFilter{
		IsActive: &active,
	})
}

// Create creates a new stream.
func (r *StreamRepository) Create(stream *models.Stream) error {
	query := `
		INSERT INTO streams (id, name, source_connection_id, source_table, kafka_topic, is_active, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		stream.ID,
		stream.Name,
		stream.SourceConnectionID,
		stream.SourceTable,
		stream.KafkaTopic,
		stream.IsActive,
		stream.CreatedBy,
	).Scan(&stream.CreatedAt, &stream.UpdatedAt)

	return err
}

// Update updates an existing stream.
func (r *StreamRepository) Update(stream *models.Stream) error {
	query := `
		UPDATE streams
		SET name = $2, source_table = $3, kafka_topic = $4, is_active = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING updated_at
	`

	return r.db.QueryRow(
		query,
		stream.ID,
		stream.Name,
		stream.SourceTable,
		stream.KafkaTopic,
		stream.IsActive,
	).Scan(&stream.UpdatedAt)
}

// UpdateActive updates the active status of a stream.
func (r *StreamRepository) UpdateActive(id uuid.UUID, isActive bool) error {
	query := `
		UPDATE streams
		SET is_active = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	_, err := r.db.Exec(query, id, isActive)
	return err
}

// Delete deletes a stream.
func (r *StreamRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM streams WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// Count returns the total number of streams.
func (r *StreamRepository) Count() (int, error) {
	query := `SELECT COUNT(*) FROM streams`
	var count int
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

// CountActive returns the number of active streams.
func (r *StreamRepository) CountActive() (int, error) {
	query := `SELECT COUNT(*) FROM streams WHERE is_active = true`
	var count int
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

// GetByKafkaTopic retrieves a stream by its Kafka topic.
func (r *StreamRepository) GetByKafkaTopic(kafkaTopic string) (*models.Stream, error) {
	query := `
		SELECT id, name, source_connection_id, source_table, kafka_topic,
		       is_active, created_by, created_at, updated_at
		FROM streams
		WHERE kafka_topic = $1
	`

	var stream models.Stream
	err := r.db.QueryRow(query, kafkaTopic).Scan(
		&stream.ID,
		&stream.Name,
		&stream.SourceConnectionID,
		&stream.SourceTable,
		&stream.KafkaTopic,
		&stream.IsActive,
		&stream.CreatedBy,
		&stream.CreatedAt,
		&stream.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &stream, nil
}

// GetByIDs retrieves multiple streams by their IDs.
func (r *StreamRepository) GetByIDs(ids []uuid.UUID) ([]*models.Stream, error) {
	if len(ids) == 0 {
		return []*models.Stream{}, nil
	}

	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT id, name, source_connection_id, source_table, kafka_topic,
		       is_active, created_by, created_at, updated_at
		FROM streams
		WHERE id IN (%s)
		ORDER BY created_at DESC
	`, strings.Join(placeholders, ","))

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var streams []*models.Stream
	for rows.Next() {
		var stream models.Stream
		err := rows.Scan(
			&stream.ID,
			&stream.Name,
			&stream.SourceConnectionID,
			&stream.SourceTable,
			&stream.KafkaTopic,
			&stream.IsActive,
			&stream.CreatedBy,
			&stream.CreatedAt,
			&stream.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		streams = append(streams, &stream)
	}

	return streams, rows.Err()
}

// ExistsByName checks if a stream with the given name exists for the user.
func (r *StreamRepository) ExistsByName(name string, createdBy uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM streams WHERE name = $1 AND created_by = $2)`
	var exists bool
	err := r.db.QueryRow(query, name, createdBy).Scan(&exists)
	return exists, err
}

// ExistsBySourceTable checks if a stream for the source table already exists.
func (r *StreamRepository) ExistsBySourceTable(sourceConnectionID uuid.UUID, sourceTable string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM streams WHERE source_connection_id = $1 AND source_table = $2)`
	var exists bool
	err := r.db.QueryRow(query, sourceConnectionID, sourceTable).Scan(&exists)
	return exists, err
}
