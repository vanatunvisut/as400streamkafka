// Package middleware provides HTTP middleware for the API.
package middleware

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/datasync/internal/metrics"
)

// Metrics middleware records API request metrics
func Metrics() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Start timer
		start := time.Now()

		// Process request
		err := c.Next()

		// Calculate duration
		duration := time.Since(start).Seconds()

		// Get status code
		status := c.Response().StatusCode()

		// Get method and path
		method := c.Method()
		path := c.Path()

		// Normalize endpoint path (remove IDs)
		endpoint := normalizeEndpoint(path)

		// Record metrics
		metrics.RecordAPIRequest(method, endpoint, strconv.Itoa(status), duration)

		return err
	}
}

// normalizeEndpoint removes UUIDs and IDs from paths for better metric grouping
func normalizeEndpoint(path string) string {
	// Split path into segments
	segments := strings.Split(path, "/")

	// Replace UUIDs and numeric IDs with placeholders
	for i, segment := range segments {
		// Check if segment looks like a UUID
		if len(segment) == 36 && strings.Count(segment, "-") == 4 {
			segments[i] = ":id"
		} else if isNumeric(segment) {
			segments[i] = ":id"
		}
	}

	return strings.Join(segments, "/")
}

// isNumeric checks if a string is numeric
func isNumeric(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
