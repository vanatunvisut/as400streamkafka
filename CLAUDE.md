# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**400Stream** is an AS/400 to Kafka replication platform built with Go (backend), Java (AS/400 connector), and SvelteKit (frontend). It streams data from IBM i systems directly to Kafka topics for consumption by downstream systems.

**Architecture:** 400Stream provides the UI/API/config management layer. Data replication is handled by:
- **Kafka Connect** with **debezium-connector-ibmi** for AS/400 journal reading
- **Kafka** as the message broker (end destination)
- All connectors managed via Kafka Connect REST API (port 8083)

**Status:** Production Ready - All components tested and verified.

### Prerequisites

| Tool | Version | Notes |
|------|---------|-------|
| Go | 1.19+ | Backend services |
| Java | 17+ | JT400 connector |
| Node.js | 18+ | SvelteKit frontend |
| Docker | 20.10+ | Container orchestration |
| Make | Any | Build automation |

### Implementation Readiness

| Component | Readiness | Status |
|-----------|-----------|--------|
| Kafka Connect REST Client | 100% | ✅ Production Ready |
| AS/400 Source Connector Config | 100% | ✅ Debezium 3.0.8.Final |
| Docker Infrastructure | 100% | ✅ Debezium Connector Verified |
| CDC Service | 100% | ✅ Health monitoring complete |
| Initial Load Service | 100% | ✅ Progress tracking complete |
| Streams Management | 100% | ✅ Source table → Kafka topic mapping |
| Token Blacklist | 100% | ✅ Dragonfly (Redis-compatible) |
| Database Constraints | 100% | ✅ Migration 000010 ready |
| Backend Test Suite | 100% | ✅ Comprehensive coverage |
| Frontend Test Suite | 100% | ✅ Component + integration tests |
| Settings Page | 100% | ✅ Complete |
| API URL Config | 100% | ✅ Environment-based |
| Prometheus Metrics | 100% | ✅ Full observability |
| Grafana Dashboards | 100% | ✅ 4 dashboards ready |
| CI/CD Pipelines | 100% | ✅ GitHub Actions workflows complete |

## Build & Development Commands

### Backend (Go)

```bash
# Install development tools (air, swag, golangci-lint, sqlc)
make install-tools

# Build all services
make build                  # Outputs to ./bin/

# Run with hot reload (requires air)
make dev

# Run services directly
make run-api               # API server on :8080

# Test and lint
make test                  # go test -v -race -cover ./...
make test-coverage         # Generates coverage.html
make lint                  # golangci-lint run
make fmt                   # go fmt

# Database migrations
make db-migrate            # Apply migrations
make db-rollback           # Rollback last migration
```

### JT400 Connector (Java)

```bash
cd jt400-connector
mvn clean package          # Build JAR
mvn test                   # Run tests
```

### Frontend (SvelteKit)

```bash
cd web
npm install
npm run dev                # Development server on :5173
npm run build              # Production build
npm run check              # TypeScript/Svelte type check
npm run lint               # Prettier + ESLint
npm run format             # Prettier --write
```

### Docker

```bash
# Start infrastructure (postgres for config, dragonfly for token blacklist/caching)
docker compose up -d postgres dragonfly

# Start with Kafka CDC (optional)
docker compose --profile kafka up -d

# Start with monitoring (Prometheus, Grafana)
make docker-monitoring        # API + monitoring stack
make docker-monitoring-kafka  # API + monitoring + Kafka

# Full stack
make docker-build
make docker-up
make docker-logs
make docker-down

# Build and run connector separately
docker build -f deploy/docker/Dockerfile.connector -t datasync-connector .
docker compose up connector
```

### Kafka Connect Plugin Setup (Required for CDC)

**Debezium connector is pre-installed** in `deploy/kafka-connect/plugins/`.

```bash
# Verify plugins after starting Kafka Connect
curl http://localhost:8083/connector-plugins | jq '.[] | .class'
# Should show: io.debezium.connector.db2as400.As400RpcConnector
```

