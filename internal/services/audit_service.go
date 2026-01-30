// Package services provides business logic services.
package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
)

// AuditService handles audit logging business logic.
type AuditService struct {
	auditRepo *repository.AuditRepository
	logger    zerolog.Logger
}

// NewAuditService creates a new audit service.
func NewAuditService(db *repository.DB, logger zerolog.Logger) *AuditService {
	return &AuditService{
		auditRepo: repository.NewAuditRepository(db, logger),
		logger:    logger.With().Str("component", "audit_service").Logger(),
	}
}

// AuditAction represents types of audit actions.
type AuditAction string

const (
	ActionCreate AuditAction = "create"
	ActionUpdate AuditAction = "update"
	ActionDelete AuditAction = "delete"
	ActionStart  AuditAction = "start"
	ActionStop   AuditAction = "stop"
	ActionPause  AuditAction = "pause"
	ActionResume AuditAction = "resume"
	ActionResync AuditAction = "resync"
	ActionTest   AuditAction = "test"
	ActionLogin  AuditAction = "login"
	ActionLogout AuditAction = "logout"
)

// AuditEntityType represents types of entities that can be audited.
type AuditEntityType string

const (
	EntitySourceConnection AuditEntityType = "source_connection"
	EntityTargetConnection AuditEntityType = "target_connection"
	EntityTableMapping     AuditEntityType = "table_mapping"
	EntityCDCJob           AuditEntityType = "cdc_job"
	EntityInitialLoadJob   AuditEntityType = "initial_load_job"
	EntityUser             AuditEntityType = "user"
	EntityAlertRule        AuditEntityType = "alert_rule"
)

// LogInput contains information for creating an audit log entry.
type LogInput struct {
	UserID     *uuid.UUID              // User who performed the action
	Action     AuditAction             // Action performed (create, update, delete, etc.)
	EntityType AuditEntityType         // Type of entity affected
	EntityID   *uuid.UUID              // ID of the entity affected
	Details    map[string]interface{}  // Additional details (before/after, changes, etc.)
	IPAddress  string                  // IP address of the user
}

// Log creates an audit log entry.
func (s *AuditService) Log(input LogInput) error {
	// Marshal details to JSON
	detailsJSON, err := json.Marshal(input.Details)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("action", string(input.Action)).
			Str("entity_type", string(input.EntityType)).
			Msg("Failed to marshal audit details")
		return fmt.Errorf("failed to marshal audit details: %w", err)
	}

	auditLog := &models.AuditLog{
		UserID:     input.UserID,
		Action:     string(input.Action),
		EntityType: string(input.EntityType),
		EntityID:   input.EntityID,
		Details:    string(detailsJSON),
		IPAddress:  input.IPAddress,
	}

	if err := s.auditRepo.Create(auditLog); err != nil {
		return err
	}

	s.logger.Info().
		Str("action", string(input.Action)).
		Str("entity_type", string(input.EntityType)).
		Str("entity_id", func() string {
			if input.EntityID != nil {
				return input.EntityID.String()
			}
			return ""
		}()).
		Str("user_id", func() string {
			if input.UserID != nil {
				return input.UserID.String()
			}
			return "system"
		}()).
		Msg("Audit log created")

	return nil
}

// LogCreate logs a create action.
func (s *AuditService) LogCreate(userID *uuid.UUID, entityType AuditEntityType, entityID uuid.UUID, details map[string]interface{}, ipAddress string) error {
	return s.Log(LogInput{
		UserID:     userID,
		Action:     ActionCreate,
		EntityType: entityType,
		EntityID:   &entityID,
		Details:    details,
		IPAddress:  ipAddress,
	})
}

// LogUpdate logs an update action.
func (s *AuditService) LogUpdate(userID *uuid.UUID, entityType AuditEntityType, entityID uuid.UUID, before, after map[string]interface{}, ipAddress string) error {
	details := map[string]interface{}{
		"before": before,
		"after":  after,
	}
	return s.Log(LogInput{
		UserID:     userID,
		Action:     ActionUpdate,
		EntityType: entityType,
		EntityID:   &entityID,
		Details:    details,
		IPAddress:  ipAddress,
	})
}

// LogDelete logs a delete action.
func (s *AuditService) LogDelete(userID *uuid.UUID, entityType AuditEntityType, entityID uuid.UUID, details map[string]interface{}, ipAddress string) error {
	return s.Log(LogInput{
		UserID:     userID,
		Action:     ActionDelete,
		EntityType: entityType,
		EntityID:   &entityID,
		Details:    details,
		IPAddress:  ipAddress,
	})
}

