package debezium

import (
	"fmt"
	"strings"
)

// AS400ConnectorConfig builds configuration for the Debezium AS/400 connector.
// Uses io.debezium.connector.db2as400.As400RpcConnector
type AS400ConnectorConfig struct {
	// Required connection settings
	Name     string
	Host     string
	Port     int
	User     string
	Password string
	Library  string

	// Topic settings
	TopicPrefix string

	// Tables to capture (library.table format)
	Tables []string

	// Journal settings
	JournalName    string
	JournalLibrary string

	// Snapshot settings
	SnapshotMode      string // initial, schema_only, never
	SnapshotFetchSize int    // rows per fetch during snapshot

	// Optional settings
	PollIntervalMs       int
	MaxBatchSize         int
	MaxQueueSize         int
	HeartbeatIntervalMs  int
	IncludeSchemaChanges bool

	// SSL/Secure settings
	Secure bool
}

// NewAS400ConnectorConfig creates a new AS/400 connector configuration with defaults.
func NewAS400ConnectorConfig(name string) *AS400ConnectorConfig {
	return &AS400ConnectorConfig{
		Name:                 name,
		Port:                 446,
		SnapshotMode:         "initial",
		SnapshotFetchSize:    50000, // rows per JDBC fetch during snapshot (larger = faster initial load)
		PollIntervalMs:       100,   // faster polling for quicker batch flush
		MaxBatchSize:         8192,  // larger batch for higher throughput
		MaxQueueSize:         131072, // large internal queue for sustained throughput
		HeartbeatIntervalMs:  10000,
		IncludeSchemaChanges: true,
		Secure:               false, // Use port mapper (449) like JT400 connector
	}
}

// WithSecure sets whether to use SSL/TLS for the connection.
func (c *AS400ConnectorConfig) WithSecure(secure bool) *AS400ConnectorConfig {
	c.Secure = secure
	return c
}

// WithConnection sets the connection details.
func (c *AS400ConnectorConfig) WithConnection(host string, port int, user, password string) *AS400ConnectorConfig {
	c.Host = host
	c.Port = port
	c.User = user
	c.Password = password
	return c
}

// WithLibrary sets the AS/400 library.
func (c *AS400ConnectorConfig) WithLibrary(library string) *AS400ConnectorConfig {
	c.Library = library
	return c
}

// WithTables sets the tables to capture.
func (c *AS400ConnectorConfig) WithTables(tables []string) *AS400ConnectorConfig {
	c.Tables = tables
	return c
}

// WithJournal sets the journal configuration.
func (c *AS400ConnectorConfig) WithJournal(name, library string) *AS400ConnectorConfig {
	c.JournalName = name
	c.JournalLibrary = library
	return c
}

// WithTopicPrefix sets the Kafka topic prefix.
func (c *AS400ConnectorConfig) WithTopicPrefix(prefix string) *AS400ConnectorConfig {
	c.TopicPrefix = prefix
	return c
}

// WithSnapshotMode sets the snapshot mode.
func (c *AS400ConnectorConfig) WithSnapshotMode(mode string) *AS400ConnectorConfig {
	c.SnapshotMode = mode
	return c
}

// WithPollInterval sets the poll interval.
func (c *AS400ConnectorConfig) WithPollInterval(ms int) *AS400ConnectorConfig {
	c.PollIntervalMs = ms
	return c
}

// WithSnapshotFetchSize sets the number of rows fetched per JDBC call during snapshot.
// Higher values improve initial load performance but use more memory.
func (c *AS400ConnectorConfig) WithSnapshotFetchSize(size int) *AS400ConnectorConfig {
	if size > 0 {
		c.SnapshotFetchSize = size
	}
	return c
}

// WithBatchSize sets the max batch size for Kafka producer batching.
func (c *AS400ConnectorConfig) WithBatchSize(size int) *AS400ConnectorConfig {
	if size > 0 {
		c.MaxBatchSize = size
	}
	return c
}