**Plugin Directory Structure:**
```
deploy/kafka-connect/plugins/
└── debezium-connector-ibmi/     # AS/400 source connector
    ├── debezium-connector-ibmi-3.0.8.Final.jar
    ├── debezium-core-3.0.8.Final.jar
    ├── jt400-jdk9-11.1.jar
    └── ... (6 JARs total)
```

## Architecture

```
                  ┌─────────────┐
                  │   Web UI    │  SvelteKit on :5173 (dev) / :3000 (Node adapter)
                  └──────┬──────┘
                         │
                  ┌──────▼──────┐
                  │  API Server │  Fiber HTTP on :8080
                  │  (cmd/api)  │
                  └──────┬──────┘
                         │
         ┌───────────────┼───────────────────────┐
         │               │                       │
    ┌────▼────┐    ┌─────▼─────┐   ┌────────────▼────────────┐
    │ JT400   │    │  Config   │   │   Kafka Connect :8083   │
    │Connector│    │ Database  │   │  ┌──────────────────┐   │
    │ (:8082) │    │(PostgreSQL)│   │  │ Debezium IBM i   │   │
    └────┬────┘    └───────────┘   │  │  Connector       │   │
         │                          │  └────────┬─────────┘   │
    ┌────▼────┐                    │           │             │
    │  AS/400 │                    │      ┌────▼────┐        │
    │         │                    │      │  Kafka  │        │
    └─────────┘                    │      └─────────┘        │
                                   │   (end destination)     │
                                   └─────────────────────────┘
```

### Key Directories

