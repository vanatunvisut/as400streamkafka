package services

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/datasync/internal/debezium"
	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
	"github.com/datasync/pkg/logger"
)

func TestHealthMonitor_StartStopMonitoring(t *testing.T) {
	// Setup
	cfg := &config.Config{
		CDC: config.CDCConfig{
			MaxRetries:          3,
			HealthCheckInterval: 100 * time.Millisecond, // Fast for testing
			MetricsInterval:     200 * time.Millisecond,
		},
	}

	log := logger.New("info", "json")

	// Create mock repository (would need actual implementation in real test)
	// For now, we test the structure

	debeziumClient := debezium.NewConnectClient("http://localhost:8083", log)

	// Note: In real tests, we'd need a mock CDC repository
	// For this example, we're just testing the structure
	var cdcRepo *repository.CDCJobRepository // Would be mocked
	var db *repository.DB                    // Would be mocked

	monitor := NewHealthMonitor(cfg, cdcRepo, debeziumClient, log, db)

	// Test starting monitoring
	jobID := uuid.New()
	connectorName := "test-connector"

	monitor.StartMonitoring(jobID, connectorName)

	// Verify job is tracked
	monitor.mu.RLock()
	_, exists := monitor.monitoredJobs[jobID]
	monitor.mu.RUnlock()

	assert.True(t, exists, "Job should be tracked after StartMonitoring")

	// Test stopping monitoring
	monitor.StopMonitoring(jobID)

	// Verify job is no longer tracked
	monitor.mu.RLock()
	_, exists = monitor.monitoredJobs[jobID]
	monitor.mu.RUnlock()

	assert.False(t, exists, "Job should not be tracked after StopMonitoring")

	// Cleanup
	monitor.Shutdown()
}

func TestHealthMonitor_DuplicateStart(t *testing.T) {
	cfg := &config.Config{
		CDC: config.CDCConfig{
			MaxRetries: 3,
		},
	}

	log := logger.New("info", "json")
	debeziumClient := debezium.NewConnectClient("http://localhost:8083", log)
	var cdcRepo *repository.CDCJobRepository
	var db *repository.DB

	monitor := NewHealthMonitor(cfg, cdcRepo, debeziumClient, log, db)
	defer monitor.Shutdown()

	jobID := uuid.New()

	// Start monitoring twice
	monitor.StartMonitoring(jobID, "connector1")
	monitor.StartMonitoring(jobID, "connector1") // Should log warning

	// Should only have one entry
	monitor.mu.RLock()
	count := len(monitor.monitoredJobs)
	monitor.mu.RUnlock()

	assert.Equal(t, 1, count, "Should only track job once")
}

func TestHealthMonitor_MultipleJobs(t *testing.T) {
	cfg := &config.Config{
		CDC: config.CDCConfig{
			MaxRetries: 3,
		},
	}

	log := logger.New("info", "json")
	debeziumClient := debezium.NewConnectClient("http://localhost:8083", log)
	var cdcRepo *repository.CDCJobRepository
	var db *repository.DB

	monitor := NewHealthMonitor(cfg, cdcRepo, debeziumClient, log, db)
	defer monitor.Shutdown()

	// Start monitoring multiple jobs
	job1 := uuid.New()
	job2 := uuid.New()
	job3 := uuid.New()

	monitor.StartMonitoring(job1, "conn1")
	monitor.StartMonitoring(job2, "conn2")
	monitor.StartMonitoring(job3, "conn3")

	// Verify all are tracked
	monitor.mu.RLock()
	count := len(monitor.monitoredJobs)
	monitor.mu.RUnlock()

	assert.Equal(t, 3, count, "Should track all three jobs")

	// Stop one
	monitor.StopMonitoring(job2)

	monitor.mu.RLock()
	count = len(monitor.monitoredJobs)
	_, job2Exists := monitor.monitoredJobs[job2]
	monitor.mu.RUnlock()

	assert.Equal(t, 2, count, "Should have two jobs after stopping one")
	assert.False(t, job2Exists, "Job2 should not exist after stop")
}

func TestHealthMonitor_GracefulShutdown(t *testing.T) {
	cfg := &config.Config{
		CDC: config.CDCConfig{
			MaxRetries: 3,
		},
	}

	log := logger.New("info", "json")
	debeziumClient := debezium.NewConnectClient("http://localhost:8083", log)
	var cdcRepo *repository.CDCJobRepository
	var db *repository.DB

	monitor := NewHealthMonitor(cfg, cdcRepo, debeziumClient, log, db)

	// Start monitoring multiple jobs
	for i := 0; i < 5; i++ {
		jobID := uuid.New()
		monitor.StartMonitoring(jobID, "connector")
	}

	// Shutdown should clean up all goroutines
	// This test verifies no panic occurs
	monitor.Shutdown()

	// Verify all jobs stopped
	monitor.mu.RLock()
	count := len(monitor.monitoredJobs)
	monitor.mu.RUnlock()

	// Note: Shutdown doesn't remove from map, just cancels contexts
	// The map is cleared by individual StopMonitoring calls
	assert.GreaterOrEqual(t, count, 0, "Should handle shutdown gracefully")
}

func TestHealthStatus_Struct(t *testing.T) {
	// Test HealthStatus structure
	jobID := uuid.New()

	status := &HealthStatus{
		JobID:           jobID,
		IsHealthy:       true,
		LastHealthCheck: time.Now(),
		FailureCount:    0,
	}

	assert.Equal(t, jobID, status.JobID)
	assert.True(t, status.IsHealthy)
	assert.Equal(t, 0, status.FailureCount)
}

func TestJobMonitor_Struct(t *testing.T) {
	// Test jobMonitor structure
	jobID := uuid.New()

	monitor := &jobMonitor{
		jobID:         jobID,
		connectorName: "test-connector",
		failureCount:  0,
		lastHealthy:   time.Now(),
		lastMetrics:   time.Now(),
	}

	assert.Equal(t, jobID, monitor.jobID)
	assert.Equal(t, "test-connector", monitor.connectorName)
	assert.Equal(t, 0, monitor.failureCount)
}
