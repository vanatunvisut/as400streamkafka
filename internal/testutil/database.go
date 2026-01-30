// Package testutil provides test database utilities.
package testutil

import (
	"testing"

	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"
)

// SetupTestDB creates a test database for testing.
// Returns a *repository.DB that should be closed after the test.
//
// Note: This currently uses a real PostgreSQL connection. For true unit tests,
// consider using mocked repositories instead.
//
// Example:
//
//	func TestMyRepository(t *testing.T) {
//	    db := testutil.SetupTestDB(t)
//	    defer db.Close()
//
//	    repo := repository.NewUserRepository(db, testutil.NewTestLogger())
//	    // ... use repo in tests
//	}
func SetupTestDB(t *testing.T) *repository.DB {
	t.Helper()

	// For integration tests, we need a real PostgreSQL database
	// In CI/CD, this would be provided via docker-compose
	// For local testing, ensure PostgreSQL is running
	dbConfig := &config.DatabaseConfig{
		Driver:          "postgres",
		DSN:             "postgres://datasync:datasync@localhost:5432/datasync_test?sslmode=disable",
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: 300,
	}

	db, err := repository.NewDB(dbConfig, NewTestLogger())
	if err != nil {
		t.Skipf("Skipping test: database not available: %v", err)
		return nil
	}

	// Run migrations
	if err := runTestMigrations(db); err != nil {
		db.Close()
		t.Skipf("Skipping test: failed to run migrations: %v", err)
		return nil
	}

	return db
}

// runTestMigrations runs necessary database migrations for tests.
// This creates the 400Stream schema for testing.
func runTestMigrations(db *repository.DB) error {
	// Clean up existing test data (order matters due to foreign keys)
	_, _ = db.Exec("DROP TABLE IF EXISTS cdc_metrics CASCADE")
	_, _ = db.Exec("DROP TABLE IF EXISTS cdc_jobs CASCADE")
	_, _ = db.Exec("DROP TABLE IF EXISTS initial_load_jobs CASCADE")
	_, _ = db.Exec("DROP TABLE IF EXISTS streams CASCADE")
	_, _ = db.Exec("DROP TABLE IF EXISTS source_connections CASCADE")
	_, _ = db.Exec("DROP TABLE IF EXISTS audit_logs CASCADE")
	_, _ = db.Exec("DROP TABLE IF EXISTS alert_history CASCADE")
	_, _ = db.Exec("DROP TABLE IF EXISTS alert_rules CASCADE")
	_, _ = db.Exec("DROP TABLE IF EXISTS users CASCADE")

	// 400Stream schema - PostgreSQL-compatible
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			role VARCHAR(50) NOT NULL,
			is_active BOOLEAN NOT NULL DEFAULT true,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS source_connections (
			id UUID PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			host VARCHAR(255) NOT NULL,
			port INTEGER NOT NULL,
			library VARCHAR(255) NOT NULL,
			username VARCHAR(255) NOT NULL,
			password_encrypted TEXT NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'unknown',
			last_health_check TIMESTAMP,
			created_by UUID NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS streams (
			id UUID PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			source_connection_id UUID NOT NULL REFERENCES source_connections(id) ON DELETE CASCADE,
			source_table VARCHAR(100) NOT NULL,
			kafka_topic VARCHAR(255) NOT NULL,
			is_active BOOLEAN DEFAULT true,
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			UNIQUE(source_connection_id, source_table)
		)`,
		`CREATE TABLE IF NOT EXISTS initial_load_jobs (
			id UUID PRIMARY KEY,
			name VARCHAR(100),
			status VARCHAR(20) DEFAULT 'pending',
			source_connection_id UUID NOT NULL REFERENCES source_connections(id),
			stream_id UUID REFERENCES streams(id) ON DELETE SET NULL,
			config JSONB DEFAULT '{}',
			total_tables INTEGER DEFAULT 0,
			completed_tables INTEGER DEFAULT 0,
			total_rows BIGINT DEFAULT 0,
			processed_rows BIGINT DEFAULT 0,
			started_at TIMESTAMP,
			completed_at TIMESTAMP,
			error_message TEXT,
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS cdc_jobs (
			id UUID PRIMARY KEY,
			name VARCHAR(100),
			status VARCHAR(20) DEFAULT 'stopped',
			stream_id UUID REFERENCES streams(id) ON DELETE SET NULL,
			source_connection_id UUID REFERENCES source_connections(id),
			tables TEXT,
			snapshot_mode VARCHAR(50) DEFAULT 'initial',
			journal_name VARCHAR(100),
			journal_library VARCHAR(100),
			connector_name VARCHAR(255),
			last_journal_position TEXT,
			started_at TIMESTAMP,
			stopped_at TIMESTAMP,
			error_message TEXT,
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS cdc_metrics (
			id BIGSERIAL PRIMARY KEY,
			cdc_job_id UUID NOT NULL REFERENCES cdc_jobs(id) ON DELETE CASCADE,
			timestamp TIMESTAMP DEFAULT NOW(),
			lag_ms INTEGER DEFAULT 0,
			inserts_count INTEGER DEFAULT 0,
			updates_count INTEGER DEFAULT 0,
			deletes_count INTEGER DEFAULT 0,
			errors_count INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id BIGSERIAL PRIMARY KEY,
			user_id UUID REFERENCES users(id),
			action VARCHAR(50) NOT NULL,
			entity_type VARCHAR(50) NOT NULL,
			entity_id UUID,
			details JSONB,
			ip_address INET,
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS alert_rules (
			id UUID PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			rule_type VARCHAR(50) NOT NULL,
			condition JSONB NOT NULL,
			notification_channels JSONB DEFAULT '[]',
			is_active BOOLEAN DEFAULT true,
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS alert_history (
			id BIGSERIAL PRIMARY KEY,
			alert_rule_id UUID REFERENCES alert_rules(id) ON DELETE SET NULL,
			severity VARCHAR(20) NOT NULL,
			message TEXT NOT NULL,
			details JSONB,
			acknowledged BOOLEAN DEFAULT false,
			acknowledged_by UUID REFERENCES users(id),
			acknowledged_at TIMESTAMP,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			type VARCHAR(50),
			job_id UUID,
			job_name VARCHAR(100),
			current_value FLOAT,
			threshold_value FLOAT,
			snoozed_until TIMESTAMP
		)`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return err
		}
	}

	return nil
}

// CleanupTestDB cleans up test database data.
// Call this between tests if needed to reset state.
func CleanupTestDB(t *testing.T, db *repository.DB) {
	t.Helper()

	tables := []string{
		"streams",
		"source_connections",
		"users",
	}

	for _, table := range tables {
		_, err := db.Exec("DELETE FROM " + table)
		if err != nil {
			t.Logf("Warning: Failed to clean table %s: %v", table, err)
		}
	}
}
