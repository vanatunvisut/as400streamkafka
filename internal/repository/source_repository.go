package repository

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
)

// SourceRepository handles source connection data access.
type SourceRepository struct {
	db     *DB
	logger zerolog.Logger
}

// NewSourceRepository creates a new source repository.
func NewSourceRepository(db *DB, logger zerolog.Logger) *SourceRepository {
	return &SourceRepository{
		db:     db,
		logger: logger.With().Str("component", "source_repository").Logger(),
	}
}

// GetByID retrieves a source connection by ID.
func (r *SourceRepository) GetByID(id uuid.UUID) (*models.SourceConnection, error) {
	query := `
		SELECT id, name, host, port, library, username, password_encrypted, 
		       status, last_health_check, created_by, created_at, updated_at
		FROM source_connections
		WHERE id = $1
	`

	var conn models.SourceConnection
	var lastHealthCheck sql.NullTime
	err := r.db.QueryRow(query, id).Scan(
		&conn.ID,
		&conn.Name,
		&conn.Host,
		&conn.Port,
		&conn.Library,
		&conn.Username,
		&conn.PasswordEncrypt,
		&conn.Status,
		&lastHealthCheck,
		&conn.CreatedBy,
		&conn.CreatedAt,
		&conn.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if lastHealthCheck.Valid {
		conn.LastHealthCheck = &lastHealthCheck.Time
	}

	return &conn, nil
}

// List retrieves all source connections.
func (r *SourceRepository) List(limit, offset int) ([]*models.SourceConnection, error) {
	query := `
		SELECT id, name, host, port, library, username, password_encrypted,
		       status, last_health_check, created_by, created_at, updated_at
		FROM source_connections
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var connections []*models.SourceConnection
	for rows.Next() {
		var conn models.SourceConnection
		var lastHealthCheck sql.NullTime
		err := rows.Scan(
			&conn.ID,
			&conn.Name,
			&conn.Host,
			&conn.Port,
			&conn.Library,
			&conn.Username,
			&conn.PasswordEncrypt,
			&conn.Status,
			&lastHealthCheck,
			&conn.CreatedBy,
			&conn.CreatedAt,
			&conn.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if lastHealthCheck.Valid {
			conn.LastHealthCheck = &lastHealthCheck.Time
		}
		connections = append(connections, &conn)
	}

	return connections, rows.Err()
}

// Create creates a new source connection.
func (r *SourceRepository) Create(conn *models.SourceConnection) error {
	query := `
		INSERT INTO source_connections (id, name, host, port, library, username, 
		                               password_encrypted, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at, updated_at
	`

	err := r.db.QueryRow(
		query,
		conn.ID,
		conn.Name,
		conn.Host,
		conn.Port,
		conn.Library,
		conn.Username,
		conn.PasswordEncrypt,
		conn.CreatedBy,
	).Scan(&conn.CreatedAt, &conn.UpdatedAt)

	return err
}

// Update updates an existing source connection.
func (r *SourceRepository) Update(conn *models.SourceConnection) error {
	query := `
		UPDATE source_connections
		SET name = $2, host = $3, port = $4, library = $5, username = $6,
		    password_encrypted = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING updated_at
	`

	return r.db.QueryRow(
		query,
		conn.ID,
		conn.Name,
		conn.Host,
		conn.Port,
		conn.Library,
		conn.Username,
		conn.PasswordEncrypt,
	).Scan(&conn.UpdatedAt)
}

// UpdateStatus updates connection status and health check time.
func (r *SourceRepository) UpdateStatus(id uuid.UUID, status string) error {
	query := `
		UPDATE source_connections
		SET status = $2, last_health_check = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	_, err := r.db.Exec(query, id, status)
	return err
}

// Delete deletes a source connection.
func (r *SourceRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM source_connections WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// Count returns the total number of source connections.
func (r *SourceRepository) Count() (int, error) {
	query := `SELECT COUNT(*) FROM source_connections`
	var count int
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}
