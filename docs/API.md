# 400Stream API Documentation

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

All API endpoints (except `/auth/login`) require a JWT token in the Authorization header:

```
Authorization: Bearer <access_token>
```

## Rate Limiting

The API implements rate limiting to prevent abuse:

| Endpoint Type | Limit | Window |
|---------------|-------|--------|
| Auth endpoints (`/auth/*`) | 5 requests | 1 minute |
| API endpoints (`/api/*`) | 100 requests | 1 minute |
| Health check (`/health`) | No limit | - |

Rate limit errors return HTTP 429 with:
```json
{
  "success": false,
  "error": "Too many requests",
  "code": "RATE_LIMITED"
}
```

## Endpoints

### Authentication

#### POST /auth/login
Login and get access token.

**Request:**
```json
{
  "email": "admin@400stream.local",
  "password": "admin123"
}
```

**Response:**
```json
{
  "success": true,
  "access_token": "eyJhbG...",
  "refresh_token": "eyJhbG...",
  "expires_in": 900
}
```

#### POST /auth/refresh
Refresh access token.

#### POST /auth/logout
Logout current session.

#### GET /auth/me
Get current user information.

---

### Source Connections

#### GET /sources
List all source connections.

**Query Parameters:**
- `limit` (int) - Max results (default: 100)
- `offset` (int) - Pagination offset (default: 0)

#### POST /sources
Create a new source connection.

**Request:**
```json
{
  "name": "AS400-PROD",
  "host": "192.168.1.100",
  "port": 8471,
  "library": "PRODLIB",
  "username": "user",
  "password": "pass"
}
```

#### GET /sources/:id
Get a specific source connection.

#### PUT /sources/:id
Update a source connection.

#### DELETE /sources/:id
Delete a source connection.

#### POST /sources/:id/test
Test connectivity to the source (via JT400 connector).

**Response:**
```json
{
  "success": true,
  "message": "Connection test successful"
}
```

#### GET /sources/:id/tables
List tables in the source library (via JT400 connector).

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "name": "CUSTOMERS",
      "library": "PRODLIB",
      "type": "TABLE",
      "row_count": 15000
    }
  ]
}
```

#### GET /sources/:id/tables/:table/columns
Get column details for a table (via JT400 connector).

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "name": "CUSTID",
      "data_type": "DECIMAL",
      "length": 0,
      "precision": 10,
      "scale": 0,
      "nullable": false,
      "is_primary_key": true,
      "position": 1
    }
  ]
}
```

---

### Target Connections

#### GET /targets
List all target connections.

#### POST /targets
Create a new target connection.

**Request:**
```json
{
  "name": "PostgreSQL-DW",
  "db_type": "postgresql",
  "host": "localhost",
  "port": 5432,
  "database_name": "datawarehouse",
  "schema_name": "public",
  "username": "user",
  "password": "pass"
}
```

#### GET /targets/:id
Get a specific target connection.

#### PUT /targets/:id
Update a target connection.

#### DELETE /targets/:id
Delete a target connection.

#### POST /targets/:id/test
Test connectivity to the target.

---

### Table Mappings

#### GET /mappings
List all table mappings with optional filtering.

**Query Parameters:**
- `limit` (int) - Max results (default: 100)
- `offset` (int) - Pagination offset (default: 0)
- `name` (string) - Filter by name (partial match, case-insensitive)
- `source_id` (uuid) - Filter by source connection ID
- `target_id` (uuid) - Filter by target connection ID
- `active` (bool) - Filter by active status (`true` or `false`)

**Example:**
```
GET /mappings?name=customer&active=true&source_id=uuid
```

#### POST /mappings
Create a new table mapping.

**Request:**
```json
{
  "name": "Customer Sync",
  "source_connection_id": "uuid",
  "target_connection_id": "uuid",
  "source_table": "CUSTOMERS",
  "target_table": "customers",
  "columns": [
    {
      "source_column": "CUSTID",
      "source_data_type": "DECIMAL",
      "target_column": "id",
      "target_data_type": "BIGINT",
      "is_primary_key": true,
      "ordinal_position": 1
    }
  ]
}
```

#### GET /mappings/:id
Get a specific mapping with column details.

#### PUT /mappings/:id
Update a mapping.

#### DELETE /mappings/:id
Delete a mapping.

#### PATCH /mappings/:id/active
Set the active status of a mapping.

**Request:**
```json
{
  "active": true
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "is_active": true
  }
}
```

#### POST /mappings/suggest
Auto-suggest column mappings based on source columns.

**Request:**
```json
{
  "columns": [
    {
      "source_column": "CUSTID",
      "source_data_type": "DECIMAL",
      "is_primary_key": true,
      "ordinal_position": 1
    }
  ]
}
```

---

### Initial Load Jobs

#### GET /initial-loads
List all initial load jobs.

#### POST /initial-loads
Create a new initial load job.