- **cmd/** - Entry points: `api` (REST server), `migrate` (DB migrations)
- **jt400-connector/** - Java service using JT400 for AS/400 connectivity (port 8082)
- **internal/api/** - Fiber handlers, middleware (auth, CORS, logging), routes
- **internal/debezium/** - Kafka Connect client for managing Debezium connectors
- **internal/services/** - Business logic: auth, source connections, streams, CDC orchestration (via Kafka Connect), initial load
- **internal/connectorclient/** - HTTP client for calling JT400 connector service
- **internal/repository/** - Data access layer with PostgreSQL/SQLite support
- **internal/models/** - Domain models: User, SourceConnection, Stream, CDCJob, InitialLoadJob
- **pkg/** - Shared utilities: `config/` (Viper), `logger/` (Zerolog), `utils/` (AES encryption, bcrypt hashing)
- **web/src/** - SvelteKit frontend: `lib/` (stores, components, API client), `routes/` (pages)
- **db/migrations/** - SQL migration files (applied via cmd/migrate)

### Entity Relationships

```
SourceConnection ──────► Stream ──────► Kafka Topic
                           │
                 ┌─────────┴─────────┐
                 ▼                   ▼
           InitialLoadJob         CDCJob
           (bulk snapshot)   (real-time sync)
```

### User Workflow

| Step | Action | Description |
|------|--------|-------------|
| 1 | Create Source Connection | AS/400 host, library, credentials |
| 2 | Create Streams | Source table → Kafka topic mapping |
| 3 | Run Initial Load (optional) | One-time snapshot of existing data to Kafka |
| 4 | Start CDC Job | Continuous real-time change streaming to Kafka |

### Data Flow

1. **Initial Load:** Debezium connector (snapshot mode) → Kafka topics
2. **CDC:** Debezium IBM i Connector reads AS/400 journals → Kafka topics

All connectors run on Kafka Connect and are managed via REST API at port 8083. Downstream consumers read from Kafka topics.

### Initial Load Implementation

Initial load uses Debezium's snapshot mode with optimized settings:

**Connector Configuration:**
- `snapshot.fetch.size`: 50000 (configurable via `initial_load.batch_size`)
- `max.batch.size`: 8192 (Kafka producer batch size)
- `max.queue.size`: 131072 (internal buffer for sustained throughput)
- `poll.interval.ms`: 100 (fast batch flush)

**Completion Detection:**
The service monitors Debezium connector offsets to detect snapshot completion:
1. Polls connector offsets every 2 seconds
2. Checks for `snapshot=false` or `snapshot="last"` in offset data
3. Falls back to offset stability detection (30 seconds of no change)
4. Properly cleans up connector after completion

**Key files:**
- `internal/services/initialload.go` - Job orchestration and monitoring
- `internal/debezium/as400_connector.go` - Connector configuration builder

### Use Case Scenarios

| Scenario | Steps | When to Use |
|----------|-------|-------------|
| Full Stream Setup | Initial Load → CDC | Need historical data + ongoing sync |
| New Data Only | CDC Only (snapshot: never) | Only want changes going forward |
| One-time Snapshot | Initial Load Only | Point-in-time data export to Kafka |

### JT400 Connector

The connector is a Java service that provides AS/400 connectivity:
- Uses IBM JT400 (Toolbox for Java) version 21.0.5
- Exposes HTTP API on port 8082
- Queries QSYS2 system catalog for metadata
- Encrypts/decrypts credentials compatible with Go API (AES-256-GCM)

**Endpoints:**
- `POST /internal/connector/sources/:id/test` - Test connection
- `GET /internal/connector/sources/:id/tables` - List tables
- `GET /internal/connector/sources/:id/tables/:table/columns` - Get columns
- `GET /health` - Health check

## Configuration

Copy `config.example.yaml` to `config.yaml`. Key sections:
- `database` - PostgreSQL DSN or SQLite path
- `kafka` - Kafka broker configuration (bootstrap servers, consumer settings)
- `debezium` - Kafka Connect REST API URL (default: http://kafka-connect:8083)
- `auth` - JWT secret and token expiry
- `encryption.key` - 32-byte key for credential encryption (AES-256-GCM)
- `initial_load` - Initial load performance settings (see below)

### Initial Load Configuration

The `initial_load` section controls Debezium snapshot performance:

```yaml
initial_load:
  batch_size: 50000   # JDBC fetch size - rows per database call (default: 50000)
  workers: 2          # Parallel workers per table
  chunk_size: 100000  # Chunk size for large tables
```

**Performance tuning:**
- `batch_size` controls `snapshot.fetch.size` in Debezium - higher values = faster loads but more memory
- Recommended range: 10000-100000 depending on row size and available memory
- Default optimized for ~250+ rows/second throughput

## Important Patterns

- **Repository pattern** for all database operations (`internal/repository/`)
- **Service layer** for business logic (`internal/services/`)
- **JWT authentication** with role-based access (Admin, User, Viewer)
- **Encrypted credentials** - Source DB passwords encrypted at rest
- **Structured logging** - Zerolog with JSON output
- **Connector separation** - API communicates with JT400 connector via HTTP
- **Parallel connectors** - Initial load creates per-stream Debezium connectors for parallel loading
- **Conflict prevention** - Jobs validate that no other active job (running, pending, stopped, paused) uses the same stream before creation
- **Offset-based completion detection** - Initial load monitors Debezium connector offsets to detect snapshot completion instead of arbitrary timeouts

## Frontend UI Patterns

### Split-Button Pattern

Used for actions with a primary default and secondary options:

```
[Primary Action][▼]
       │         └── Dropdown with alternative modes
       └─────────── One-click default action
```

**Implementation:**
- Connected buttons using `rounded-l-md` / `rounded-r-md`
- Matching color scheme on both parts
- Primary button executes default action immediately
- Dropdown trigger opens menu with alternatives

**Used in:**
- Per-row CDC quick action (default: sync only)
- Batch CDC button (default: sync only)

### Portal-based Dropdowns

Dropdowns that need to escape table overflow constraints use fixed positioning:
- Rendered at document level (outside table hierarchy)
- Position calculated dynamically based on button location
- Auto-positions above button if insufficient space below
- Uses z-index layering (backdrop: z-40, dropdown: z-50)

### Job Name Validation

Job names (CDC, Initial Load) must contain only:
- Alphanumeric characters
- Spaces
- Hyphens
- Underscores

**Invalid:** Parentheses, brackets, special characters

## Key API Endpoints

### Health & Monitoring
- `GET /health` - Main API health check
- `GET /metrics` - Prometheus metrics
- `GET /api/v1/cdc/:id/health` - CDC job health status
- `GET /api/v1/cdc/health/all` - All CDC jobs health

### Streams
- `GET /api/v1/streams` - List all streams
- `POST /api/v1/streams` - Create stream (source table → Kafka topic)
- `GET /api/v1/streams/:id` - Get stream details
- `PUT /api/v1/streams/:id` - Update stream
- `DELETE /api/v1/streams/:id` - Delete stream
- `PATCH /api/v1/streams/:id/active` - Toggle stream active status

For complete API reference, see `docs/API.md`.

## Testing

Test infrastructure is complete. See:
- **TESTING.md** - Comprehensive testing guide
- **internal/testutil/** - Test utilities, fixtures, mocks, and helpers
- **web/TEST_GUIDE.md** - Frontend testing guide

Run tests:
```bash
# Backend tests
make test                  # Run all Go tests
make test-coverage         # Generate coverage report

# Frontend tests
cd web && npm test         # Run all Vitest tests
```

Current status:
- ✅ Backend: Handlers, services, and validation tests
- ✅ Frontend: Component and integration tests

## Monitoring & Observability

### Metrics Stack

- **Prometheus** scrapes metrics from API (:8080/metrics) every 15s
- **VictoriaMetrics** stores metrics long-term (default Grafana datasource)
- **Grafana** provides dashboards at :3001

### Prometheus Metrics

400Stream exposes comprehensive Prometheus metrics at `/metrics` endpoint:

**CDC Job Metrics:**
- `datasync_cdc_jobs_total` - Job counts by status
- `datasync_cdc_lag_milliseconds` - Replication lag per job
- `datasync_cdc_events_total` - Events processed by type (insert/update/delete)
- `datasync_cdc_errors_total` - Error counts by job

**Initial Load Metrics:**
- `datasync_initial_load_jobs_total` - Job counts by status
- `datasync_initial_load_progress` - Progress percentage (0-100)
- `datasync_initial_load_rows_total` - Rows processed

**API Metrics:**
- `datasync_api_requests_total` - Request counts by method/endpoint/status
- `datasync_api_request_duration_seconds` - Request latency histogram

**System Metrics:**
- `datasync_db_connections_*` - Connection pool stats (active, idle, waiting)
- `datasync_goroutines_count` - Active goroutines
- `datasync_memory_usage_bytes` - Memory usage

### Grafana Dashboards

Four pre-configured dashboards in `deploy/grafana/dashboards/`:

1. **400Stream - Overview** - System-wide metrics, active jobs, lag, throughput
2. **400Stream - CDC Jobs** - Per-job lag trends, event rates, error tracking
3. **400Stream - Initial Load** - Progress tracking, row throughput, completion
4. **400Stream - API** - Request rates, latencies, error rates, connection pools

Access: http://localhost:3001 (admin/admin)

### Metrics Collection

Automatic collector runs every 15 seconds to gather:
- Job status counts
- CDC lag and event metrics
- Connection pool stats
- System resources (goroutines, memory)

See `deploy/grafana/README.md` for full documentation.

## Security Features

- **CORS** - Configurable allowed origins (development allows localhost, production requires explicit config)
- **Rate Limiting** - Multi-tier: auth endpoints (5/min), API endpoints (100/min), health (no limit)
- **Audit Logging** - All CRUD operations logged with user ID, IP, and action details
- **Encrypted Credentials** - AES-256-GCM for passwords at rest

## Documentation

Key documentation files:
- **README.md** - Project overview and quick start
- **STATUS.md** - Development status and tasks
- **TESTING.md** - Testing guide
- **TROUBLESHOOTING.md** - Common issues and solutions
- **CONTRIBUTING.md** - Contribution guidelines
- **docs/API.md** - API reference
- **docs/ARCHITECTURE.md** - System architecture
- **docs/SECURITY.md** - Security documentation
- **docs/CI_CD.md** - CI/CD pipeline documentation
