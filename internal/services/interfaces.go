// Package services defines interfaces for dependencies.
package services

import (
	"context"

	"github.com/google/uuid"

	"github.com/datasync/internal/connectorclient"
	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
)

// UserRepository defines the interface for user data access.
type UserRepository interface {
	GetByID(id uuid.UUID) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	Create(user *models.User) error
	Update(user *models.User) error
	UpdatePassword(userID uuid.UUID, passwordHash string) error
	List(limit, offset int) ([]*models.User, error)
	Count() (int, error)
}

// SourceRepository defines the interface for source connection data access.
type SourceRepository interface {
	GetByID(id uuid.UUID) (*models.SourceConnection, error)
	List(limit, offset int) ([]*models.SourceConnection, error)
	Count() (int, error)
	Create(conn *models.SourceConnection) error
	Update(conn *models.SourceConnection) error
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status string) error
}

// StreamRepository defines the interface for stream data access.
type StreamRepository interface {
	GetByID(id uuid.UUID) (*models.Stream, error)
	List(filter repository.StreamFilter) ([]*models.Stream, error)
	Count() (int, error)
	Create(stream *models.Stream) error
	Update(stream *models.Stream) error
	Delete(id uuid.UUID) error
	ListBySourceConnection(sourceID uuid.UUID) ([]*models.Stream, error)
	GetBySourceTable(sourceConnectionID uuid.UUID, sourceTable string) (*models.Stream, error)
}

// ConnectorClient defines the interface for AS/400 connector operations.
type ConnectorClient interface {
	TestConnectionByID(ctx context.Context, id uuid.UUID) error
	ListTables(ctx context.Context, id uuid.UUID) ([]connectorclient.TableInfo, error)
	GetTableColumns(ctx context.Context, id uuid.UUID, table string) ([]connectorclient.ColumnInfo, error)
	GetTableRowCount(ctx context.Context, id uuid.UUID, table string) (*connectorclient.TableRowCount, error)
	ReadJournalEntries(ctx context.Context, id uuid.UUID, request connectorclient.JournalRequest) ([]connectorclient.JournalEntry, error)
}

// Compile-time interface compliance checks.
var (
	_ UserRepository   = (*repository.UserRepository)(nil)
	_ SourceRepository = (*repository.SourceRepository)(nil)
	_ StreamRepository = (*repository.StreamRepository)(nil)
	// Note: httpClient is unexported, interface check skipped
	// _ ConnectorClient     = (*connectorclient.httpClient)(nil)
)
