// Package models defines data models for 400Stream.
package models

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system.
type User struct {
	ID           uuid.UUID `db:"id" json:"id"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Name         string    `db:"name" json:"name"`
	Role         string    `db:"role" json:"role"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

// SourceConnection represents an AS/400 source connection.
type SourceConnection struct {
	ID              uuid.UUID  `db:"id" json:"id"`
	Name            string     `db:"name" json:"name"`
	Host            string     `db:"host" json:"host"`
	Port            int        `db:"port" json:"port"`
	Library         string     `db:"library" json:"library"`
	Username        string     `db:"username" json:"username"`
	PasswordEncrypt string     `db:"password_encrypted" json:"-"`
	Status          string     `db:"status" json:"status"`
	LastHealthCheck *time.Time `db:"last_health_check" json:"last_health_check,omitempty"`
	CreatedBy       uuid.UUID  `db:"created_by" json:"created_by"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
}

// Stream represents a source table to Kafka topic mapping.
type Stream struct {
	ID                 uuid.UUID `db:"id" json:"id"`
	Name               string    `db:"name" json:"name"`
	SourceConnectionID uuid.UUID `db:"source_connection_id" json:"source_connection_id"`
	SourceTable        string    `db:"source_table" json:"source_table"`
	KafkaTopic         string    `db:"kafka_topic" json:"kafka_topic"`
	IsActive           bool      `db:"is_active" json:"is_active"`
	CreatedBy          uuid.UUID `db:"created_by" json:"created_by"`
	CreatedAt          time.Time `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time `db:"updated_at" json:"updated_at"`
}

// InitialLoadJob represents an initial data load job to Kafka.
type InitialLoadJob struct {
	ID                 uuid.UUID  `db:"id" json:"id"`
	Name               string     `db:"name" json:"name"`
	Status             string     `db:"status" json:"status"` // pending, running, paused, completed, failed
	SourceConnectionID uuid.UUID  `db:"source_connection_id" json:"source_connection_id"`
	StreamID           *uuid.UUID `db:"stream_id" json:"stream_id,omitempty"`
	Config             string     `db:"config" json:"config"` // JSON config
	TotalTables        int        `db:"total_tables" json:"total_tables"`
	CompletedTables    int        `db:"completed_tables" json:"completed_tables"`
	TotalRows          int64      `db:"total_rows" json:"total_rows"`
	ProcessedRows      int64      `db:"processed_rows" json:"processed_rows"`
	StartedAt          *time.Time `db:"started_at" json:"started_at,omitempty"`
	CompletedAt        *time.Time `db:"completed_at" json:"completed_at,omitempty"`
	ErrorMessage       *string    `db:"error_message" json:"error_message,omitempty"`
	CreatedBy          uuid.UUID  `db:"created_by" json:"created_by"`
	CreatedAt          time.Time  `db:"created_at" json:"created_at"`
}

// CDCJob represents a CDC (Change Data Capture) job streaming to Kafka.
type CDCJob struct {
	ID                  uuid.UUID  `db:"id" json:"id"`
	Name                string     `db:"name" json:"name"`
	Status              string     `db:"status" json:"status"` // stopped, running, paused, error
	StreamID            *uuid.UUID `db:"stream_id" json:"stream_id,omitempty"`
	SourceConnectionID  *uuid.UUID `db:"source_connection_id" json:"source_connection_id,omitempty"`
	Tables              *string    `db:"tables" json:"tables,omitempty"`                 // JSON array of table names
	SnapshotMode        *string    `db:"snapshot_mode" json:"snapshot_mode,omitempty"`   // initial, schema_only, never
	ConnectorName       *string    `db:"connector_name" json:"connector_name,omitempty"` // Debezium source connector name
	LastKafkaOffset     *string    `db:"last_kafka_offset" json:"last_kafka_offset,omitempty"`
	JournalName         string     `db:"journal_name" json:"journal_name"`
	JournalLibrary      string     `db:"journal_library" json:"journal_library"`
	LastJournalPosition *string    `db:"last_journal_position" json:"last_journal_position,omitempty"`
	StartedAt           *time.Time `db:"started_at" json:"started_at,omitempty"`
	StoppedAt           *time.Time `db:"stopped_at" json:"stopped_at,omitempty"`
	ErrorMessage        *string    `db:"error_message" json:"error_message,omitempty"`
	CreatedBy           uuid.UUID  `db:"created_by" json:"created_by"`
	CreatedAt           time.Time  `db:"created_at" json:"created_at"`
}

// CDCMetrics represents CDC metrics at a point in time.
type CDCMetrics struct {
	ID           int64     `db:"id" json:"id"`
	CDCJobID     uuid.UUID `db:"cdc_job_id" json:"cdc_job_id"`
	Timestamp    time.Time `db:"timestamp" json:"timestamp"`
	LagMs        int       `db:"lag_ms" json:"lag_ms"`
	InsertsCount int       `db:"inserts_count" json:"inserts_count"`
	UpdatesCount int       `db:"updates_count" json:"updates_count"`
	DeletesCount int       `db:"deletes_count" json:"deletes_count"`
	ErrorsCount  int       `db:"errors_count" json:"errors_count"`
}

// AlertRule represents an alert rule configuration.
type AlertRule struct {
	ID                   uuid.UUID `db:"id" json:"id"`
	Name                 string    `db:"name" json:"name"`
	RuleType             string    `db:"rule_type" json:"rule_type"` // lag_threshold, error_rate, connection_down
	Condition            string    `db:"condition" json:"condition"` // JSON condition
	NotificationChannels string    `db:"notification_channels" json:"notification_channels"` // JSON
	IsActive             bool      `db:"is_active" json:"is_active"`
	CreatedBy            uuid.UUID `db:"created_by" json:"created_by"`
	CreatedAt            time.Time `db:"created_at" json:"created_at"`
}

// AlertHistory represents a triggered alert.
type AlertHistory struct {
	ID             int64      `db:"id" json:"id"`
	AlertRuleID    uuid.UUID  `db:"alert_rule_id" json:"alert_rule_id"`
	Severity       string     `db:"severity" json:"severity"` // info, warning, critical
	Message        string     `db:"message" json:"message"`
	Details        string     `db:"details" json:"details"` // JSON
	Acknowledged   bool       `db:"acknowledged" json:"acknowledged"`
	AcknowledgedBy *uuid.UUID `db:"acknowledged_by" json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time `db:"acknowledged_at" json:"acknowledged_at,omitempty"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
}

// AuditLog represents an audit log entry.
type AuditLog struct {
	ID         int64      `db:"id" json:"id"`
	UserID     *uuid.UUID `db:"user_id" json:"user_id,omitempty"`
	Action     string     `db:"action" json:"action"`
	EntityType string     `db:"entity_type" json:"entity_type"`
	EntityID   *uuid.UUID `db:"entity_id" json:"entity_id,omitempty"`
	Details    string     `db:"details" json:"details"` // JSON
	IPAddress  string     `db:"ip_address" json:"ip_address"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`
}

// JobProgress tracks progress for initial load and CDC jobs at the table level.
type JobProgress struct {
	ID             uuid.UUID  `db:"id" json:"id"`
	JobID          uuid.UUID  `db:"job_id" json:"job_id"`
	JobType        string     `db:"job_type" json:"job_type"` // initial_load, cdc
	TableName      string     `db:"table_name" json:"table_name"`
	SourceRowCount *int64     `db:"source_row_count" json:"source_row_count,omitempty"` // Total rows in source
	ProcessedRows  int64      `db:"processed_rows" json:"processed_rows"`              // Rows processed
	KafkaTopic     *string    `db:"kafka_topic" json:"kafka_topic,omitempty"`
	KafkaPartition *int       `db:"kafka_partition" json:"kafka_partition,omitempty"`
	KafkaOffset    *int64     `db:"kafka_offset" json:"kafka_offset,omitempty"`
	StartedAt      *time.Time `db:"started_at" json:"started_at,omitempty"`
	CompletedAt    *time.Time `db:"completed_at" json:"completed_at,omitempty"`
	LastUpdatedAt  time.Time  `db:"last_updated_at" json:"last_updated_at"`
	Status         string     `db:"status" json:"status"` // pending, running, completed, failed, cancelled
	ErrorMessage   *string    `db:"error_message" json:"error_message,omitempty"`
}

// JobProgressSummary represents aggregated progress for a job.
type JobProgressSummary struct {
	JobID              uuid.UUID `json:"job_id"`
	TotalTables        int       `json:"total_tables"`
	CompletedTables    int       `json:"completed_tables"`
	RunningTables      int       `json:"running_tables"`
	FailedTables       int       `json:"failed_tables"`
	TotalSourceRows    int64     `json:"total_source_rows"`
	TotalProcessedRows int64     `json:"total_processed_rows"`
	ProgressPercent    float64   `json:"progress_percent"`
}

// JobProgressWithRate extends JobProgress with calculated rate and ETA.
type JobProgressWithRate struct {
	*JobProgress
	Rate          string `json:"rate,omitempty"`           // e.g., "50000 rows/sec"
	ETA           string `json:"eta,omitempty"`            // e.g., "18 minutes"
	ProgressPct   float64 `json:"progress_percent"`
}

// DebeziumJobFields contains Debezium-specific fields for jobs.
type DebeziumJobFields struct {
	DebeziumConfig   *string `db:"debezium_config" json:"debezium_config,omitempty"`
	DebeziumServerID *string `db:"debezium_server_id" json:"debezium_server_id,omitempty"`
	KafkaTopicPrefix *string `db:"kafka_topic_prefix" json:"kafka_topic_prefix,omitempty"`
	SnapshotMode     *string `db:"snapshot_mode" json:"snapshot_mode,omitempty"`
}