// Build builds the connector configuration map.
func (c *AS400ConnectorConfig) Build() map[string]string {
	config := map[string]string{
		"connector.class":                    "io.debezium.connector.db2as400.As400RpcConnector",
		"tasks.max":                          "1",
		"database.hostname":                  c.Host,
		"database.port":                      fmt.Sprintf("%d", c.Port),
		"database.user":                      c.User,
		"database.password":                  c.Password,
		"database.dbname":                    c.Library,
		"database.schema":                    c.Library, // Schema is same as library for AS/400
		"topic.prefix":                       c.TopicPrefix,
		"schema.history.internal.kafka.bootstrap.servers": "${CONNECT_BOOTSTRAP_SERVERS}",
		"schema.history.internal.kafka.topic":             fmt.Sprintf("%s.schema-history", c.TopicPrefix),

		// Snapshot configuration
		"snapshot.mode":       c.SnapshotMode,
		"snapshot.fetch.size": fmt.Sprintf("%d", c.SnapshotFetchSize),

		// Poll interval
		"poll.interval.ms": fmt.Sprintf("%d", c.PollIntervalMs),

		// Batch settings
		"max.batch.size": fmt.Sprintf("%d", c.MaxBatchSize),
		"max.queue.size": fmt.Sprintf("%d", c.MaxQueueSize),

		// Heartbeat
		"heartbeat.interval.ms": fmt.Sprintf("%d", c.HeartbeatIntervalMs),

		// Schema changes
		"include.schema.changes": fmt.Sprintf("%t", c.IncludeSchemaChanges),

		// Key and value converters (JSON with schema for JDBC sink compatibility)
		"key.converter":                  "org.apache.kafka.connect.json.JsonConverter",
		"key.converter.schemas.enable":   "true",
		"value.converter":                "org.apache.kafka.connect.json.JsonConverter",
		"value.converter.schemas.enable": "true",

		// SSL/Secure connection settings
		"secure":          fmt.Sprintf("%t", c.Secure),
		"database.secure": fmt.Sprintf("%t", c.Secure),
	}

	// Add table include list if specified
	if len(c.Tables) > 0 {
		config["table.include.list"] = strings.Join(c.Tables, ",")
	}

	// Add journal configuration if specified
	if c.JournalName != "" {
		config["journal.name"] = c.JournalName
	}
	if c.JournalLibrary != "" {
		config["journal.library"] = c.JournalLibrary
	}

	return config
}

// ToConnectorConfig converts to a ConnectorConfig for creation.
func (c *AS400ConnectorConfig) ToConnectorConfig() ConnectorConfig {
	return ConnectorConfig{
		Name:   c.Name,
		Config: c.Build(),
	}
}

// TopicName returns the Kafka topic name for a given table.
func (c *AS400ConnectorConfig) TopicName(tableName string) string {
	// Debezium topic format: {topic.prefix}.{library}.{table}
	return fmt.Sprintf("%s.%s.%s", c.TopicPrefix, c.Library, tableName)
}

// SnapshotModes available for the AS/400 connector.
const (
	// SnapshotModeInitial performs a full table snapshot then continues with CDC.
	SnapshotModeInitial = "initial"
	// SnapshotModeSchemaOnly captures only the schema, then begins CDC from current position.
	SnapshotModeSchemaOnly = "schema_only"
	// SnapshotModeNever skips snapshot entirely and only captures changes (CDC only).
	SnapshotModeNever = "never"
	// SnapshotModeWhenNeeded takes snapshot only if no offset is stored.
	SnapshotModeWhenNeeded = "when_needed"
)

// ValidateSnapshotMode validates a snapshot mode string.
func ValidateSnapshotMode(mode string) error {
	validModes := []string{
		SnapshotModeInitial,
		SnapshotModeSchemaOnly,
		SnapshotModeNever,
		SnapshotModeWhenNeeded,
	}
	for _, valid := range validModes {
		if mode == valid {
			return nil
		}
	}
	return fmt.Errorf("invalid snapshot mode: %s (valid modes: %s)", mode, strings.Join(validModes, ", "))
}

