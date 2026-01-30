package testutil_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/datasync/internal/testutil"
)

// This file demonstrates how to use the test utilities.
// It's meant as a reference for developers writing tests.

// Example 1: Using test fixtures
func TestFixtures_Example(t *testing.T) {
	// Create test data using fixtures
	user := testutil.NewTestUser()
	admin := testutil.NewTestAdminUser()
	source := testutil.NewTestSourceConnection()
	stream := testutil.NewTestStream()

	// Fixtures come with sensible defaults
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "admin@example.com", admin.Email)
	assert.Equal(t, "Test AS/400", source.Name)
	assert.Equal(t, "Test Stream", stream.Name)

	// Fixtures are independent - each call creates a new instance
	user2 := testutil.NewTestUser()
	assert.NotEqual(t, user.ID, user2.ID)
}

// Example 2: Using test configuration
func TestConfig_Example(t *testing.T) {
	cfg := testutil.NewTestConfig()

	// Config comes with test-appropriate defaults
	assert.Equal(t, "sqlite", cfg.Database.Driver)
	assert.Equal(t, ":memory:", cfg.Database.DSN)
	assert.NotEmpty(t, cfg.Auth.SecretKey)
	assert.NotEmpty(t, cfg.Encryption.Key)
}

// Example 3: Using test logger
func TestLogger_Example(t *testing.T) {
	logger := testutil.NewTestLogger()

	// Logger is disabled for quiet tests
	logger.Info().Msg("This won't print during tests")
	logger.Error().Msg("Neither will this")

	// Perfect for passing to services that need a logger
	assert.NotNil(t, logger)
}

// Example 4: HTTP Test Helper
func TestHTTPHelper_Example(t *testing.T) {
	helper := testutil.NewHTTPTestHelper(t)

	// HTTPTestHelper provides a Fiber app ready for testing
	// See internal/api/handlers/*_test.go for real handler test examples
	assert.NotNil(t, helper.App)
	assert.NotNil(t, helper.T)
}

// Example 5: Table-driven test pattern
func TestTableDriven_Example(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"zero", 0, 0},
		{"positive", 5, 25},
		{"negative", -3, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.input * tt.input
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Example 6: Subtests
func TestSubtests_Example(t *testing.T) {
	user := testutil.NewTestUser()

	t.Run("HasValidEmail", func(t *testing.T) {
		assert.Contains(t, user.Email, "@")
	})

	t.Run("IsActive", func(t *testing.T) {
		assert.True(t, user.IsActive)
	})

	t.Run("HasRole", func(t *testing.T) {
		assert.NotEmpty(t, user.Role)
	})
}

// Example 7: Using auth headers
func TestAuthHeaders_Example(t *testing.T) {
	headers := testutil.WithAuthHeader("test-token-123")

	assert.Contains(t, headers, "Authorization")
	assert.Equal(t, "Bearer test-token-123", headers["Authorization"])
}

// Note: For actual mock usage examples, see internal/services/*_test.go
// For HTTP handler test examples, see internal/api/handlers/*_test.go
// For repository test patterns, see the documentation in TESTING.md
