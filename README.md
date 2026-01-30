# 400Stream

**AS/400 to Kafka Replication Platform**

[![CI](https://github.com/your-org/400stream/workflows/CI/badge.svg)](https://github.com/your-org/400stream/actions/workflows/ci.yml)
[![Build](https://github.com/your-org/400stream/workflows/Build%20and%20Push%20Docker%20Images/badge.svg)](https://github.com/your-org/400stream/actions/workflows/build.yml)
[![Release](https://github.com/your-org/400stream/workflows/Release/badge.svg)](https://github.com/your-org/400stream/actions/workflows/release.yml)
[![codecov](https://codecov.io/gh/your-org/400stream/branch/main/graph/badge.svg)](https://codecov.io/gh/your-org/400stream)
[![Go Report Card](https://goreportcard.com/badge/github.com/your-org/400stream)](https://goreportcard.com/report/github.com/your-org/400stream)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

400Stream streams data from AS/400 (IBM i / DB2 for i) directly to Apache Kafka. It supports both Initial Data Load (snapshot) and Real-time CDC (Change Data Capture) using AS/400 journals.

> **Status:** Production Ready - All components tested and verified.

## Features

- **Connection Management** - Manage AS/400 source connections with encrypted credentials (AES-256-GCM)
- **Streams** - Configure source table to Kafka topic mappings
- **Initial Data Load** - Snapshot existing data from AS/400 tables to Kafka topics
- **CDC (Change Data Capture)** - Real-time change streaming via AS/400 Journal entries
- **Web Dashboard** - Monitor and manage the system through a modern Web UI
- **Alerting** - Notifications via Email/Slack when issues occur
- **Audit Logging** - Complete activity logging for compliance

## How It Works

### Entity Relationships

```
┌─────────────────────┐
│  SourceConnection   │
│  (AS/400 Database)  │
└─────────┬───────────┘
          │
          ▼
   ┌──────────────┐
   │    Stream    │ ← Source Table → Kafka Topic
   └──────┬───────┘
          │
    ┌─────┴─────┐
    ▼           ▼
┌────────┐  ┌────────┐
│Initial │  │  CDC   │
│  Load  │  │  Job   │
└────────┘  └────────┘
```

### Step-by-Step Workflow

| Step | Action | Description |
|------|--------|-------------|
| **1** | Create Source Connection | Connect to AS/400 (host, library, credentials) |
| **2** | Create Streams | Define source table → Kafka topic mappings |
| **3** | Run Initial Load (optional) | Snapshot existing data to Kafka |
| **4** | Start CDC Job | Stream real-time changes to Kafka |

### Typical Use Cases

| Scenario | Steps | Description |
|----------|-------|-------------|
| **Full Stream Setup** | Initial Load → CDC | Snapshot history, then stream changes |
| **New Data Only** | CDC Only | Only stream new changes going forward |
| **Point-in-time Snapshot** | Initial Load Only | One-time data export to Kafka |

## Architecture

```
┌─────────────┐     ┌──────────────────┐     ┌─────────────────────┐
│   AS/400    │────▶│ Debezium IBM i   │────▶│       Kafka         │
│   (Source)  │     │   Connector      │     │   (End Destination) │
└─────────────┘     └──────────────────┘     └─────────────────────┘
                             │                         │
                             └─────────────────────────┘
                                  Kafka Connect :8083
                                          ▲
                                          │
                                  ┌───────┴────────┐
                                  │ 400Stream API  │
                                  │  (Go + Fiber)  │
                                  └───────┬────────┘
                                          │
                                  ┌───────▼────────┐
                                  │    Web UI      │
                                  │  (SvelteKit)   │
                                  └────────────────┘
```

Downstream consumers read directly from Kafka topics for further processing.

## Tech Stack

| Component | Technology |
|-----------|------------|
| Backend | Go 1.19+ (Fiber v2) |
| Frontend | SvelteKit 2 + TailwindCSS |
| Database | PostgreSQL 16 / SQLite |
| Message Queue | Apache Kafka (Confluent) |
| CDC Platform | Kafka Connect + Debezium IBM i Connector |
| Cache | Dragonfly / Ristretto |
| Monitoring | VictoriaMetrics + Grafana |
| Logging | Zerolog (structured JSON logging) |
| Auth | JWT with role-based access control |

## Prerequisites

- Go 1.19+
- Node.js 20+
- Docker & Docker Compose
- AS/400 ODBC Driver (iSeries Access ODBC Driver for AS/400 connectivity)

## Quick Start

### 1. Clone the repository

```bash
git clone https://github.com/your-org/400stream.git
cd 400stream
```

### 2. Start infrastructure services

```bash
docker compose up -d postgres dragonfly
```

### 3. Run database migrations

```bash
make db-migrate
```

### 4. Start the API server

```bash
make run-api
```

### 5. Start the frontend (in another terminal)

```bash
make web-install
make web-dev
```

### 6. Open the dashboard

Navigate to `http://localhost:5173`

Default credentials (development):
- Email: `admin@400stream.local`
- Password: `admin123`

## Project Structure

```
400stream/
├── cmd/                    # Application entry points
│   ├── api/               # API server (Fiber HTTP server)
│   └── migrate/           # Database migration runner
├── jt400-connector/       # Java AS/400 connector service
├── internal/              # Private application code
│   ├── api/               # API layer
│   │   ├── handlers/      # HTTP handlers
│   │   ├── middleware/    # Custom middleware (auth, logging)
│   │   └── routes/        # Route definitions
│   ├── debezium/          # Kafka Connect client
│   ├── services/          # Business logic (streams, CDC, initial load)
│   └── models/            # Data models (User, SourceConnection, Stream, Job)
├── pkg/                   # Shared packages
│   ├── config/            # Configuration management (Viper)
│   ├── logger/            # Structured logging (Zerolog)
│   └── utils/             # Utilities (encryption, hashing)
├── db/                    # Database files
│   ├── migrations/        # SQL migration files
│   └── init.sql           # Initial database setup
├── web/                   # SvelteKit frontend
│   └── src/
│       ├── lib/           # Stores, utils, components
│       └── routes/        # Page components
├── docs/                  # Documentation
│   ├── ARCHITECTURE.md    # System architecture
│   └── API.md             # API documentation
├── CLAUDE.md              # AI assistant context
├── TROUBLESHOOTING.md     # Problem-solving guide
├── config.example.yaml    # Example configuration
├── docker-compose.yml     # Docker Compose (services + monitoring)
└── Makefile               # Build automation
```

## Configuration

Copy the example configuration:

```bash
cp config.example.yaml config.yaml
```

Edit `config.yaml` with your settings:

```yaml
server:
  port: 8080
  host: "0.0.0.0"

database:
  driver: "postgres"  # or "sqlite"
  dsn: "postgres://user:pass@localhost:5432/datasync?sslmode=disable"

kafka:
  bootstrap_servers: "localhost:9092"

log:
  level: "info"
  format: "json"
```

## Development

### Run with hot reload

```bash
make install-tools  # Install air (hot reload)
make dev
```

### Run tests

```bash
make test
make test-coverage
```

### Generate Swagger docs

```bash
make swagger
```

### Format and lint

```bash
make fmt
make lint
```

## Docker Deployment

### Build images

```bash
make docker-build
```

### Run all services

```bash
docker compose up -d
```

### View logs

```bash
make docker-logs
```

## Documentation

- **[Architecture](docs/ARCHITECTURE.md)** - System architecture and components
- **[API Documentation](docs/API.md)** - Detailed API reference
- **[Security](docs/SECURITY.md)** - Security features and best practices
- **[CI/CD Documentation](docs/CI_CD.md)** - CI/CD pipelines and release process
- **[Testing](TESTING.md)** - Testing guide and infrastructure
- **[Contributing Guide](CONTRIBUTING.md)** - How to contribute to the project
- **[Troubleshooting](TROUBLESHOOTING.md)** - Common issues and solutions

Swagger UI is available at `http://localhost:8080/swagger/`

## Development Status

This project is **Production Ready**. All core features have been implemented and tested.

### Features Complete
- [x] Connection Management - AS/400 source connections with encrypted credentials
- [x] Streams - Source table to Kafka topic mapping
- [x] Initial Data Load - Data snapshot via Debezium snapshot mode to Kafka
- [x] CDC (Change Data Capture) - Real-time change streaming via AS/400 journals to Kafka
- [x] Health Monitoring - Automatic connector health checks with auto-restart
- [x] Progress Tracking - Real-time progress for initial loads and CDC jobs
- [x] Alert Notifications - Email and Slack notifications for job status
- [x] Prometheus Metrics - Full observability with Grafana dashboards
- [x] Token Blacklist - Secure logout via Redis-based token invalidation
- [x] Security Hardening - CORS, rate limiting, audit logging, input validation
- [x] Test Suite - Backend (75+ tests) and Frontend (120+ tests)
- [x] CI/CD Pipelines - GitHub Actions for build, test, and release
- [x] Docker Production Config - Multi-stage builds with resource limits

## Services

400Stream consists of multiple services:

| Service | Port | Description |
|---------|------|-------------|
| API | 8080 | REST API server |
| JT400 Connector | 8082 | Java AS/400 metadata service |
| Web | 3000 | SvelteKit frontend |
| PostgreSQL | 5432 | Configuration database |
| Kafka | 9092 | Message broker (destination) |
| Kafka Connect | 8083 | Debezium CDC connectors |
| Dragonfly | 6379 | In-memory cache |
| VictoriaMetrics | 8428 | Metrics storage (optional) |
| Grafana | 3001 | Monitoring dashboard (optional) |

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
