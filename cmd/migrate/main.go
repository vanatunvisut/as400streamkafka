// Package main provides database migration CLI tool.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/datasync/internal/repository/migrations"
	"github.com/datasync/pkg/config"
	"github.com/datasync/pkg/logger"
)

func main() {
	// Parse command line arguments
	flag.Parse()
	args := flag.Args()

	if len(args) < 1 {
		printUsage()
		os.Exit(1)
	}

	command := args[0]

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log := logger.New(cfg.Log.Level, cfg.Log.Format)

	// Create migrator
	migrator, err := migrations.NewMigrator(cfg.Database.DSN, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create migrator")
	}
	defer migrator.Close()

	// Execute command
	switch command {
	case "up":
		if err := migrator.Up(); err != nil {
			log.Fatal().Err(err).Msg("Migration failed")
		}
		log.Info().Msg("Migrations applied successfully")

	case "down":
		steps := 1
		if len(args) > 1 {
			fmt.Sscanf(args[1], "%d", &steps)
		}
		if err := migrator.Down(steps); err != nil {
			log.Fatal().Err(err).Msg("Rollback failed")
		}
		log.Info().Int("steps", steps).Msg("Rollback completed")

	case "status":
		version, dirty, err := migrator.Status()
		if err != nil {
			log.Fatal().Err(err).Msg("Failed to get migration status")
		}
		fmt.Printf("Current version: %d\n", version)
		fmt.Printf("Dirty: %v\n", dirty)

	case "create":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Migration name required")
			os.Exit(1)
		}
		name := args[1]
		if err := migrator.Create(name); err != nil {
			log.Fatal().Err(err).Msg("Failed to create migration")
		}
		log.Info().Str("name", name).Msg("Migration files created")

	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: migrate <command> [args]")
	fmt.Println("")
	fmt.Println("Commands:")
	fmt.Println("  up              Apply all pending migrations")
	fmt.Println("  down [n]        Rollback last n migrations (default: 1)")
	fmt.Println("  status          Show current migration status")
	fmt.Println("  create <name>   Create new migration files")
}
