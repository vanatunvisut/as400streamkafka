// Package config provides configuration loading and management.
package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application.
type Config struct {
	Server      ServerConfig      `mapstructure:"server"`
	Database    DatabaseConfig    `mapstructure:"database"`
	Kafka       KafkaConfig       `mapstructure:"kafka"`
	Debezium    DebeziumConfig    `mapstructure:"debezium"`
	Cache       CacheConfig       `mapstructure:"cache"`
	Log         LogConfig         `mapstructure:"log"`
	Auth        AuthConfig        `mapstructure:"auth"`
	Encryption  EncryptionConfig  `mapstructure:"encryption"`
	CDC         CDCConfig         `mapstructure:"cdc"`
	InitialLoad InitialLoadConfig `mapstructure:"initial_load"`
	Monitoring  MonitoringConfig  `mapstructure:"monitoring"`
	Alerts      AlertsConfig      `mapstructure:"alerts"`
	CORS        CORSConfig        `mapstructure:"cors"`
	RateLimit   RateLimitConfig   `mapstructure:"rate_limit"`
}

// ServerConfig holds server configuration.
type ServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         string        `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

// DatabaseConfig holds database configuration.
type DatabaseConfig struct {
	Driver          string        `mapstructure:"driver"`
	DSN             string        `mapstructure:"dsn"`
	SQLitePath      string        `mapstructure:"sqlite_path"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// KafkaConfig holds Kafka configuration.
type KafkaConfig struct {
	BootstrapServers []string `mapstructure:"bootstrap_servers"`
	ConsumerGroup    string   `mapstructure:"consumer_group"`
	AutoOffsetReset  string   `mapstructure:"auto_offset_reset"`
	MaxPollRecords   int      `mapstructure:"max_poll_records"`
	SessionTimeoutMs int      `mapstructure:"session_timeout_ms"`
	HeartbeatMs      int      `mapstructure:"heartbeat_ms"`
	ClientID         string   `mapstructure:"client_id"`
	CDCTopicPrefix   string   `mapstructure:"cdc_topic_prefix"`
}

// DebeziumConfig holds Debezium/Kafka Connect configuration.
type DebeziumConfig struct {
	ConnectURL      string `mapstructure:"connect_url"`
	TopicPrefix     string `mapstructure:"topic_prefix"`
	ConnectorPrefix string `mapstructure:"connector_prefix"`
	SnapshotMode    string `mapstructure:"snapshot_mode"`
	PollIntervalMs  int    `mapstructure:"poll_interval_ms"`
}

// CacheConfig holds cache configuration.
type CacheConfig struct {
	Type         string       `mapstructure:"type"`
	DragonflyURL string       `mapstructure:"dragonfly_url"`
	Memory       MemoryConfig `mapstructure:"memory"`
}

// MemoryConfig holds in-memory cache configuration.
type MemoryConfig struct {
	MaxSize     int64 `mapstructure:"max_size"`
	NumCounters int64 `mapstructure:"num_counters"`
}

// LogConfig holds logging configuration.
type LogConfig struct {
	Level    string `mapstructure:"level"`
	Format   string `mapstructure:"format"`
	Output   string `mapstructure:"output"`
	FilePath string `mapstructure:"file_path"`
}

// AuthConfig holds authentication configuration.
type AuthConfig struct {
	SecretKey          string        `mapstructure:"secret_key"`
	AccessTokenExpiry  time.Duration `mapstructure:"access_token_expiry"`
	RefreshTokenExpiry time.Duration `mapstructure:"refresh_token_expiry"`
}

// EncryptionConfig holds encryption configuration.
type EncryptionConfig struct {
	Key string `mapstructure:"key"`
}

// CDCConfig holds CDC engine configuration.
type CDCConfig struct {
	BatchSize              int           `mapstructure:"batch_size"`
	FlushInterval          time.Duration `mapstructure:"flush_interval"`
	Workers                int           `mapstructure:"workers"`
	MaxRetries             int           `mapstructure:"max_retries"`
	RetryDelay             time.Duration `mapstructure:"retry_delay"`
	RetryBackoffMultiplier float64       `mapstructure:"retry_backoff_multiplier"`
	HealthCheckInterval    time.Duration `mapstructure:"health_check_interval"`
	MetricsInterval        time.Duration `mapstructure:"metrics_interval"`
	DLQEnabled             bool          `mapstructure:"dlq_enabled"`
	DLQTopicSuffix         string        `mapstructure:"dlq_topic_suffix"`
	DLQAlertThreshold      int           `mapstructure:"dlq_alert_threshold"`
}

