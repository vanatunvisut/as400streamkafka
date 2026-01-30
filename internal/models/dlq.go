package models

import (
	"time"

	"github.com/google/uuid"
)

// CDCDLQMessage represents a failed CDC message in the Dead Letter Queue.
type CDCDLQMessage struct {
	ID               int64      `db:"id" json:"id"`
	CDCJobID         uuid.UUID  `db:"cdc_job_id" json:"cdc_job_id"`
	ConnectorName    string     `db:"connector_name" json:"connector_name"`

	// Kafka message details
	KafkaTopic       string     `db:"kafka_topic" json:"kafka_topic"`
	KafkaPartition   int        `db:"kafka_partition" json:"kafka_partition"`
	KafkaOffset      int64      `db:"kafka_offset" json:"kafka_offset"`
	KafkaKey         *string    `db:"kafka_key" json:"kafka_key,omitempty"`
	KafkaValue       string     `db:"kafka_value" json:"kafka_value"`
	KafkaHeaders     *string    `db:"kafka_headers" json:"kafka_headers,omitempty"` // JSONB

	// Error details
	ErrorType        string     `db:"error_type" json:"error_type"`
	ErrorMessage     string     `db:"error_message" json:"error_message"`
	ErrorStacktrace  *string    `db:"error_stacktrace" json:"error_stacktrace,omitempty"`

	// Retry tracking
	RetryCount       int        `db:"retry_count" json:"retry_count"`
	MaxRetries       int        `db:"max_retries" json:"max_retries"`
	LastRetryAt      *time.Time `db:"last_retry_at" json:"last_retry_at,omitempty"`
	NextRetryAt      *time.Time `db:"next_retry_at" json:"next_retry_at,omitempty"`

	// Status
	Status           string     `db:"status" json:"status"`
	ResolvedAt       *time.Time `db:"resolved_at" json:"resolved_at,omitempty"`
	ResolvedBy       *uuid.UUID `db:"resolved_by" json:"resolved_by,omitempty"`

	// Timestamps
	CreatedAt        time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time  `db:"updated_at" json:"updated_at"`
}

// CDCDLQMetrics represents DLQ metrics at a point in time.
type CDCDLQMetrics struct {
	ID               int64     `db:"id" json:"id"`
	CDCJobID         uuid.UUID `db:"cdc_job_id" json:"cdc_job_id"`
	Timestamp        time.Time `db:"timestamp" json:"timestamp"`
	TotalMessages    int       `db:"total_messages" json:"total_messages"`
	PendingMessages  int       `db:"pending_messages" json:"pending_messages"`
	FailedMessages   int       `db:"failed_messages" json:"failed_messages"`
	ResolvedMessages int       `db:"resolved_messages" json:"resolved_messages"`
}

// DLQ error types
const (
	DLQErrorTypeConnection        = "connection"
	DLQErrorTypeAuthentication    = "authentication"
	DLQErrorTypeConversion        = "conversion"
	DLQErrorTypeSchemaMismatch    = "schema_mismatch"
	DLQErrorTypeConstraintViolation = "constraint_violation"
	DLQErrorTypeTimeout           = "timeout"
	DLQErrorTypeUnknown          = "unknown"
)

// DLQ message statuses
const (
	DLQStatusPending  = "pending"
	DLQStatusRetrying = "retrying"
	DLQStatusFailed   = "failed"
	DLQStatusResolved = "resolved"
	DLQStatusArchived = "archived"
)

// IsRetryable returns true if the error type is retryable.
func IsRetryableError(errorType string) bool {
	switch errorType {
	case DLQErrorTypeConnection, DLQErrorTypeTimeout:
		return true
	case DLQErrorTypeAuthentication, DLQErrorTypeSchemaMismatch, DLQErrorTypeConstraintViolation:
		return false
	default:
		return true // Unknown errors are retryable by default
	}
}

// ClassifyError classifies an error message into an error type.
func ClassifyError(err error) string {
	if err == nil {
		return DLQErrorTypeUnknown
	}

	errMsg := err.Error()

	// Connection errors
	if contains(errMsg, "connection refused", "connection reset", "connection timeout", "i/o timeout") {
		return DLQErrorTypeConnection
	}

	// Authentication errors
	if contains(errMsg, "authentication failed", "access denied", "invalid credentials") {
		return DLQErrorTypeAuthentication
	}

	// Schema errors
	if contains(errMsg, "schema", "column", "data type", "type mismatch") {
		return DLQErrorTypeSchemaMismatch
	}

	// Constraint violations
	if contains(errMsg, "constraint", "duplicate key", "foreign key", "unique violation") {
		return DLQErrorTypeConstraintViolation
	}

	// Timeout errors
	if contains(errMsg, "timeout", "deadline exceeded") {
		return DLQErrorTypeTimeout
	}

	// Conversion errors
	if contains(errMsg, "conversion", "parse", "invalid value", "cannot convert") {
		return DLQErrorTypeConversion
	}

	return DLQErrorTypeUnknown
}

// contains checks if any of the substrings exist in the string (case-insensitive).
func contains(s string, substrings ...string) bool {
	sLower := toLower(s)
	for _, sub := range substrings {
		if indexOf(sLower, toLower(sub)) >= 0 {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	// Simple ASCII lowercase conversion
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c = c + ('a' - 'A')
		}
		result[i] = c
	}
	return string(result)
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