**Request:**
```json
{
  "name": "Full Load - Jan 2026",
  "source_connection_id": "uuid",
  "target_connection_id": "uuid",
  "table_mapping_ids": ["uuid1", "uuid2"],
  "config": {
    "batch_size": 5000,
    "parallel_tables": 2
  }
}
```

**Conflict Prevention:**
Creating an initial load job will return a 400 error if any of the specified table mappings are already in use by another active job (running, pending, stopped, or paused).

**Parallel Table Snapshots:**
Initial load jobs create one Debezium source connector and one JDBC sink connector per table, allowing all tables to load simultaneously. Connectors are named `datasync-il-{jobID[:8]}-t{index}` and `datasync-il-sink-{jobID[:8]}-t{index}`.

#### GET /initial-loads/:id
Get job details.

#### POST /initial-loads/:id/start
Start the job.

#### POST /initial-loads/:id/pause
Pause the job.

#### POST /initial-loads/:id/resume
Resume the job.

#### POST /initial-loads/:id/cancel
Cancel the job.

---

### CDC Jobs

#### GET /cdc-jobs
List all CDC jobs.

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "8be132c3-e832-45f3-885a-bfe12b736bf7",
      "name": "CDC-feeab516",
      "status": "running",
      "table_mapping_id": "a6486c90-280b-4d33-8161-9e8127a7dd58",
      "source_connection_id": "a476c5ff-c105-46c9-b95e-589988ba8c2c",
      "target_connection_id": "4be4b466-b29e-4bb7-a141-2a177e223ad5",
      "tables": ["CDC"],
      "snapshot_mode": "initial",
      "connector_name": "datasync-8be132c3",
      "journal_name": "QAUDJRN",
      "journal_library": "EZTEST",
      "started_at": "2026-01-26T09:36:15Z",
      "created_at": "2026-01-26T09:36:08Z"
    }
  ],
  "total": 1
}
```

#### POST /cdc-jobs
Create a new CDC job.

**Request:**
```json
{
  "name": "My CDC Job",
  "table_mapping_id": "uuid",
  "snapshot_mode": "initial",
  "journal_name": "QAUDJRN",
  "journal_library": "MYLIB"
}
```

**Snapshot Modes:**
| Mode | Description |
|------|-------------|
| `never` | CDC only, no initial snapshot |
| `initial` | Full snapshot, then CDC |
| `when_needed` | Smart sync based on target state |
| `schema_only` | Create schema, then CDC |

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "name": "My CDC Job",
    "status": "stopped",
    ...
  }
}
```

**Conflict Prevention:**
Creating a CDC job will return a 400 error if the specified table mapping is already in use by another active job (running, pending, stopped, or paused). This prevents multiple jobs from operating on the same tables simultaneously.

#### GET /cdc-jobs/:id
Get CDC job details.

#### POST /cdc-jobs/:id/start
Start CDC job. Creates Debezium source and JDBC sink connectors.

**Response:**
```json
{
  "success": true,
  "message": "CDC job started",
  "data": {
    "id": "uuid",
    "status": "running",
    "connector_name": "datasync-xxxxxxxx",
    "started_at": "2026-01-26T09:36:15Z"
  }
}
```

#### POST /cdc-jobs/:id/stop
Stop CDC job. Pauses or deletes connectors.

#### POST /cdc-jobs/:id/pause
Pause CDC job.

#### DELETE /cdc-jobs/:id
Delete CDC job and associated connectors.

#### POST /cdc-jobs/:id/resync
Re-sync a CDC job by stopping it, resetting the snapshot mode to `initial`, and restarting it.

**Use Case:** Re-run a full data copy and restart CDC when target data needs to be refreshed.

**Response:**
```json
{
  "success": true,
  "message": "CDC job re-sync initiated",
  "data": {
    "id": "uuid",
    "status": "running",
    "snapshot_mode": "initial"
  }
}
```

**Note:** This operation will delete existing target data and re-copy from source.

#### GET /cdc-jobs/:id/metrics
Get CDC metrics (lag, throughput, errors).

---

### Dashboard

#### GET /dashboard/stats
Get dashboard statistics.

**Response:**
```json
{
  "success": true,
  "data": {
    "active_jobs": 12,
    "avg_latency_ms": 2300,
    "records_per_min": 15200,
    "active_alerts": 3
  }
}
```

#### GET /dashboard/activity
Get recent activity.

---

### Monitoring

#### GET /monitoring/health
Get overall system health including infrastructure component status.

**Response:**
```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "database": "connected",
    "kafka": "online",
    "kafka_connect": "online",
    "connectors": {
      "source": {
        "total": 2,
        "running": 2,
        "failed": 0,
        "paused": 0,
        "names": ["datasync-8be132c3", "datasync-a1b2c3d4"]
      },
      "sink": {
        "total": 2,
        "running": 2,
        "failed": 0,
        "paused": 0,
        "names": ["datasync-sink-8be132c3", "datasync-sink-a1b2c3d4"]
      }
    },
    "last_heartbeat": "2026-01-27T10:30:00Z"
  }
}
```

**Health Check Details:**

