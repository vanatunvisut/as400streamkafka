// Package testutil provides test utilities and mocks for testing.
package testutil

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/datasync/internal/connectorclient"
	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
)

// MockUserRepository is a mock implementation of UserRepository.
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) GetByID(id uuid.UUID) (*models.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(email string) (*models.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) Create(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Update(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) UpdatePassword(userID uuid.UUID, passwordHash string) error {
	args := m.Called(userID, passwordHash)
	return args.Error(0)
}

func (m *MockUserRepository) List(limit, offset int) ([]*models.User, error) {
	args := m.Called(limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.User), args.Error(1)
}

func (m *MockUserRepository) Count() (int, error) {
	args := m.Called()
	return args.Int(0), args.Error(1)
}

// MockSourceRepository is a mock implementation of SourceRepository.
type MockSourceRepository struct {
	mock.Mock
}

func (m *MockSourceRepository) GetByID(id uuid.UUID) (*models.SourceConnection, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SourceConnection), args.Error(1)
}

func (m *MockSourceRepository) List(limit, offset int) ([]*models.SourceConnection, error) {
	args := m.Called(limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.SourceConnection), args.Error(1)
}

func (m *MockSourceRepository) Count() (int, error) {
	args := m.Called()
	return args.Int(0), args.Error(1)
}

func (m *MockSourceRepository) Create(conn *models.SourceConnection) error {
	args := m.Called(conn)
	return args.Error(0)
}

func (m *MockSourceRepository) Update(conn *models.SourceConnection) error {
	args := m.Called(conn)
	return args.Error(0)
}

func (m *MockSourceRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockSourceRepository) UpdateStatus(id uuid.UUID, status string) error {
	args := m.Called(id, status)
	return args.Error(0)
}

// MockStreamRepository is a mock implementation of StreamRepository.
type MockStreamRepository struct {
	mock.Mock
}

func (m *MockStreamRepository) GetByID(id uuid.UUID) (*models.Stream, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Stream), args.Error(1)
}

func (m *MockStreamRepository) List(filter repository.StreamFilter) ([]*models.Stream, error) {
	args := m.Called(filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Stream), args.Error(1)
}

func (m *MockStreamRepository) Count() (int, error) {
	args := m.Called()
	return args.Int(0), args.Error(1)
}

func (m *MockStreamRepository) Create(stream *models.Stream) error {
	args := m.Called(stream)
	return args.Error(0)
}

func (m *MockStreamRepository) Update(stream *models.Stream) error {
	args := m.Called(stream)
	return args.Error(0)
}

func (m *MockStreamRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockStreamRepository) ListBySourceConnection(sourceID uuid.UUID) ([]*models.Stream, error) {
	args := m.Called(sourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Stream), args.Error(1)
}

func (m *MockStreamRepository) GetBySourceTable(sourceConnectionID uuid.UUID, sourceTable string) (*models.Stream, error) {
	args := m.Called(sourceConnectionID, sourceTable)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Stream), args.Error(1)
}

// MockConnectorClient is a mock implementation of ConnectorClient.
type MockConnectorClient struct {
	mock.Mock
}

func (m *MockConnectorClient) TestConnectionByID(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockConnectorClient) ListTables(ctx context.Context, id uuid.UUID) ([]connectorclient.TableInfo, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]connectorclient.TableInfo), args.Error(1)
}

func (m *MockConnectorClient) GetTableColumns(ctx context.Context, id uuid.UUID, table string) ([]connectorclient.ColumnInfo, error) {
	args := m.Called(ctx, id, table)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]connectorclient.ColumnInfo), args.Error(1)
}

func (m *MockConnectorClient) GetTableRowCount(ctx context.Context, id uuid.UUID, table string) (*connectorclient.TableRowCount, error) {
	args := m.Called(ctx, id, table)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*connectorclient.TableRowCount), args.Error(1)
}