// InitialLoadConfig holds initial load configuration.
type InitialLoadConfig struct {
	BatchSize int `mapstructure:"batch_size"`
	Workers   int `mapstructure:"workers"`
	ChunkSize int `mapstructure:"chunk_size"`
}

// MonitoringConfig holds monitoring configuration.
type MonitoringConfig struct {
	PrometheusEnabled bool   `mapstructure:"prometheus_enabled"`
	PrometheusPath    string `mapstructure:"prometheus_path"`
	HealthPath        string `mapstructure:"health_path"`
}

// AlertsConfig holds alerting configuration.
type AlertsConfig struct {
	LagThresholdMs     int          `mapstructure:"lag_threshold_ms"`
	ErrorRateThreshold int          `mapstructure:"error_rate_threshold"`
	DashboardURL       string       `mapstructure:"dashboard_url"`
	Email              EmailConfig  `mapstructure:"email"`
	Slack              SlackConfig  `mapstructure:"slack"`
}

// EmailConfig holds email notification configuration.
type EmailConfig struct {
	Enabled      bool     `mapstructure:"enabled"`
	SMTPHost     string   `mapstructure:"smtp_host"`
	SMTPPort     int      `mapstructure:"smtp_port"`
	SMTPUsername string   `mapstructure:"smtp_username"`
	SMTPPassword string   `mapstructure:"smtp_password"`
	UseTLS       bool     `mapstructure:"use_tls"`
	From         string   `mapstructure:"from"`
	To           []string `mapstructure:"to"`
}

// SlackConfig holds Slack notification configuration.
type SlackConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	WebhookURL string `mapstructure:"webhook_url"`
	Channel    string `mapstructure:"channel"`
	Username   string `mapstructure:"username"`
	IconEmoji  string `mapstructure:"icon_emoji"`
}

// CORSConfig holds CORS configuration.
type CORSConfig struct {
	AllowedOrigins   []string `mapstructure:"allowed_origins"`
	AllowCredentials bool     `mapstructure:"allow_credentials"`
}

// RateLimitConfig holds rate limiting configuration.
type RateLimitConfig struct {
	Enabled          bool          `mapstructure:"enabled"`
	AuthMax          int           `mapstructure:"auth_max"`           // Max requests for auth endpoints
	AuthExpiration   time.Duration `mapstructure:"auth_expiration"`    // Time window for auth
	APIMax           int           `mapstructure:"api_max"`            // Max requests for API endpoints
	APIExpiration    time.Duration `mapstructure:"api_expiration"`     // Time window for API
	HealthCheckMax   int           `mapstructure:"health_check_max"`   // Max requests for health check (0 = no limit)
	SkipFailedLookup bool          `mapstructure:"skip_failed_lookup"` // Continue on failed IP lookup
}

// Load loads configuration from file and environment variables.
func Load() (*Config, error) {
	v := viper.New()

	// Set default values
	setDefaults(v)

	// Config file
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}

	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		// Config file is optional, continue with defaults and env vars
	}

	// Environment variables
	v.SetEnvPrefix("DATASYNC")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Override with specific env vars
	bindEnvVars(v)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Validate encryption key length
	if len(cfg.Encryption.Key) != 32 {
		return nil, fmt.Errorf("encryption key must be exactly 32 bytes, got %d bytes (key: %q)", len(cfg.Encryption.Key), cfg.Encryption.Key)
	}

	return &cfg, nil
}