| Field | Check Method | Healthy | Unhealthy |
|-------|-------------|---------|-----------|
| `database` | SQL Ping to PostgreSQL | `connected` | `disconnected` |
| `kafka` | TCP Dial to bootstrap broker | `online` | `offline` |
| `kafka_connect` | HTTP GET to Kafka Connect root endpoint (`:8083/`) | `online` | `offline` |
| `connectors.source` | Kafka Connect connector status API | `running` | `failed`/`paused`/`unassigned` |
| `connectors.sink` | Kafka Connect connector status API | `running` | `failed`/`paused`/`unassigned` |
| `status` | Aggregate of all above | `healthy` if all OK, `degraded` if connectors have issues, `unhealthy` if Kafka/DB down |

**Note:** The previous `debezium` field is replaced by `kafka_connect`. Debezium is a connector that runs on Kafka Connect, not a standalone service.

#### GET /monitoring/pipeline-health
Get pipeline health with aggregate throughput split by job type.

**Response:**
```json
{
  "success": true,
  "data": {
    "stages": {
      "source":        { "status": "online",  "label": "AS/400 Source" },
      "kafka_connect": { "status": "online",  "label": "Kafka Connect" },
      "kafka":         { "status": "online",  "label": "Kafka" },
      "sink":          { "status": "running", "label": "JDBC Sink" },
      "target":        { "status": "online",  "label": "Target DB" },
      "config_db":     { "status": "connected", "label": "Config DB" }
    },
    "lag": {
      "source_to_kafka": 520,
      "kafka_to_target": 30
    },
    "throughput": {
      "total_rows_per_second": 1200,
      "initial_load": {
        "rows_per_second": 856,
        "active_jobs": 2,
        "total_rows_processed": 8200000
      },
      "cdc": {
        "rows_per_second": 344,
        "active_jobs": 3,
        "total_events_processed": 4145678
      }
    },
    "timestamp": "2026-01-28T10:30:00Z"
  }
}
```

**Throughput Calculation:**
- Initial Load: delta of `initial_load_jobs.processed_rows` over 10s interval
- CDC: delta of `cdc_metrics` event counts (inserts + updates + deletes) over 10s interval
- Lag: only included when > 0, otherwise omitted from response

#### GET /monitoring/cdc-metrics
Get CDC metrics summary.

#### GET /monitoring/jobs-status
Get job status overview.

---

### Alerts

#### GET /alerts/rules
List alert rules.

#### POST /alerts/rules
Create alert rule.

#### PUT /alerts/rules/:id
Update alert rule.

#### DELETE /alerts/rules/:id
Delete alert rule.

#### GET /alerts/history
Get alert history.

#### POST /alerts/:id/acknowledge
Acknowledge an alert.

---

### Audit Logs

#### GET /audit
List audit log entries with optional filtering.

**Query Parameters:**
- `limit` (int) - Max results (default: 100)
- `offset` (int) - Pagination offset (default: 0)
- `user_id` (uuid) - Filter by user ID
- `action` (string) - Filter by action (`create`, `update`, `delete`, `login`, `logout`, `test`)
- `entity_type` (string) - Filter by entity type (`user`, `source_connection`, `target_connection`, `table_mapping`, `cdc_job`, `initial_load_job`)
- `entity_id` (uuid) - Filter by entity ID
- `start_date` (string) - Filter from date (RFC3339)
- `end_date` (string) - Filter to date (RFC3339)

**Example:**
```
GET /audit?entity_type=source_connection&action=create&limit=50
```

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "user_id": "uuid",
      "action": "create",
      "entity_type": "source_connection",
      "entity_id": "uuid",
      "details": {
        "name": "AS400-PROD",
        "host": "192.168.1.100"
      },
      "ip_address": "192.168.1.50",
      "user_agent": "Mozilla/5.0...",
      "created_at": "2026-01-24T10:30:00Z"
    }
  ],
  "total": 150
}
```

#### GET /audit/:id
Get a specific audit log entry.

---

## Internal Connector API (Port 8082)

These endpoints are used internally by the API service to communicate with the JT400 connector.

#### POST /internal/connector/sources/:id/test
Test AS/400 connection.

#### GET /internal/connector/sources/:id/tables
List tables from AS/400 library.

#### GET /internal/connector/sources/:id/tables/:table/columns
Get column metadata from AS/400 table.

#### GET /health
Health check endpoint.

---

## Error Responses

All errors follow this format:

```json
{
  "success": false,
  "error": "Error message",
  "code": "ERROR_CODE"
}
```

Common error codes:
- `BAD_REQUEST` (400)
- `UNAUTHORIZED` (401)
- `FORBIDDEN` (403)
- `NOT_FOUND` (404)
- `INTERNAL_ERROR` (500)

### AS/400 Error Codes

The API translates AS/400 error codes to user-friendly messages:
- `CPF9801` - Object not found
- `CPF9802` - Not authorized to object
- `CPF7310` - Member not found
- `CPF70D8` - Journal receiver not found
