# 400Stream Architecture

## Overview

400Stream is a platform for replicating data from AS/400 (IBM i) to Kafka. It supports both Initial Data Load and Real-time CDC (Change Data Capture).

## System Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              400Stream Platform                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────┐     ┌─────────────────────────────────────────────────┐   │
│  │   AS/400    │     │                  Backend Services                │   │
│  │   (Source)  │     │                                                  │   │
│  │             │◀───▶│  ┌───────────┐      ┌───────────────────────┐   │   │
│  │  ┌───────┐  │     │  │   JT400   │      │      API Service      │   │   │
│  │  │ DB2/i │  │     │  │ Connector │◀────▶│        (Go)           │   │   │
│  │  └───────┘  │     │  │  (Java)   │      │  ┌─────────────────┐  │   │   │
│  └─────────────┘     │  └───────────┘      │  │   CDC Service   │  │   │   │
│                      │                      │  │ Initial Load Svc│  │   │   │
│  ┌─────────────┐     │                      │  └─────────────────┘  │   │   │
│  │   Web UI    │◀───▶│                      └───────────┬───────────┘   │   │
│  │  (Svelte)   │     │                                  │               │   │
│  └─────────────┘     │        ┌─────────────────────────┼───────────┐   │   │
│                      │        │                         ▼           │   │   │
│                      │        │  ┌───────────┐  ┌───────────────┐   │   │   │
│                      │        │  │  Config   │  │ Kafka Connect │   │   │   │
│                      │        │  │    DB     │  │  (Debezium +  │   │   │   │
│                      │        │  │(PostgreSQL)│  │  JDBC Sink)  │───┼───┼──▶ Target DB
│                      │        │  └───────────┘  └───────────────┘   │   │   │
│                      │        │                         │           │   │   │
│                      │        │                    ┌────▼────┐      │   │   │
│                      │        │                    │  Kafka  │      │   │   │
│                      │        │                    └─────────┘      │   │   │
│                      │        └─────────────────────────────────────┘   │   │
│                      └─────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Components

### 1. API Server (Go + Fiber)
- RESTful API for all operations
- JWT authentication
- CDC orchestration (manages Kafka Connect connectors)
- Initial Load management
- Health monitoring for CDC jobs
- Port: 8080

### 2. JT400 Connector (Java + Javalin)
- Uses IBM JT400 (Toolbox for Java) version 21.0.5
- Native JDBC connectivity to AS/400
- Connection pooling with HikariCP
- QSYS2 catalog queries for metadata
- AES-256-GCM encryption compatible with Go API
- Port: 8082

**Endpoints:**
- `POST /internal/connector/sources/:id/test` - Test connection
- `GET /internal/connector/sources/:id/tables` - List tables
- `GET /internal/connector/sources/:id/tables/:table/columns` - Get columns
- `GET /health` - Health check

### 3. CDC Engine (Kafka Connect + Debezium)
400Stream uses Kafka Connect with Debezium connectors for CDC:

- **Kafka Connect** manages connector lifecycle and distributed execution
- **debezium-connector-ibmi** (source connector) reads AS/400 journals
- **Kafka** serves as the message broker for change events
- **JDBC Sink Connector** writes changes to target databases
- **400Stream API** manages connector configuration via Kafka Connect REST API

The CDC service (part of API server at `internal/services/cdc.go`) orchestrates:
- Creating/managing Debezium source connectors via Kafka Connect REST API
- Creating/managing JDBC sink connectors via Kafka Connect REST API
- Health monitoring of connector status
- Storing metrics and status updates in PostgreSQL

**Architecture Flow:**
```
AS/400 → Debezium IBM i Connector (on Kafka Connect) → Kafka Topics → JDBC Sink Connector (on Kafka Connect) → Target DB
```

### 4. Initial Load Service

Initial load uses Debezium's snapshot mode for high-performance bulk data transfer:

**Configuration (optimized defaults):**
```yaml
initial_load:
  batch_size: 50000   # JDBC fetch size (snapshot.fetch.size)
```

