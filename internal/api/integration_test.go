// Package api provides integration tests for the 400Stream API.
package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/datasync/internal/api/handlers"
	"github.com/datasync/internal/api/routes"
	"github.com/datasync/internal/models"
	"github.com/datasync/internal/repository"
	"github.com/datasync/internal/testutil"
	"github.com/datasync/pkg/config"
	"github.com/datasync/pkg/utils"
)

// TestAuthFlow tests the complete authentication flow.
func TestAuthFlow(t *testing.T) {
	// Setup
	db := testutil.SetupTestDB(t)
	defer db.Close()

	cfg := testutil.NewTestConfig()
	app := setupTestApp(cfg, db)
	helper := &testutil.HTTPTestHelper{App: app, T: t}

	// Create a test user
	passwordHash, err := utils.HashPassword("password123")
	require.NoError(t, err)

	testUser := &models.User{
		ID:           uuid.New(),
		Email:        "test@example.com",
		PasswordHash: passwordHash,
		Name:         "Test User",
		Role:         "user",
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	userRepo := repository.NewUserRepository(db, testutil.NewTestLogger())
	err = userRepo.Create(testUser)
	require.NoError(t, err)

	t.Run("Login with valid credentials", func(t *testing.T) {
		loginReq := map[string]string{
			"email":    "test@example.com",
			"password": "password123",
		}

		resp := helper.Post("/api/v1/auth/login", loginReq, nil)
		assert.Equal(t, http.StatusOK, resp.Code)

		var loginResp handlers.LoginResponse
		helper.ParseJSON(resp, &loginResp)

		assert.True(t, loginResp.Success)
		assert.NotEmpty(t, loginResp.AccessToken)
		assert.NotEmpty(t, loginResp.RefreshToken)
		assert.Greater(t, loginResp.ExpiresIn, int64(0))
	})

	t.Run("Login with invalid credentials", func(t *testing.T) {
		loginReq := map[string]string{
			"email":    "test@example.com",
			"password": "wrongpassword",
		}

		resp := helper.Post("/api/v1/auth/login", loginReq, nil)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)

		var errResp handlers.ErrorResponse
		helper.ParseJSON(resp, &errResp)
		assert.False(t, errResp.Success)
		assert.Contains(t, errResp.Error, "invalid credentials")
	})

	t.Run("Login with non-existent user", func(t *testing.T) {
		loginReq := map[string]string{
			"email":    "nonexistent@example.com",
			"password": "password123",
		}

		resp := helper.Post("/api/v1/auth/login", loginReq, nil)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("Access protected endpoint with valid token", func(t *testing.T) {
		// Login first to get token
		loginReq := map[string]string{
			"email":    "test@example.com",
			"password": "password123",
		}

		loginResp := helper.Post("/api/v1/auth/login", loginReq, nil)
		var loginData handlers.LoginResponse
		helper.ParseJSON(loginResp, &loginData)

		// Access /me endpoint with token
		headers := testutil.WithAuthHeader(loginData.AccessToken)
		resp := helper.Get("/api/v1/auth/me", headers)

		assert.Equal(t, http.StatusOK, resp.Code)

		var meResp map[string]interface{}
		helper.ParseJSON(resp, &meResp)

		assert.True(t, meResp["success"].(bool))
		user := meResp["user"].(map[string]interface{})
		assert.Equal(t, "test@example.com", user["email"])
		assert.Equal(t, "Test User", user["name"])
	})

	t.Run("Access protected endpoint without token", func(t *testing.T) {
		resp := helper.Get("/api/v1/auth/me", nil)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("Access protected endpoint with invalid token", func(t *testing.T) {
		headers := testutil.WithAuthHeader("invalid-token")
		resp := helper.Get("/api/v1/auth/me", headers)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("Refresh token", func(t *testing.T) {
		// Login first
		loginReq := map[string]string{
			"email":    "test@example.com",
			"password": "password123",
		}

		loginResp := helper.Post("/api/v1/auth/login", loginReq, nil)
		var loginData handlers.LoginResponse
		helper.ParseJSON(loginResp, &loginData)

		// Wait a moment to ensure different issued_at timestamp
		time.Sleep(time.Second)

		// Refresh token
		refreshReq := map[string]string{
			"refresh_token": loginData.RefreshToken,
		}

		resp := helper.Post("/api/v1/auth/refresh", refreshReq, nil)
		assert.Equal(t, http.StatusOK, resp.Code)

		var refreshData handlers.LoginResponse
		helper.ParseJSON(resp, &refreshData)

		assert.True(t, refreshData.Success)
		assert.NotEmpty(t, refreshData.AccessToken)
		// New token should have different issued_at time
		assert.NotEqual(t, loginData.AccessToken, refreshData.AccessToken)
	})

	t.Run("Refresh with invalid token", func(t *testing.T) {
		refreshReq := map[string]string{
			"refresh_token": "invalid-refresh-token",
		}

		resp := helper.Post("/api/v1/auth/refresh", refreshReq, nil)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})
}

// TestSourceConnectionCRUD tests source connection CRUD operations.
func TestSourceConnectionCRUD(t *testing.T) {
	// Setup
	db := testutil.SetupTestDB(t)
	defer db.Close()

	cfg := testutil.NewTestConfig()
	app := setupTestApp(cfg, db)
	helper := &testutil.HTTPTestHelper{App: app, T: t}

	// Create and login a user
	token := createUserAndLogin(t, db, helper)
	headers := testutil.WithAuthHeader(token)

	var createdSourceID string

	t.Run("Create source connection", func(t *testing.T) {
		createReq := map[string]interface{}{
			"name":     "Test AS400",
			"host":     "as400.example.com",
			"port":     8471,
			"library":  "TESTLIB",
			"username": "testuser",
			"password": "testpass",
		}

		resp := helper.Post("/api/v1/sources", createReq, headers)
		if resp.Code != http.StatusCreated {
			// Log the error response for debugging
			var errResp map[string]interface{}
			helper.ParseJSON(resp, &errResp)
			t.Logf("Error response: %+v", errResp)
		}
		assert.Equal(t, http.StatusCreated, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		if !result["success"].(bool) {
			t.Logf("Failed to create source: %+v", result)
		}

		assert.True(t, result["success"].(bool))
		data := result["data"].(map[string]interface{})
		assert.Equal(t, "Test AS400", data["name"])
		assert.Equal(t, "as400.example.com", data["host"])
		assert.Equal(t, float64(8471), data["port"])
		assert.Equal(t, "TESTLIB", data["library"])
		assert.Equal(t, "testuser", data["username"])

		createdSourceID = data["id"].(string)
		assert.NotEmpty(t, createdSourceID)
	})

	t.Run("Create source connection without auth", func(t *testing.T) {
		createReq := map[string]interface{}{
			"name":     "Test AS400",
			"host":     "as400.example.com",
			"port":     8471,
			"library":  "TESTLIB",
			"username": "testuser",
			"password": "testpass",
		}

		resp := helper.Post("/api/v1/sources", createReq, nil)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("Create source connection with invalid data", func(t *testing.T) {
		createReq := map[string]interface{}{
			"name": "Test", // Missing required fields
		}

		resp := helper.Post("/api/v1/sources", createReq, headers)
		// Should fail (either 400 or 500 depending on validation layer)
		assert.NotEqual(t, http.StatusCreated, resp.Code)
		assert.NotEqual(t, http.StatusOK, resp.Code)
	})

	t.Run("List source connections", func(t *testing.T) {
		resp := helper.Get("/api/v1/sources", headers)
		if resp.Code != http.StatusOK {
			var errResp map[string]interface{}
			helper.ParseJSON(resp, &errResp)
			t.Logf("Error response: %+v", errResp)
		}
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		assert.True(t, result["success"].(bool))
		if result["data"] != nil {
			data := result["data"].([]interface{})
			assert.Greater(t, len(data), 0)
		}
	})

	t.Run("Get source connection by ID", func(t *testing.T) {
		resp := helper.Get("/api/v1/sources/"+createdSourceID, headers)
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		assert.True(t, result["success"].(bool))
		data := result["data"].(map[string]interface{})
		assert.Equal(t, createdSourceID, data["id"])
		assert.Equal(t, "Test AS400", data["name"])
	})

	t.Run("Get non-existent source connection", func(t *testing.T) {
		fakeID := uuid.New().String()
		resp := helper.Get("/api/v1/sources/"+fakeID, headers)
		assert.Equal(t, http.StatusNotFound, resp.Code)
	})

	t.Run("Get source with invalid ID format", func(t *testing.T) {
		resp := helper.Get("/api/v1/sources/invalid-id", headers)
		assert.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("Update source connection", func(t *testing.T) {
		updateReq := map[string]interface{}{
			"name":     "Updated AS400",
			"host":     "as400-new.example.com",
			"port":     8471,
			"library":  "NEWLIB",
			"username": "newuser",
			"password": "newpass",
		}

		resp := helper.Put("/api/v1/sources/"+createdSourceID, updateReq, headers)
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		assert.True(t, result["success"].(bool))
		data := result["data"].(map[string]interface{})
		assert.Equal(t, "Updated AS400", data["name"])
		assert.Equal(t, "as400-new.example.com", data["host"])
		assert.Equal(t, "NEWLIB", data["library"])
	})

	t.Run("Update non-existent source", func(t *testing.T) {
		fakeID := uuid.New().String()
		updateReq := map[string]interface{}{
			"name":     "Updated",
			"host":     "test.com",
			"port":     8471,
			"library":  "LIB",
			"username": "user",
			"password": "pass",
		}

		resp := helper.Put("/api/v1/sources/"+fakeID, updateReq, headers)
		assert.Equal(t, http.StatusNotFound, resp.Code)
	})

	t.Run("Delete source connection", func(t *testing.T) {
		resp := helper.Delete("/api/v1/sources/"+createdSourceID, headers)
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		assert.True(t, result["success"].(bool))
		assert.Contains(t, result["message"], "deleted")

		// Verify it's deleted
		getResp := helper.Get("/api/v1/sources/"+createdSourceID, headers)
		assert.Equal(t, http.StatusNotFound, getResp.Code)
	})

	t.Run("Delete non-existent source", func(t *testing.T) {
		fakeID := uuid.New().String()
		resp := helper.Delete("/api/v1/sources/"+fakeID, headers)
		assert.Equal(t, http.StatusNotFound, resp.Code)
	})
}

// TestStreamCRUD tests stream CRUD operations.
func TestStreamCRUD(t *testing.T) {
	// Setup
	db := testutil.SetupTestDB(t)
	defer db.Close()

	cfg := testutil.NewTestConfig()
	app := setupTestApp(cfg, db)
	helper := &testutil.HTTPTestHelper{App: app, T: t}

	token := createUserAndLogin(t, db, helper)
	headers := testutil.WithAuthHeader(token)

	// Create a source connection first
	sourceID := createTestSource(t, helper, headers)

	var createdStreamID string

	t.Run("Create stream", func(t *testing.T) {
		createReq := map[string]interface{}{
			"name":                 "Test Stream",
			"source_connection_id": sourceID,
			"source_table":         "TESTLIB.ORDERS",
			"kafka_topic":          "400stream.testlib_orders",
		}

		resp := helper.Post("/api/v1/streams", createReq, headers)
		assert.Equal(t, http.StatusCreated, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		assert.True(t, result["success"].(bool))
		data := result["data"].(map[string]interface{})
		assert.Equal(t, "Test Stream", data["name"])
		assert.Equal(t, "TESTLIB.ORDERS", data["source_table"])
		assert.Equal(t, "400stream.testlib_orders", data["kafka_topic"])

		createdStreamID = data["id"].(string)
		assert.NotEmpty(t, createdStreamID)
	})

	t.Run("List streams", func(t *testing.T) {
		resp := helper.Get("/api/v1/streams", headers)
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		assert.True(t, result["success"].(bool))
		data := result["data"].([]interface{})
		assert.Greater(t, len(data), 0)
	})

	t.Run("Get stream by ID", func(t *testing.T) {
		resp := helper.Get("/api/v1/streams/"+createdStreamID, headers)
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		assert.True(t, result["success"].(bool))
		data := result["data"].(map[string]interface{})
		assert.Equal(t, createdStreamID, data["id"])
		assert.Equal(t, "Test Stream", data["name"])
	})

	t.Run("Update stream", func(t *testing.T) {
		updateReq := map[string]interface{}{
			"name":                 "Updated Stream",
			"source_connection_id": sourceID,
			"source_table":         "TESTLIB.CUSTOMERS",
			"kafka_topic":          "400stream.testlib_customers",
		}

		resp := helper.Put("/api/v1/streams/"+createdStreamID, updateReq, headers)
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		assert.True(t, result["success"].(bool))
		data := result["data"].(map[string]interface{})
		assert.Equal(t, "Updated Stream", data["name"])
		assert.Equal(t, "TESTLIB.CUSTOMERS", data["source_table"])
	})

	t.Run("Delete stream", func(t *testing.T) {
		resp := helper.Delete("/api/v1/streams/"+createdStreamID, headers)
		assert.Equal(t, http.StatusOK, resp.Code)

		var result map[string]interface{}
		helper.ParseJSON(resp, &result)

		assert.True(t, result["success"].(bool))

		// Verify it's deleted
		getResp := helper.Get("/api/v1/streams/"+createdStreamID, headers)
		assert.Equal(t, http.StatusNotFound, getResp.Code)
	})
}

// TestErrorHandling tests various error scenarios.
func TestErrorHandling(t *testing.T) {
	// Setup
	db := testutil.SetupTestDB(t)
	defer db.Close()

	cfg := testutil.NewTestConfig()
	app := setupTestApp(cfg, db)
	helper := &testutil.HTTPTestHelper{App: app, T: t}

	token := createUserAndLogin(t, db, helper)
	headers := testutil.WithAuthHeader(token)

	t.Run("404 Not Found", func(t *testing.T) {
		fakeID := uuid.New().String()
		resp := helper.Get("/api/v1/sources/"+fakeID, headers)
		assert.Equal(t, http.StatusNotFound, resp.Code)

		var errResp handlers.ErrorResponse
		helper.ParseJSON(resp, &errResp)
		assert.False(t, errResp.Success)
		assert.Equal(t, "NOT_FOUND", errResp.Code)
	})

	t.Run("400 Bad Request - Invalid UUID", func(t *testing.T) {
		resp := helper.Get("/api/v1/sources/invalid-uuid", headers)
		assert.Equal(t, http.StatusBadRequest, resp.Code)

		var errResp handlers.ErrorResponse
		helper.ParseJSON(resp, &errResp)
		assert.False(t, errResp.Success)
		assert.Equal(t, "BAD_REQUEST", errResp.Code)
	})

	t.Run("400 Bad Request - Malformed JSON", func(t *testing.T) {
		// Send malformed JSON
		req := `{"name": "test", "invalid json`
		resp := helper.Request("POST", "/api/v1/sources", req, headers)
		assert.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("401 Unauthorized - No token", func(t *testing.T) {
		resp := helper.Get("/api/v1/sources", nil)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)

		var errResp map[string]interface{}
		helper.ParseJSON(resp, &errResp)
		assert.False(t, errResp["success"].(bool))
	})

	t.Run("401 Unauthorized - Invalid token", func(t *testing.T) {
		invalidHeaders := testutil.WithAuthHeader("invalid-token")
		resp := helper.Get("/api/v1/sources", invalidHeaders)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("401 Unauthorized - Malformed token", func(t *testing.T) {
		// Test with malformed token
		malformedHeaders := testutil.WithAuthHeader("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyLCJleHAiOjB9.invalid")
		resp := helper.Get("/api/v1/sources", malformedHeaders)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	})
}

// TestConcurrentRequests tests handling of concurrent requests.
func TestConcurrentRequests(t *testing.T) {
	// Setup
	db := testutil.SetupTestDB(t)
	defer db.Close()

	cfg := testutil.NewTestConfig()
	app := setupTestApp(cfg, db)
	helper := &testutil.HTTPTestHelper{App: app, T: t}

	token := createUserAndLogin(t, db, helper)
	headers := testutil.WithAuthHeader(token)

	t.Run("Concurrent list requests", func(t *testing.T) {
		done := make(chan bool, 10)

		// Send 10 concurrent requests
		for i := 0; i < 10; i++ {
			go func() {
				resp := helper.Get("/api/v1/sources", headers)
				assert.Equal(t, http.StatusOK, resp.Code)
				done <- true
			}()
		}

		// Wait for all requests to complete
		for i := 0; i < 10; i++ {
			<-done
		}
	})
}

// setupTestApp creates a test Fiber app with all routes.
func setupTestApp(cfg *config.Config, db *repository.DB) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: handlers.ErrorHandler,
	})

	// Setup routes
	api := app.Group("/api/v1")
	routes.SetupAuthRoutes(api, cfg, db)
	routes.SetupSourceRoutes(api, cfg, db)
	routes.SetupStreamRoutes(api, cfg, db)

	return app
}

// createUserAndLogin creates a test user and returns an access token.
func createUserAndLogin(t *testing.T, db *repository.DB, helper *testutil.HTTPTestHelper) string {
	t.Helper()

	// Create user
	passwordHash, err := utils.HashPassword("password123")
	require.NoError(t, err)

	testUser := &models.User{
		ID:           uuid.New(),
		Email:        "test@example.com",
		PasswordHash: passwordHash,
		Name:         "Test User",
		Role:         "user",
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	userRepo := repository.NewUserRepository(db, testutil.NewTestLogger())
	err = userRepo.Create(testUser)
	require.NoError(t, err)

	// Login
	loginReq := map[string]string{
		"email":    "test@example.com",
		"password": "password123",
	}

	resp := helper.Post("/api/v1/auth/login", loginReq, nil)
	require.Equal(t, http.StatusOK, resp.Code)

	var loginResp handlers.LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	require.NoError(t, err)

	return loginResp.AccessToken
}

// createTestSource creates a test source connection and returns its ID.
func createTestSource(t *testing.T, helper *testutil.HTTPTestHelper, headers map[string]string) string {
	t.Helper()

	createReq := map[string]interface{}{
		"name":     "Test AS400",
		"host":     "as400.example.com",
		"port":     8471,
		"library":  "TESTLIB",
		"username": "testuser",
		"password": "testpass",
	}

	resp := helper.Post("/api/v1/sources", createReq, headers)
	require.Equal(t, http.StatusCreated, resp.Code)

	var result map[string]interface{}
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	data := result["data"].(map[string]interface{})
	return data["id"].(string)
}
