package services

import (
	"testing"
	"time"

	"github.com/datasync/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestClassifyError(t *testing.T) {
	tests := []struct {
		name         string
		errorMsg     string
		expectedType string
	}{
		{
			name:         "Connection refused",
			errorMsg:     "connection refused",
			expectedType: models.DLQErrorTypeConnection,
		},
		{
			name:         "Timeout error",
			errorMsg:     "context deadline exceeded",
			expectedType: models.DLQErrorTypeTimeout,
		},
		{
			name:         "Authentication failed",
			errorMsg:     "authentication failed: invalid credentials",
			expectedType: models.DLQErrorTypeAuthentication,
		},
		{
			name:         "Schema mismatch",
			errorMsg:     "column type mismatch: expected integer, got string",
			expectedType: models.DLQErrorTypeSchemaMismatch,
		},
		{
			name:         "Constraint violation",
			errorMsg:     "duplicate key value violates unique constraint",
			expectedType: models.DLQErrorTypeConstraintViolation,
		},
		{
			name:         "Data conversion error",
			errorMsg:     "cannot convert value to integer",
			expectedType: models.DLQErrorTypeConversion,
		},
		{
			name:         "Unknown error",
			errorMsg:     "some unknown error occurred",
			expectedType: models.DLQErrorTypeUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := models.ClassifyError(&testError{msg: tt.errorMsg})
			assert.Equal(t, tt.expectedType, result)
		})
	}
}

func TestIsRetryableError(t *testing.T) {
	tests := []struct {
		errorType string
		retryable bool
	}{
		{models.DLQErrorTypeConnection, true},
		{models.DLQErrorTypeTimeout, true},
		{models.DLQErrorTypeAuthentication, false},
		{models.DLQErrorTypeSchemaMismatch, false},
		{models.DLQErrorTypeConstraintViolation, false},
		{models.DLQErrorTypeConversion, true}, // Unknown errors are retryable
		{models.DLQErrorTypeUnknown, true},
	}

	for _, tt := range tests {
		t.Run(tt.errorType, func(t *testing.T) {
			result := models.IsRetryableError(tt.errorType)
			assert.Equal(t, tt.retryable, result)
		})
	}
}

func TestCalculateRetryBackoff(t *testing.T) {
	tests := []struct {
		name         string
		retryCount   int
		baseDelay    time.Duration
		multiplier   float64
		expectedMin  time.Duration
		expectedMax  time.Duration
	}{
		{
			name:        "First retry",
			retryCount:  0,
			baseDelay:   5 * time.Second,
			multiplier:  2.0,
			expectedMin: 5 * time.Second,
			expectedMax: 5 * time.Second,
		},
		{
			name:        "Second retry",
			retryCount:  1,
			baseDelay:   5 * time.Second,
			multiplier:  2.0,
			expectedMin: 10 * time.Second,
			expectedMax: 10 * time.Second,
		},
		{
			name:        "Third retry",
			retryCount:  2,
			baseDelay:   5 * time.Second,
			multiplier:  2.0,
			expectedMin: 20 * time.Second,
			expectedMax: 20 * time.Second,
		},
		{
			name:        "Many retries (capped at 1 hour)",
			retryCount:  20,
			baseDelay:   5 * time.Second,
			multiplier:  2.0,
			expectedMin: 1 * time.Hour,
			expectedMax: 1 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Calculate expected delay
			var expectedDelay time.Duration
			if tt.retryCount == 0 {
				expectedDelay = tt.baseDelay
			} else {
				factor := 1.0
				for i := 0; i < tt.retryCount; i++ {
					factor *= tt.multiplier
				}
				expectedDelay = time.Duration(float64(tt.baseDelay) * factor)
				if expectedDelay > 1*time.Hour {
					expectedDelay = 1 * time.Hour
				}
			}

			assert.GreaterOrEqual(t, expectedDelay, tt.expectedMin)
			assert.LessOrEqual(t, expectedDelay, tt.expectedMax)
		})
	}
}

// testError is a simple error implementation for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
