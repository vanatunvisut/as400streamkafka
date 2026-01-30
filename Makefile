.PHONY: all build run test clean dev docker help

# Variables
APP_NAME := datasync
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -s -w"

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod

# Directories
CMD_DIR := ./cmd
BIN_DIR := ./bin
INTERNAL_DIR := ./internal

# Default target
all: build

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## build: Build all binaries
build: build-api

## build-api: Build API server
build-api:
	@echo "Building API server..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/api $(CMD_DIR)/api

## run-api: Run API server
run-api:
	@$(GOCMD) run $(CMD_DIR)/api/main.go

## dev: Run API server with hot reload (requires air)
dev:
	@air -c .air.toml

## test: Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v -race -cover ./...

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## lint: Run linter
lint:
	@golangci-lint run ./...

## fmt: Format code
fmt:
	@$(GOCMD) fmt ./...

## tidy: Tidy dependencies
tidy:
	$(GOMOD) tidy

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@rm -f coverage.out coverage.html

## docker-build: Build Docker images
docker-build:
	@docker compose build

## docker-up: Start all services
docker-up:
	@docker compose up -d

## docker-down: Stop all services
docker-down:
	@docker compose down

## docker-logs: View logs
docker-logs:
	@docker compose logs -f

## docker-monitoring: Start with monitoring stack (Prometheus, Grafana)
docker-monitoring:
	@echo "Starting DataSync with monitoring stack..."
	@docker compose --profile monitoring up -d
	@echo ""
	@echo "Monitoring services started:"
	@echo "  - Grafana:      http://localhost:3001 (admin/admin)"
	@echo "  - Prometheus:   http://localhost:9090"
	@echo "  - VictoriaMetrics: http://localhost:8428"
	@echo "  - API Metrics:  http://localhost:8080/metrics"
	@echo ""
	@echo "Dashboards:"
	@echo "  - Overview:     http://localhost:3001/d/datasync-overview"
	@echo "  - CDC Jobs:     http://localhost:3001/d/datasync-cdc"
	@echo "  - Initial Load: http://localhost:3001/d/datasync-initial-load"
	@echo "  - API:          http://localhost:3001/d/datasync-api"

## docker-monitoring-kafka: Start with monitoring and Kafka CDC
docker-monitoring-kafka:
	@echo "Starting DataSync with monitoring and Kafka..."
	@docker compose --profile monitoring --profile kafka up -d
	@echo ""
	@echo "All services started. See docker-monitoring for URLs."

## db-migrate: Run database migrations
db-migrate:
	@$(GOCMD) run $(CMD_DIR)/migrate/main.go up

## db-rollback: Rollback last migration
db-rollback:
	@$(GOCMD) run $(CMD_DIR)/migrate/main.go down

## swagger: Generate Swagger documentation
swagger:
	@swag init -g $(CMD_DIR)/api/main.go -o ./docs/swagger

## web-install: Install frontend dependencies
web-install:
	@cd web && npm install

## web-dev: Run frontend development server
web-dev:
	@cd web && npm run dev

## web-build: Build frontend for production
web-build:
	@cd web && npm run build

## connector-build: Build JT400 connector
connector-build:
	@echo "Building JT400 connector..."
	@cd jt400-connector && mvn clean package -DskipTests

## connector-run: Run JT400 connector (requires DATABASE_DSN and ENCRYPTION_KEY env vars)
connector-run:
	@echo "Starting JT400 connector..."
	@echo "Make sure DATABASE_DSN and ENCRYPTION_KEY are set"
	@cd jt400-connector && \
		export DATABASE_DSN="$${DATABASE_DSN:-jdbc:postgresql://localhost:5432/datasync?user=datasync&password=datasync}" && \
		export ENCRYPTION_KEY="$${ENCRYPTION_KEY:-0123456789abcdef0123456789abcdef}" && \
		export CONNECTOR_PORT="$${CONNECTOR_PORT:-8082}" && \
		java -jar target/jt400-connector-1.0.0.jar

## install-tools: Install development tools
install-tools:
	@echo "Installing development tools..."
	$(GOCMD) install github.com/cosmtrek/air@latest
	$(GOCMD) install github.com/swaggo/swag/cmd/swag@latest
	$(GOCMD) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GOCMD) install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

## docker-prod-build: Build production Docker images
docker-prod-build:
	@echo "Building production Docker images..."
	@docker compose -f docker-compose.prod.yml build

## docker-prod-up: Start production stack
docker-prod-up:
	@echo "Starting production stack..."
	@docker compose -f docker-compose.prod.yml up -d
	@echo ""
	@echo "Production services started. Access via:"
	@echo "  - Web UI:    https://$${DOMAIN:-localhost}"
	@echo "  - API:       https://$${DOMAIN:-localhost}/api"
	@echo "  - Grafana:   https://$${DOMAIN:-localhost}/monitoring"
	@echo ""
	@echo "Check logs with: make docker-prod-logs"

## docker-prod-down: Stop production stack
docker-prod-down:
	@echo "Stopping production stack..."
	@docker compose -f docker-compose.prod.yml down

## docker-prod-logs: View production logs
docker-prod-logs:
	@docker compose -f docker-compose.prod.yml logs -f

## docker-prod-restart: Restart production stack
docker-prod-restart:
	@echo "Restarting production stack..."
	@docker compose -f docker-compose.prod.yml restart

## docker-prod-ps: Show production service status
docker-prod-ps:
	@docker compose -f docker-compose.prod.yml ps

## docker-prod-pull: Pull latest production images
docker-prod-pull:
	@echo "Pulling latest images..."
	@docker compose -f docker-compose.prod.yml pull

## docker-prod-clean: Stop and remove production containers, networks, volumes
docker-prod-clean:
	@echo "WARNING: This will remove all production data!"
	@echo "Press Ctrl+C to cancel, or wait 5 seconds to continue..."
	@sleep 5
	@docker compose -f docker-compose.prod.yml down -v
	@echo "Production environment cleaned."

## docker-backup-db: Backup production database
docker-backup-db:
	@echo "Backing up production database..."
	@mkdir -p ./backups
	@docker compose -f docker-compose.prod.yml exec -T postgres pg_dump -U datasync datasync | gzip > ./backups/datasync-$$(date +%Y%m%d-%H%M%S).sql.gz
	@echo "Backup saved to ./backups/"

## docker-restore-db: Restore production database from backup
docker-restore-db:
	@echo "Available backups:"
	@ls -lh ./backups/*.sql.gz 2>/dev/null || echo "No backups found"
	@echo ""
	@echo "Usage: BACKUP_FILE=./backups/datasync-YYYYMMDD-HHMMSS.sql.gz make docker-restore-db"
	@if [ -n "$(BACKUP_FILE)" ]; then \
		echo "Restoring from $(BACKUP_FILE)..."; \
		gunzip -c $(BACKUP_FILE) | docker compose -f docker-compose.prod.yml exec -T postgres psql -U datasync datasync; \
		echo "Database restored successfully."; \
	fi
