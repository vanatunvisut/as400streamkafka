package services

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Test helper functions that don't require mocking

func TestFormatDuration_Seconds(t *testing.T) {
	duration := 45 * time.Second
	result := formatDuration(duration)
	assert.Equal(t, "45 seconds", result)
}

func TestFormatDuration_Minutes(t *testing.T) {
	duration := 3 * time.Minute
	result := formatDuration(duration)
	assert.Equal(t, "3 minutes", result)
}

func TestFormatDuration_Hours(t *testing.T) {
	duration := 2*time.Hour + 30*time.Minute
	result := formatDuration(duration)
	assert.Equal(t, "2h 30m", result)
}

func TestFormatDuration_Days(t *testing.T) {
	duration := 25 * time.Hour
	result := formatDuration(duration)
	assert.Equal(t, "1d 1h", result)
}

func TestFormatDuration_LessThanMinute(t *testing.T) {
	duration := 30 * time.Second
	result := formatDuration(duration)
	assert.Equal(t, "30 seconds", result)
}

func TestFormatDuration_ExactHour(t *testing.T) {
	duration := 3 * time.Hour
	result := formatDuration(duration)
	assert.Equal(t, "3h 0m", result)
}

// Test JobProgress structure
func TestJobProgress_Marshaling(t *testing.T) {
	startedAt := time.Now()
	progress := &JobProgress{
		Status:             "running",
		TotalTables:        5,
		CompletedTables:    3,
		TotalRows:          10000,
		ProcessedRows:      6000,
		ProgressPercentage: 60.0,
		ETA:                "5 minutes",
		StartedAt:          &startedAt,
	}

	data, err := json.Marshal(progress)
	assert.NoError(t, err)
	assert.NotEmpty(t, data)

	var decoded JobProgress
	err = json.Unmarshal(data, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, "running", decoded.Status)
	assert.Equal(t, 5, decoded.TotalTables)
	assert.Equal(t, 3, decoded.CompletedTables)
	assert.Equal(t, 60.0, decoded.ProgressPercentage)
}

// Test CreateJobRequest structure
func TestCreateJobRequest_Marshaling(t *testing.T) {
	req := CreateJobRequest{
		Name:           "Test Load",
		BatchSize:      5000,
		ParallelTables: 4,
	}

	data, err := json.Marshal(req)
	assert.NoError(t, err)
	assert.NotEmpty(t, data)

	var decoded CreateJobRequest
	err = json.Unmarshal(data, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, "Test Load", decoded.Name)
	assert.Equal(t, 5000, decoded.BatchSize)
	assert.Equal(t, 4, decoded.ParallelTables)
}

// Integration-style tests would go here
// NOTE: These require actual database and Debezium setup
// They should be marked with build tags or skipped in unit test runs

/*
func TestInitialLoadService_Integration_CreateAndStartJob(t *testing.T) {
	// This would be an integration test requiring:
	// - Real database connection
	// - Kafka Connect running
	// - Test source and target connections
	// - Test data setup
	t.Skip("Integration test - requires external services")
}

func TestInitialLoadService_Integration_MonitorProgress(t *testing.T) {
	// This would test the progress monitoring logic with real connectors
	t.Skip("Integration test - requires external services")
}
*/
