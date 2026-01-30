// Package testutil provides test utilities, fixtures, and helpers.
package testutil

import (
	"time"

	"github.com/google/uuid"
	"github.com/datasync/internal/models"
	"github.com/datasync/pkg/utils"
)

// NewTestUser creates a test user with default values.
func NewTestUser() *models.User {
	passwordHash, _ := utils.HashPassword("password123")
	return &models.User{
		ID:           uuid.New(),
		Email:        "test@example.com",
		PasswordHash: passwordHash,
		Name:         "Test User",
		Role:         "user",
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

// NewTestAdminUser creates a test admin user.
func NewTestAdminUser() *models.User {
	passwordHash, _ := utils.HashPassword("admin123")
	return &models.User{
		ID:           uuid.New(),
		Email:        "admin@example.com",
		PasswordHash: passwordHash,
		Name:         "Admin User",
		Role:         "admin",
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

// NewTestSourceConnection creates a test source connection.
func NewTestSourceConnection() *models.SourceConnection {
	return &models.SourceConnection{
		ID:              uuid.New(),
		Name:            "Test AS/400",
		Host:            "as400.example.com",
		Port:            8471,
		Library:         "TESTLIB",
		Username:        "testuser",
		PasswordEncrypt: "encrypted_password",
		Status:          "unknown",
		CreatedBy:       uuid.New(),
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
}

// NewTestStream creates a test stream.
func NewTestStream() *models.Stream {
	return &models.Stream{
		ID:                 uuid.New(),
		Name:               "Test Stream",
		SourceConnectionID: uuid.New(),
		SourceTable:        "TESTLIB.ORDERS",
		KafkaTopic:         "400stream.testlib_orders",
		IsActive:           true,
		CreatedBy:          uuid.New(),
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
}

// NewTestCDCJob creates a test CDC job.
func NewTestCDCJob(streamID uuid.UUID) *models.CDCJob {
	sourceID := uuid.New()
	tablesJSON := `["TABLE1","TABLE2"]`
	snapshotMode := "initial"
	connectorName := "test-connector"

	return &models.CDCJob{
		ID:                 uuid.New(),
		Name:               "Test CDC Job",
		Status:             "stopped",
		StreamID:           &streamID,
		SourceConnectionID: &sourceID,
		Tables:             &tablesJSON,
		SnapshotMode:       &snapshotMode,
		JournalName:        "QSQJRN",
		JournalLibrary:     "QSYS",
		ConnectorName:      &connectorName,
		CreatedBy:          uuid.New(),
		CreatedAt:          time.Now(),
	}
}

// NewTestInitialLoadJob creates a test initial load job.
func NewTestInitialLoadJob() *models.InitialLoadJob {
	config := `{"batch_size":1000,"parallel_tables":2}`
	streamID := uuid.New()
	return &models.InitialLoadJob{
		ID:                 uuid.New(),
		Name:               "Test Initial Load",
		Status:             "pending",
		SourceConnectionID: uuid.New(),
		StreamID:           &streamID,
		Config:             config,
		TotalTables:        2,
		CompletedTables:    0,
		TotalRows:          0,
		ProcessedRows:      0,
		CreatedBy:          uuid.New(),
		CreatedAt:          time.Now(),
	}
}
