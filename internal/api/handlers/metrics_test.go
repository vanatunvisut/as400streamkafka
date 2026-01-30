package handlers

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/adaptor/v2"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/stretchr/testify/assert"
)

func TestMetricsEndpoint(t *testing.T) {
	// Create a new Fiber app
	app := fiber.New()

	// Add metrics endpoint
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	// Create test request
	req := httptest.NewRequest("GET", "/metrics", nil)

	// Execute request
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	// Read response body
	body, err := io.ReadAll(resp.Body)
	assert.NoError(t, err)

	bodyStr := string(body)

	// Verify it's Prometheus format (should contain # HELP, # TYPE, metrics)
	assert.Contains(t, bodyStr, "# HELP", "Response should contain Prometheus help text")
	assert.Contains(t, bodyStr, "# TYPE", "Response should contain Prometheus type declarations")

	// At minimum, should have Go runtime metrics
	assert.Contains(t, bodyStr, "go_goroutines", "Should contain Go runtime metrics")
	assert.Contains(t, bodyStr, "go_memstats", "Should contain Go memory stats")
	assert.Contains(t, bodyStr, "promhttp_metric_handler", "Should contain Prometheus handler metrics")

	// Note: Custom datasync_* metrics are registered globally but won't appear
	// until they have values set. This is normal Prometheus behavior.
	// The actual metrics will be visible when the application runs and
	// the collector starts updating them.
}

func TestMetricsContentType(t *testing.T) {
	app := fiber.New()
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	req := httptest.NewRequest("GET", "/metrics", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	// Prometheus metrics should be plain text
	contentType := resp.Header.Get("Content-Type")
	assert.Contains(t, contentType, "text/plain",
		"Content-Type should be text/plain for Prometheus metrics")
}
