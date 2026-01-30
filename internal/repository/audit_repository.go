// Package repository provides repository implementations for data access.
package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
)

// AuditRepository handles audit log data access.
type AuditRepository struct {
	db     *DB
	logger zerolog.Logger
}

// NewAuditRepository creates a new audit repository.
func NewAuditRepository(db *DB, logger zerolog.Logger) *AuditRepository {
	return &AuditRepository{
		db:     db,
		logger: logger.With().Str("component", "audit_repository").Logger(),
	}
}

// Create creates a new audit log entry.
func (r *AuditRepository) Create(log *models.AuditLog) error {
	query := `
		INSERT INTO audit_logs (user_id, action, entity_type, entity_id, details, ip_address)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		query,
		log.UserID,
		log.Action,
		log.EntityType,
		log.EntityID,
		log.Details,
		log.IPAddress,
	).Scan(&log.ID, &log.CreatedAt)

	if err != nil {
		r.logger.Error().
			Err(err).
			Str("action", log.Action).
			Str("entity_type", log.EntityType).
			Msg("Failed to create audit log")
		return fmt.Errorf("failed to create audit log: %w", err)
	}

	return nil
}

// GetByID retrieves an audit log by ID.
func (r *AuditRepository) GetByID(id int64) (*models.AuditLog, error) {
	query := `
		SELECT id, user_id, action, entity_type, entity_id, details, ip_address, created_at
		FROM audit_logs
		WHERE id = $1
	`

	var log models.AuditLog
	err := r.db.QueryRow(query, id).Scan(
		&log.ID,
		&log.UserID,
		&log.Action,
		&log.EntityType,
		&log.EntityID,
		&log.Details,
		&log.IPAddress,
		&log.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &log, nil
}

// List retrieves audit logs with pagination and filters.
func (r *AuditRepository) List(limit, offset int, filters map[string]interface{}) ([]*models.AuditLog, error) {
	query := `
		SELECT id, user_id, action, entity_type, entity_id, details, ip_address, created_at
		FROM audit_logs
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 1

	// Add filters
	if userID, ok := filters["user_id"].(uuid.UUID); ok {
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, userID)
		argCount++
	}

	if action, ok := filters["action"].(string); ok && action != "" {
		query += fmt.Sprintf(" AND action = $%d", argCount)
		args = append(args, action)
		argCount++
	}

	if entityType, ok := filters["entity_type"].(string); ok && entityType != "" {
		query += fmt.Sprintf(" AND entity_type = $%d", argCount)
		args = append(args, entityType)
		argCount++
	}

	if entityID, ok := filters["entity_id"].(uuid.UUID); ok {
		query += fmt.Sprintf(" AND entity_id = $%d", argCount)
		args = append(args, entityID)
		argCount++
	}

	query += ` ORDER BY created_at DESC LIMIT $` + fmt.Sprintf("%d", argCount) + ` OFFSET $` + fmt.Sprintf("%d", argCount+1)
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		err := rows.Scan(
			&log.ID,
			&log.UserID,
			&log.Action,
			&log.EntityType,
			&log.EntityID,
			&log.Details,
			&log.IPAddress,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		logs = append(logs, &log)
	}

	return logs, rows.Err()
}

// Count returns the total number of audit logs matching the filters.
func (r *AuditRepository) Count(filters map[string]interface{}) (int, error) {
	query := `SELECT COUNT(*) FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	argCount := 1

	// Add same filters as List
	if userID, ok := filters["user_id"].(uuid.UUID); ok {
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, userID)
		argCount++
	}

	if action, ok := filters["action"].(string); ok && action != "" {
		query += fmt.Sprintf(" AND action = $%d", argCount)
		args = append(args, action)
		argCount++
	}

	if entityType, ok := filters["entity_type"].(string); ok && entityType != "" {
		query += fmt.Sprintf(" AND entity_type = $%d", argCount)
		args = append(args, entityType)
		argCount++
	}

	if entityID, ok := filters["entity_id"].(uuid.UUID); ok {
		query += fmt.Sprintf(" AND entity_id = $%d", argCount)
		args = append(args, entityID)
		argCount++
	}

	var count int
	err := r.db.QueryRow(query, args...).Scan(&count)
	return count, err
}

// ListByEntity retrieves audit logs for a specific entity.
func (r *AuditRepository) ListByEntity(entityType string, entityID uuid.UUID, limit, offset int) ([]*models.AuditLog, error) {
	query := `
		SELECT id, user_id, action, entity_type, entity_id, details, ip_address, created_at
		FROM audit_logs
		WHERE entity_type = $1 AND entity_id = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(query, entityType, entityID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		err := rows.Scan(
			&log.ID,
			&log.UserID,
			&log.Action,
			&log.EntityType,
			&log.EntityID,
			&log.Details,
			&log.IPAddress,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		logs = append(logs, &log)
	}

	return logs, rows.Err()
}

// ListByUser retrieves audit logs for a specific user.
func (r *AuditRepository) ListByUser(userID uuid.UUID, limit, offset int) ([]*models.AuditLog, error) {
	query := `
		SELECT id, user_id, action, entity_type, entity_id, details, ip_address, created_at
		FROM audit_logs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		err := rows.Scan(
			&log.ID,
			&log.UserID,
			&log.Action,
			&log.EntityType,
			&log.EntityID,
			&log.Details,
			&log.IPAddress,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		logs = append(logs, &log)
	}

	return logs, rows.Err()
}

// DeleteOlderThan deletes audit logs older than a specified timestamp.
func (r *AuditRepository) DeleteOlderThan(days int) (int64, error) {
	query := `
		DELETE FROM audit_logs
		WHERE created_at < NOW() - INTERVAL '1 day' * $1
	`

	result, err := r.db.Exec(query, days)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old audit logs: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	r.logger.Info().
		Int("days", days).
		Int64("rows_deleted", rowsAffected).
		Msg("Deleted old audit logs")

	return rowsAffected, nil
}

// MarshalDetails converts a map to JSON string for storage.
func MarshalDetails(details map[string]interface{}) (string, error) {
	if details == nil {
		return "{}", nil
	}

	data, err := json.Marshal(details)
	if err != nil {
		return "", fmt.Errorf("failed to marshal details: %w", err)
	}

	return string(data), nil
}

// UnmarshalDetails converts a JSON string to map.
func UnmarshalDetails(detailsJSON string) (map[string]interface{}, error) {
	if detailsJSON == "" {
		return make(map[string]interface{}), nil
	}

	var details map[string]interface{}
	if err := json.Unmarshal([]byte(detailsJSON), &details); err != nil {
		return nil, fmt.Errorf("failed to unmarshal details: %w", err)
	}

	return details, nil
}
