package handlers

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/datasync/internal/testutil"
)

func TestHealthCheck_Success(t *testing.T) {
	// Setup
	helper := testutil.NewHTTPTestHelper(t)
	helper.App.Get("/health", HealthCheck)

	// Execute
	resp := helper.Get("/health", nil)

	// Assert
	assert.Equal(t, 200, resp.Code)

	var result HealthResponse
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.Equal(t, "healthy", result.Status)
	assert.WithinDuration(t, time.Now().UTC(), result.Timestamp, 5*time.Second)
}

func TestHealthCheck_ReturnsJSON(t *testing.T) {
	// Setup
	helper := testutil.NewHTTPTestHelper(t)
	helper.App.Get("/health", HealthCheck)

	// Execute
	resp := helper.Get("/health", nil)

	// Assert
	assert.Equal(t, 200, resp.Code)

	// Verify it's valid JSON
	var result map[string]interface{}
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	// Check required fields exist
	assert.Contains(t, result, "status")
	assert.Contains(t, result, "timestamp")
}

func TestHealthCheck_StatusAlwaysHealthy(t *testing.T) {
	// Setup
	helper := testutil.NewHTTPTestHelper(t)
	helper.App.Get("/health", HealthCheck)

	// Execute multiple requests
	for i := 0; i < 5; i++ {
		resp := helper.Get("/health", nil)

		// Assert each response
		assert.Equal(t, 200, resp.Code)

		var result HealthResponse
		err := json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)
		assert.Equal(t, "healthy", result.Status)
	}
}