// AS400ConnectorStatus represents the status of an AS/400 connector.
type AS400ConnectorStatus struct {
	Name           string
	State          string
	WorkerID       string
	TaskCount      int
	RunningTasks   int
	FailedTasks    int
	ErrorMessage   string
}

// ParseConnectorStatus converts ConnectorStatus to AS400ConnectorStatus.
func ParseConnectorStatus(status *ConnectorStatus) *AS400ConnectorStatus {
	s := &AS400ConnectorStatus{
		Name:      status.Name,
		State:     status.Connector.State,
		WorkerID:  status.Connector.WorkerID,
		TaskCount: len(status.Tasks),
	}

	for _, task := range status.Tasks {
		switch task.State {
		case "RUNNING":
			s.RunningTasks++
		case "FAILED":
			s.FailedTasks++
			if s.ErrorMessage == "" && task.Trace != "" {
				s.ErrorMessage = task.Trace
			}
		}
	}

	return s
}

// IsHealthy returns true if the connector is healthy.
func (s *AS400ConnectorStatus) IsHealthy() bool {
	return s.State == "RUNNING" && s.FailedTasks == 0 && s.RunningTasks > 0
}

// SnapshotProgress represents the progress of a snapshot operation.
type SnapshotProgress struct {
	InProgress      bool
	Completed       bool
	TotalTables     int
	CompletedTables int
	CurrentTable    string
	RowsScanned     int64
}

// ParseSnapshotProgress extracts snapshot progress from connector status.
// Debezium exposes snapshot information through task metrics and JMX.
// For initial load tracking, we check the task state and connector phase.
func ParseSnapshotProgress(status *ConnectorStatus) *SnapshotProgress {
	progress := &SnapshotProgress{
		InProgress: false,
		Completed:  false,
	}

	// If connector is not running, snapshot is either not started or completed
	if status.Connector.State != "RUNNING" {
		return progress
	}

	// Check if any tasks are running
	hasRunningTasks := false
	for _, task := range status.Tasks {
		if task.State == "RUNNING" {
			hasRunningTasks = true
			break
		}
	}

	if !hasRunningTasks {
		return progress
	}

	// For Debezium, when snapshot mode is "initial", the connector will:
	// 1. Start with snapshot phase (InProgress=true, Completed=false)
	// 2. Complete snapshot and switch to streaming (InProgress=false, Completed=true)
	// 3. Continue with CDC streaming
	//
	// We can infer snapshot status from the connector being in RUNNING state.
	// Once tasks are RUNNING and connector is RUNNING, snapshot has likely started or completed.
	// To determine completion, we need to check if the connector has processed any CDC events,
	// which would indicate snapshot is done and streaming has begun.
	//
	// For now, we'll mark as in-progress if connector is RUNNING with tasks RUNNING.
	// The service layer will need to implement more sophisticated detection using Kafka offsets.
	progress.InProgress = true

	return progress
}

// IsSnapshotComplete checks if the snapshot has completed by examining connector state.
// This is a heuristic: Debezium moves from snapshot to streaming mode after initial load.
// Returns true if we detect the connector has moved past the snapshot phase.
func IsSnapshotComplete(status *ConnectorStatus) bool {
	// If connector is PAUSED or FAILED, consider snapshot incomplete/failed
	if status.Connector.State == "PAUSED" || status.Connector.State == "FAILED" {
		return false
	}

	// If connector is RUNNING with RUNNING tasks, snapshot might be in progress or complete.
	// We need additional signals to determine completion.
	// In practice, this requires:
	// 1. Checking Kafka Connect metrics API (if exposed)
	// 2. Monitoring Kafka topic offsets to see if initial records have been written
	// 3. Tracking time since connector start (heuristic: after X minutes, assume complete)
	//
	// For robust implementation, the service layer should:
	// - Poll Kafka topics for message counts
	// - Use Debezium's JMX metrics if available
	// - Set a reasonable timeout for snapshot completion

	return false // Conservative: wait for explicit completion detection
}
