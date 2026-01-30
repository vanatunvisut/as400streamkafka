// Package testutil provides test utilities and helpers.
package testutil

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"

	"github.com/datasync/pkg/config"
)

// NewTestLogger creates a disabled logger for testing.
func NewTestLogger() zerolog.Logger {
	return zerolog.New(nil).Level(zerolog.Disabled)
}

// NewTestConfig creates a test configuration with sensible defaults.
func NewTestConfig() *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			Host: "localhost",
			Port: "8080",
		},
		Database: config.DatabaseConfig{
			Driver: "sqlite",
			DSN:    ":memory:",
		},
		Auth: config.AuthConfig{
			SecretKey:          "test-secret-key-for-jwt-signing-32chars-minimum-length",
			AccessTokenExpiry:  15 * time.Minute,
			RefreshTokenExpiry: 7 * 24 * time.Hour,
		},
		Encryption: config.EncryptionConfig{
			Key: "12345678901234567890123456789012", // 32 bytes for AES-256
		},
	}
}

// NewTestFiberApp creates a new Fiber app for testing.
func NewTestFiberApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})
	return app
}

// HTTPTestHelper provides utilities for testing HTTP handlers.
type HTTPTestHelper struct {
	App *fiber.App
	T   *testing.T
}

// NewHTTPTestHelper creates a new HTTP test helper.
func NewHTTPTestHelper(t *testing.T) *HTTPTestHelper {
	return &HTTPTestHelper{
		App: NewTestFiberApp(),
		T:   t,
	}
}

// Request performs an HTTP request and returns the response.
func (h *HTTPTestHelper) Request(method, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		require.NoError(h.T, err)
		reqBody = bytes.NewReader(jsonBody)
	}

	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := h.App.Test(req, -1)
	require.NoError(h.T, err)

	return &httptest.ResponseRecorder{
		Code: resp.StatusCode,
		Body: bytes.NewBuffer(readBody(h.T, resp.Body)),
	}
}

// Get performs a GET request.
func (h *HTTPTestHelper) Get(path string, headers map[string]string) *httptest.ResponseRecorder {
	return h.Request("GET", path, nil, headers)
}

// Post performs a POST request.
func (h *HTTPTestHelper) Post(path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	return h.Request("POST", path, body, headers)
}

// Put performs a PUT request.
func (h *HTTPTestHelper) Put(path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	return h.Request("PUT", path, body, headers)
}

// Patch performs a PATCH request.
func (h *HTTPTestHelper) Patch(path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	return h.Request("PATCH", path, body, headers)
}

// Delete performs a DELETE request.
func (h *HTTPTestHelper) Delete(path string, headers map[string]string) *httptest.ResponseRecorder {
	return h.Request("DELETE", path, nil, headers)
}

// ParseJSON parses the response body as JSON.
func (h *HTTPTestHelper) ParseJSON(resp *httptest.ResponseRecorder, v interface{}) {
	err := json.NewDecoder(resp.Body).Decode(v)
	require.NoError(h.T, err)
}

// AssertStatus asserts the response status code.
func (h *HTTPTestHelper) AssertStatus(resp *httptest.ResponseRecorder, expectedStatus int) {
	require.Equal(h.T, expectedStatus, resp.Code)
}

// AssertJSONResponse asserts status and parses JSON response.
func (h *HTTPTestHelper) AssertJSONResponse(resp *httptest.ResponseRecorder, expectedStatus int, v interface{}) {
	h.AssertStatus(resp, expectedStatus)
	h.ParseJSON(resp, v)
}

// readBody reads the response body.
func readBody(t *testing.T, body io.ReadCloser) []byte {
	defer body.Close()
	data, err := io.ReadAll(body)
	require.NoError(t, err)
	return data
}

// WithAuthHeader creates a map with authorization header.
func WithAuthHeader(token string) map[string]string {
	return map[string]string{
		"Authorization": "Bearer " + token,
	}
}
