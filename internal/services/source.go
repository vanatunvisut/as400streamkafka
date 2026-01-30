// Package services provides business logic services.
package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/connectorclient"
	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
	"github.com/datasync/pkg/utils"
)

// SourceService handles source connection business logic.
type SourceService struct {
	config          *config.Config
	sourceRepo      *repository.SourceRepository
	auditService    *AuditService
	connectorClient connectorclient.Client
	logger          zerolog.Logger
}

// NewSourceService creates a new source service.
func NewSourceService(cfg *config.Config, db *repository.DB, logger zerolog.Logger) *SourceService {
	return &SourceService{
		config:          cfg,
		sourceRepo:      repository.NewSourceRepository(db, logger),
		auditService:    NewAuditService(db, logger),
		connectorClient: connectorclient.New(logger),
		logger:          logger.With().Str("component", "source_service").Logger(),
	}
}

// List retrieves all source connections.
func (s *SourceService) List(limit, offset int) ([]*models.SourceConnection, int, error) {
	connections, err := s.sourceRepo.List(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.sourceRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	return connections, total, nil
}

// Get retrieves a source connection by ID.
func (s *SourceService) Get(id uuid.UUID) (*models.SourceConnection, error) {
	return s.sourceRepo.GetByID(id)
}

// Create creates a new source connection.
func (s *SourceService) Create(name, host string, port int, library, username, password string, createdBy uuid.UUID) (*models.SourceConnection, error) {
	// Encrypt password
	encryptedPassword, err := utils.Encrypt(password, s.config.Encryption.Key)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt password: %w", err)
	}

	conn := &models.SourceConnection{
		ID:              uuid.New(),
		Name:            name,
		Host:            host,
		Port:            port,
		Library:         library,
		Username:        username,
		PasswordEncrypt: encryptedPassword,
		Status:          "unknown",
		CreatedBy:       createdBy,
	}

	if err := s.sourceRepo.Create(conn); err != nil {
		return nil, err
	}

	s.logger.Info().
		Str("id", conn.ID.String()).
		Str("name", name).
		Str("host", host).
		Msg("Source connection created")

	// Audit log
	_ = s.auditService.LogCreate(&createdBy, EntitySourceConnection, conn.ID, map[string]interface{}{
		"name":    name,
		"host":    host,
		"port":    port,
		"library": library,
	}, "")

	return conn, nil
}

// Update updates an existing source connection.
func (s *SourceService) Update(id uuid.UUID, name, host string, port int, library, username, password string, userID *uuid.UUID) (*models.SourceConnection, error) {
	conn, err := s.sourceRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if conn == nil {
		return nil, errors.New("source connection not found")
	}

	// Capture before state for audit
	before := map[string]interface{}{
		"name":    conn.Name,
		"host":    conn.Host,
		"port":    conn.Port,
		"library": conn.Library,
	}

	// Update fields
	conn.Name = name
	conn.Host = host
	conn.Port = port
	conn.Library = library
	conn.Username = username

	// Encrypt password if provided
	if password != "" {
		encryptedPassword, err := utils.Encrypt(password, s.config.Encryption.Key)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt password: %w", err)
		}
		conn.PasswordEncrypt = encryptedPassword
	}

	if err := s.sourceRepo.Update(conn); err != nil {
		return nil, err
	}

	s.logger.Info().Str("id", id.String()).Msg("Source connection updated")

	// Audit log
	after := map[string]interface{}{
		"name":    name,
		"host":    host,
		"port":    port,
		"library": library,
	}
	_ = s.auditService.LogUpdate(userID, EntitySourceConnection, id, before, after, "")

	return conn, nil
}

// Delete deletes a source connection.
func (s *SourceService) Delete(id uuid.UUID, userID *uuid.UUID) error {
	conn, err := s.sourceRepo.GetByID(id)
	if err != nil {
		return err
	}
	if conn == nil {
		return errors.New("source connection not found")
	}

	// Capture details before deletion for audit
	details := map[string]interface{}{
		"name":    conn.Name,
		"host":    conn.Host,
		"port":    conn.Port,
		"library": conn.Library,
	}

	if err := s.sourceRepo.Delete(id); err != nil {
		return err
	}

	s.logger.Info().Str("id", id.String()).Msg("Source connection deleted")

	// Audit log
	_ = s.auditService.LogDelete(userID, EntitySourceConnection, id, details, "")

	return nil
}

// TestConnection tests connectivity to a source connection.
func (s *SourceService) TestConnection(id uuid.UUID) error {
	if s.connectorClient == nil {
		return errors.New("connector client not available")
	}

	// Call connector service
	if err := s.connectorClient.TestConnectionByID(context.Background(), id); err != nil {
		// Update status to error
		_ = s.sourceRepo.UpdateStatus(id, "error")
		return err
	}

	// Update status to online
	if err := s.sourceRepo.UpdateStatus(id, "online"); err != nil {
		return err
	}

	return nil
}

// ListTables returns a list of tables from a source connection.
func (s *SourceService) ListTables(id uuid.UUID) ([]connectorclient.TableInfo, error) {
	if s.connectorClient == nil {
		return nil, errors.New("connector client not available")
	}

	return s.connectorClient.ListTables(context.Background(), id)
}

// GetTableColumns returns column information for a table.
func (s *SourceService) GetTableColumns(id uuid.UUID, tableName string) ([]connectorclient.ColumnInfo, error) {
	if s.connectorClient == nil {
		return nil, errors.New("connector client not available")
	}

	return s.connectorClient.GetTableColumns(context.Background(), id, tableName)
}
