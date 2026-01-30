// Package migrations provides database migration functionality.
package migrations

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/lib/pq"
	"github.com/rs/zerolog"
)

// Migrator handles database migrations.
type Migrator struct {
	db     *sql.DB
	logger zerolog.Logger
}

// NewMigrator creates a new migrator.
func NewMigrator(dsn string, logger zerolog.Logger) (*Migrator, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Ensure migrations table exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version BIGINT PRIMARY KEY,
			dirty BOOLEAN NOT NULL DEFAULT FALSE,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create migrations table: %w", err)
	}

	return &Migrator{
		db:     db,
		logger: logger.With().Str("component", "migrator").Logger(),
	}, nil
}

// Close closes the database connection.
func (m *Migrator) Close() error {
	return m.db.Close()
}

// Up applies all pending migrations.
func (m *Migrator) Up() error {
	// Get current version
	currentVersion, _, err := m.Status()
	if err != nil {
		return err
	}

	// Get migration files
	files, err := filepath.Glob("db/migrations/*.up.sql")
	if err != nil {
		return fmt.Errorf("failed to read migration files: %w", err)
	}

	for _, file := range files {
		var version int64
		_, filename := filepath.Split(file)
		fmt.Sscanf(filename, "%d_", &version)

		if version <= currentVersion {
			continue
		}

		m.logger.Info().Int64("version", version).Str("file", filename).Msg("Applying migration")

		// Read migration file
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration file: %w", err)
		}

		// Execute migration in transaction
		tx, err := m.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		// Mark as dirty
		_, err = tx.Exec("INSERT INTO schema_migrations (version, dirty) VALUES ($1, true) ON CONFLICT (version) DO UPDATE SET dirty = true", version)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to mark migration as dirty: %w", err)
		}

		// Execute migration
		_, err = tx.Exec(string(content))
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute migration %d: %w", version, err)
		}

		// Mark as clean
		_, err = tx.Exec("UPDATE schema_migrations SET dirty = false WHERE version = $1", version)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to mark migration as clean: %w", err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration: %w", err)
		}

		m.logger.Info().Int64("version", version).Msg("Migration applied successfully")
	}

	return nil
}

// Down rolls back the last n migrations.
func (m *Migrator) Down(steps int) error {
	currentVersion, _, err := m.Status()
	if err != nil {
		return err
	}

	if currentVersion == 0 {
		m.logger.Info().Msg("No migrations to rollback")
		return nil
	}

	for i := 0; i < steps; i++ {
		// Find the down migration file
		pattern := fmt.Sprintf("db/migrations/%d_*.down.sql", currentVersion)
		files, err := filepath.Glob(pattern)
		if err != nil || len(files) == 0 {
			return fmt.Errorf("down migration not found for version %d", currentVersion)
		}

		file := files[0]
		m.logger.Info().Int64("version", currentVersion).Msg("Rolling back migration")

		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration file: %w", err)
		}

		tx, err := m.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		_, err = tx.Exec(string(content))
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute rollback: %w", err)
		}

		_, err = tx.Exec("DELETE FROM schema_migrations WHERE version = $1", currentVersion)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to remove migration record: %w", err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit rollback: %w", err)
		}

		m.logger.Info().Int64("version", currentVersion).Msg("Migration rolled back")

		// Get previous version
		currentVersion, _, err = m.Status()
		if err != nil {
			return err
		}

		if currentVersion == 0 {
			break
		}
	}

	return nil
}

// Status returns the current migration status.
func (m *Migrator) Status() (version int64, dirty bool, err error) {
	row := m.db.QueryRow("SELECT COALESCE(MAX(version), 0), COALESCE(bool_or(dirty), false) FROM schema_migrations")
	err = row.Scan(&version, &dirty)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	return version, dirty, err
}

// Create creates new migration files.
func (m *Migrator) Create(name string) error {
	version := time.Now().Unix()

	upFile := fmt.Sprintf("db/migrations/%d_%s.up.sql", version, name)
	downFile := fmt.Sprintf("db/migrations/%d_%s.down.sql", version, name)

	// Create migrations directory if not exists
	if err := os.MkdirAll("db/migrations", 0755); err != nil {
		return fmt.Errorf("failed to create migrations directory: %w", err)
	}

	// Create up migration file
	if err := os.WriteFile(upFile, []byte("-- Add migration SQL here\n"), 0644); err != nil {
		return fmt.Errorf("failed to create up migration file: %w", err)
	}

	// Create down migration file
	if err := os.WriteFile(downFile, []byte("-- Add rollback SQL here\n"), 0644); err != nil {
		return fmt.Errorf("failed to create down migration file: %w", err)
	}

	m.logger.Info().
		Str("up", upFile).
		Str("down", downFile).
		Msg("Migration files created")

	return nil
}