func (m *MockConnectorClient) ReadJournalEntries(ctx context.Context, id uuid.UUID, request connectorclient.JournalRequest) ([]connectorclient.JournalEntry, error) {
	args := m.Called(ctx, id, request)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]connectorclient.JournalEntry), args.Error(1)
}

// MockDebeziumClient is a mock implementation of Debezium ConnectClient.
type MockDebeziumClient struct {
	mock.Mock
}

func (m *MockDebeziumClient) CreateConnector(ctx context.Context, config interface{}) (interface{}, error) {
	args := m.Called(ctx, config)
	return args.Get(0), args.Error(1)
}

func (m *MockDebeziumClient) GetConnectorStatus(ctx context.Context, name string) (interface{}, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0), args.Error(1)
}

func (m *MockDebeziumClient) PauseConnector(ctx context.Context, name string) error {
	args := m.Called(ctx, name)
	return args.Error(0)
}

func (m *MockDebeziumClient) ResumeConnector(ctx context.Context, name string) error {
	args := m.Called(ctx, name)
	return args.Error(0)
}

func (m *MockDebeziumClient) DeleteConnector(ctx context.Context, name string) error {
	args := m.Called(ctx, name)
	return args.Error(0)
}

// MockCDCJobRepository is a mock implementation of CDCJobRepository.
type MockCDCJobRepository struct {
	mock.Mock
}

func (m *MockCDCJobRepository) GetByID(id uuid.UUID) (*models.CDCJob, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.CDCJob), args.Error(1)
}

func (m *MockCDCJobRepository) Create(job *models.CDCJob) error {
	args := m.Called(job)
	return args.Error(0)
}

func (m *MockCDCJobRepository) UpdateStatus(id uuid.UUID, status string) error {
	args := m.Called(id, status)
	return args.Error(0)
}

func (m *MockCDCJobRepository) UpdateStatusWithError(id uuid.UUID, status string, errorMsg string) error {
	args := m.Called(id, status, errorMsg)
	return args.Error(0)
}

func (m *MockCDCJobRepository) UpdateConnectorName(id uuid.UUID, connectorName string) error {
	args := m.Called(id, connectorName)
	return args.Error(0)
}

func (m *MockCDCJobRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockCDCJobRepository) List(limit, offset int) ([]*models.CDCJob, error) {
	args := m.Called(limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.CDCJob), args.Error(1)
}

func (m *MockCDCJobRepository) Count() (int, error) {
	args := m.Called()
	return args.Int(0), args.Error(1)
}

// MockInitialLoadJobRepository is a mock implementation of InitialLoadJobRepository.
type MockInitialLoadJobRepository struct {
	mock.Mock
}

func (m *MockInitialLoadJobRepository) GetByID(id uuid.UUID) (*models.InitialLoadJob, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.InitialLoadJob), args.Error(1)
}

func (m *MockInitialLoadJobRepository) Create(job *models.InitialLoadJob) error {
	args := m.Called(job)
	return args.Error(0)
}

func (m *MockInitialLoadJobRepository) UpdateStatus(id uuid.UUID, status string) error {
	args := m.Called(id, status)
	return args.Error(0)
}

func (m *MockInitialLoadJobRepository) SetError(jobID uuid.UUID, errorMsg string) error {
	args := m.Called(jobID, errorMsg)
	return args.Error(0)
}

func (m *MockInitialLoadJobRepository) UpdateProgress(jobID uuid.UUID, processedRows int64, completedTables int) error {
	args := m.Called(jobID, processedRows, completedTables)
	return args.Error(0)
}

func (m *MockInitialLoadJobRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockInitialLoadJobRepository) List(limit, offset int) ([]*models.InitialLoadJob, error) {
	args := m.Called(limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.InitialLoadJob), args.Error(1)
}

func (m *MockInitialLoadJobRepository) Count() (int, error) {
	args := m.Called()
	return args.Int(0), args.Error(1)
}
