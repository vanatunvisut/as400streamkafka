// Package repository provides database connection and repository implementations.
package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/microsoft/go-mssqldb"
	"github.com/rs/zerolog"

	"github.com/datasync/pkg/config"
)

// DB wraps the database connection.
type DB struct {
	*sql.DB
	logger zerolog.Logger
}

// NewDB creates a new database connection.
func NewDB(cfg *config.DatabaseConfig, logger zerolog.Logger) (*DB, error) {
	var db *sql.DB
	var err error

	switch cfg.Driver {
	case "postgres":
		db, err = sql.Open("postgres", cfg.DSN)
		if err != nil {
			return nil, fmt.Errorf("failed to open postgres connection: %w", err)
		}
	case "sqlite":
		// SQLite support would go here
		return nil, fmt.Errorf("sqlite driver not yet implemented")
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info().
		Str("driver", cfg.Driver).
		Int("max_open_conns", cfg.MaxOpenConns).
		Msg("Database connection established")

	return &DB{
		DB:     db,
		logger: logger,
	}, nil
}

// Close closes the database connection.
func (db *DB) Close() error {
	return db.DB.Close()
}

// Health checks database health.
func (db *DB) Health() error {
	return db.DB.Ping()
}

// Logger returns the underlying logger.
func (db *DB) Logger() zerolog.Logger {
	return db.logger
}

// OpenDatabase opens a raw database connection for testing purposes.
// This is used by services to test target database connections.
func OpenDatabase(driverName, dsn string) (*sql.DB, error) {
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s connection: %w", driverName, err)
	}

	return db, nil
}