// setDefaults sets default configuration values.
func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.read_timeout", "30s")
	v.SetDefault("server.write_timeout", "30s")
	v.SetDefault("server.idle_timeout", "60s")

	// Database defaults
	v.SetDefault("database.driver", "postgres")
	v.SetDefault("database.dsn", "postgres://datasync:datasync@localhost:5432/datasync?sslmode=disable")
	v.SetDefault("database.sqlite_path", "./data/datasync.db")
	v.SetDefault("database.max_open_conns", 25)
	v.SetDefault("database.max_idle_conns", 5)
	v.SetDefault("database.conn_max_lifetime", "5m")

	// Kafka defaults
	v.SetDefault("kafka.bootstrap_servers", []string{"localhost:9092"})
	v.SetDefault("kafka.consumer_group", "datasync-cdc")
	v.SetDefault("kafka.auto_offset_reset", "earliest")
	v.SetDefault("kafka.max_poll_records", 500)
	v.SetDefault("kafka.session_timeout_ms", 30000)
	v.SetDefault("kafka.heartbeat_ms", 3000)
	v.SetDefault("kafka.client_id", "datasync-api")
	v.SetDefault("kafka.cdc_topic_prefix", "datasync.cdc.")

	// Debezium defaults
	v.SetDefault("debezium.connect_url", "http://localhost:8083")
	v.SetDefault("debezium.topic_prefix", "datasync")
	v.SetDefault("debezium.connector_prefix", "datasync-")
	v.SetDefault("debezium.snapshot_mode", "initial")
	v.SetDefault("debezium.poll_interval_ms", 1000)

	// Cache defaults
	v.SetDefault("cache.type", "memory")
	v.SetDefault("cache.dragonfly_url", "localhost:6379")
	v.SetDefault("cache.memory.max_size", 100000000)
	v.SetDefault("cache.memory.num_counters", 1000000)

	// Log defaults
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")
	v.SetDefault("log.output", "stdout")

	// Auth defaults
	v.SetDefault("auth.secret_key", "change-me-in-production")
	v.SetDefault("auth.access_token_expiry", "15m")
	v.SetDefault("auth.refresh_token_expiry", "168h")

	// Encryption defaults
	v.SetDefault("encryption.key", "32-byte-encryption-key-here!!")

	// CDC defaults
	v.SetDefault("cdc.batch_size", 1000)
	v.SetDefault("cdc.flush_interval", "1s")
	v.SetDefault("cdc.workers", 4)
	v.SetDefault("cdc.max_retries", 3)
	v.SetDefault("cdc.retry_delay", "5s")
	v.SetDefault("cdc.retry_backoff_multiplier", 2.0)
	v.SetDefault("cdc.health_check_interval", "30s")
	v.SetDefault("cdc.metrics_interval", "60s")
	v.SetDefault("cdc.dlq_enabled", true)
	v.SetDefault("cdc.dlq_topic_suffix", ".dlq")
	v.SetDefault("cdc.dlq_alert_threshold", 100)

	// Initial load defaults
	v.SetDefault("initial_load.batch_size", 50000) // JDBC fetch size for fast initial load
	v.SetDefault("initial_load.workers", 2)
	v.SetDefault("initial_load.chunk_size", 100000)

	// Monitoring defaults
	v.SetDefault("monitoring.prometheus_enabled", true)
	v.SetDefault("monitoring.prometheus_path", "/metrics")
	v.SetDefault("monitoring.health_path", "/health")

	// Alerts defaults
	v.SetDefault("alerts.lag_threshold_ms", 5000)
	v.SetDefault("alerts.error_rate_threshold", 10)

	// CORS defaults - permissive for development, restrictive for production
	env := os.Getenv("ENV")
	if env == "production" || env == "prod" {
		// Production: no origins allowed by default - must be explicitly configured
		v.SetDefault("cors.allowed_origins", []string{})
		v.SetDefault("cors.allow_credentials", true)
	} else {
		// Development: allow localhost origins
		v.SetDefault("cors.allowed_origins", []string{
			"http://localhost:3000",
			"http://localhost:5173",
			"http://127.0.0.1:3000",
			"http://127.0.0.1:5173",
		})
		v.SetDefault("cors.allow_credentials", false)
	}

	// Rate limiting defaults
	v.SetDefault("rate_limit.enabled", true)
	v.SetDefault("rate_limit.auth_max", 5)              // 5 requests per minute for auth endpoints
	v.SetDefault("rate_limit.auth_expiration", "1m")    // 1 minute window
	v.SetDefault("rate_limit.api_max", 100)             // 100 requests per minute for API endpoints
	v.SetDefault("rate_limit.api_expiration", "1m")     // 1 minute window
	v.SetDefault("rate_limit.health_check_max", 0)      // No limit for health checks
	v.SetDefault("rate_limit.skip_failed_lookup", true) // Continue on failed IP lookup
}

// bindEnvVars binds specific environment variables.
func bindEnvVars(v *viper.Viper) {
	// Allow override via simple env vars
	v.BindEnv("database.dsn", "DATABASE_DSN")
	v.BindEnv("kafka.bootstrap_servers", "KAFKA_BOOTSTRAP_SERVERS")
	v.BindEnv("debezium.connect_url", "DEBEZIUM_CONNECT_URL")
	v.BindEnv("cache.dragonfly_url", "CACHE_DRAGONFLY_URL")
	v.BindEnv("auth.secret_key", "AUTH_SECRET_KEY")
	v.BindEnv("encryption.key", "ENCRYPTION_KEY")
	v.BindEnv("cors.allowed_origins", "CORS_ALLOWED_ORIGINS")

	// Alert notification settings
	v.BindEnv("alerts.email.smtp_username", "SMTP_USERNAME")
	v.BindEnv("alerts.email.smtp_password", "SMTP_PASSWORD")
	v.BindEnv("alerts.slack.webhook_url", "SLACK_WEBHOOK_URL")
}