**Debezium Connector Settings:**
- `snapshot.fetch.size`: 50000 rows per JDBC fetch
- `max.batch.size`: 8192 (Kafka producer batching)
- `max.queue.size`: 131072 (internal buffer)
- `poll.interval.ms`: 100 (fast flush)

**Completion Detection:**
The service uses offset-based detection instead of arbitrary timeouts:
1. Monitors Debezium connector offsets via Kafka Connect REST API
2. Detects `snapshot=false` or `snapshot="last"` in offset data
3. Falls back to offset stability (30s of no change) if needed
4. Automatically cleans up temporary connector after completion

**Performance:** ~250+ rows/second (depends on row size and network)

### 5. Web UI (SvelteKit)
- Dashboard and monitoring
- Connection management
- Job management
- Port: 3000 (prod) / 5173 (dev)

### 5. Kafka + Kafka Connect
- **Kafka**: Message broker for CDC events (Confluent 7.5.0)
- **Schema Registry**: Avro schema management (optional)
- **Kafka Connect**: Distributed connector framework hosting:
  - **Debezium IBM i Connector** (source) - reads AS/400 journals
  - **JDBC Sink Connector** (sink) - writes to target databases
- **Kafka UI**: Web interface for monitoring Kafka and connectors (port 8084)

**Health Check Architecture:**

Kafka Connect is the platform; Debezium and JDBC Sink are connectors running on it. The monitoring health endpoint checks:

```
Health Check Hierarchy
├─ Database       → SQL Ping (PostgreSQL :5432)
├─ Kafka          → TCP Dial (broker :9092)
└─ Kafka Connect  → HTTP GET (REST API :8083/)
    ├─ AS/400 Source Connectors  → GET /connectors/{name}/status
    └─ JDBC Sink Connectors      → GET /connectors/{name}/status
```

This distinction matters because:
- If **Kafka Connect** is down → all connectors are unavailable
- If Kafka Connect is up but a **specific connector** fails → only that replication is affected

### 6. PostgreSQL
- Stores configuration
- Metadata and audit logs
- Port: 5432

### 7. Dragonfly
- In-memory store (Redis-compatible)
- Used for JWT token blacklist (logout invalidation)
- Port: 6379

## Service Ports

| Service | Port | Technology |
|---------|------|------------|
| Web UI | 3000 | SvelteKit |
| API | 8080 | Go + Fiber |
| JT400 Connector | 8082 | Java + Javalin |
| Schema Registry | 8081 | Confluent |
| PostgreSQL | 5432 | PostgreSQL 16 |
| Kafka | 9092 | Confluent |
| Kafka Connect | 8083 | Confluent + Debezium |
| Kafka UI | 8084 | Provectus |
| Dragonfly | 6379 | Redis-compatible (token blacklist) |
| Grafana | 3001 | Dashboards (optional) |
| Prometheus | 9090 | Metrics scraper (optional) |
| VictoriaMetrics | 8428 | Metrics storage (optional, default) |

## Security

- All credentials encrypted at rest (AES-256-GCM)
- Encryption compatible between Go and Java services
- JWT tokens for API authentication
- Role-based access control (Admin, User, Viewer)
- TLS for all network communication
- **CORS** - Configurable allowed origins (not wildcard)
- **Rate Limiting** - Multi-tier: auth (5/min), API (100/min)
- **Audit Logging** - All operations logged with user/IP tracking

## Scalability

- Parallel initial load (multiple tables via per-table connectors)
- Kafka Connect distributed mode for connector scaling
- Kafka clustering for high availability
- PostgreSQL replication for data layer
- JT400 connection pooling for AS/400 connections

## Docker Profiles

| Profile | Services |
|---------|----------|
| (default) | api, connector, web, postgres, dragonfly |
| `kafka` | + zookeeper, kafka, schema-registry, kafka-connect, kafka-ui |
| `monitoring` | + prometheus, victoriametrics, grafana |
| `production` | + caddy (reverse proxy) |

```bash
# Start with Kafka CDC
docker compose --profile kafka up -d

# Start with monitoring
docker compose --profile kafka --profile monitoring up -d
```