// LogStart logs a start action (for jobs).
func (s *AuditService) LogStart(userID *uuid.UUID, entityType AuditEntityType, entityID uuid.UUID, details map[string]interface{}, ipAddress string) error {
	return s.Log(LogInput{
		UserID:     userID,
		Action:     ActionStart,
		EntityType: entityType,
		EntityID:   &entityID,
		Details:    details,
		IPAddress:  ipAddress,
	})
}

// LogStop logs a stop action (for jobs).
func (s *AuditService) LogStop(userID *uuid.UUID, entityType AuditEntityType, entityID uuid.UUID, details map[string]interface{}, ipAddress string) error {
	return s.Log(LogInput{
		UserID:     userID,
		Action:     ActionStop,
		EntityType: entityType,
		EntityID:   &entityID,
		Details:    details,
		IPAddress:  ipAddress,
	})
}

// LogPause logs a pause action (for jobs).
func (s *AuditService) LogPause(userID *uuid.UUID, entityType AuditEntityType, entityID uuid.UUID, details map[string]interface{}, ipAddress string) error {
	return s.Log(LogInput{
		UserID:     userID,
		Action:     ActionPause,
		EntityType: entityType,
		EntityID:   &entityID,
		Details:    details,
		IPAddress:  ipAddress,
	})
}

// LogResume logs a resume action (for jobs).
func (s *AuditService) LogResume(userID *uuid.UUID, entityType AuditEntityType, entityID uuid.UUID, details map[string]interface{}, ipAddress string) error {
	return s.Log(LogInput{
		UserID:     userID,
		Action:     ActionResume,
		EntityType: entityType,
		EntityID:   &entityID,
		Details:    details,
		IPAddress:  ipAddress,
	})
}

// List retrieves audit logs with pagination and filters.
func (s *AuditService) List(limit, offset int, filters map[string]interface{}) ([]*models.AuditLog, int, error) {
	logs, err := s.auditRepo.List(limit, offset, filters)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.auditRepo.Count(filters)
	if err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// GetByID retrieves an audit log by ID.
func (s *AuditService) GetByID(id int64) (*models.AuditLog, error) {
	return s.auditRepo.GetByID(id)
}

// ListByEntity retrieves audit logs for a specific entity.
func (s *AuditService) ListByEntity(entityType string, entityID uuid.UUID, limit, offset int) ([]*models.AuditLog, error) {
	return s.auditRepo.ListByEntity(entityType, entityID, limit, offset)
}

// ListByUser retrieves audit logs for a specific user.
func (s *AuditService) ListByUser(userID uuid.UUID, limit, offset int) ([]*models.AuditLog, error) {
	return s.auditRepo.ListByUser(userID, limit, offset)
}

// CleanupOld deletes audit logs older than specified days.
func (s *AuditService) CleanupOld(days int) (int64, error) {
	if days < 1 {
		return 0, fmt.Errorf("days must be at least 1")
	}

	rowsDeleted, err := s.auditRepo.DeleteOlderThan(days)
	if err != nil {
		return 0, err
	}

	s.logger.Info().
		Int("days", days).
		Int64("rows_deleted", rowsDeleted).
		Msg("Cleaned up old audit logs")

	return rowsDeleted, nil
}

// ParseDetails parses the details JSON string into a map.
func (s *AuditService) ParseDetails(detailsJSON string) (map[string]interface{}, error) {
	return repository.UnmarshalDetails(detailsJSON)
}

// BuildChangeDetails creates a details map for tracking changes.
func BuildChangeDetails(changes map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"changes":   changes,
		"timestamp": time.Now().Format(time.RFC3339),
	}
}

// BuildEntityDetails creates a details map for an entity snapshot.
func BuildEntityDetails(entity interface{}) map[string]interface{} {
	details := make(map[string]interface{})

	// Use reflection or manual mapping depending on the entity type
	// For now, we'll accept a map or convert to map via JSON
	if entityMap, ok := entity.(map[string]interface{}); ok {
		for k, v := range entityMap {
			details[k] = v
		}
	} else {
		// Convert to JSON and back to map
		data, err := json.Marshal(entity)
		if err == nil {
			_ = json.Unmarshal(data, &details)
		}
	}

	details["timestamp"] = time.Now().Format(time.RFC3339)
	return details
}
