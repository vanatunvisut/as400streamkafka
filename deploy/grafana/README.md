# 400Stream Monitoring Stack

This directory contains the Prometheus metrics and Grafana dashboards configuration for monitoring the 400Stream platform.

## Overview

The monitoring stack includes:

- **Prometheus** - Metrics collection and storage
- **VictoriaMetrics** - Long-term metrics storage (optional, high-performance alternative)
- **Grafana** - Visualization and dashboards

## Metrics Exposed

### CDC Job Metrics

- `datasync_cdc_jobs_total` - Total CDC jobs by status (pending, running, stopped, paused, error, completed)
- `datasync_cdc_lag_milliseconds` - Current replication lag per CDC job
- `datasync_cdc_events_total` - Total events processed by type (insert, update, delete)
- `datasync_cdc_errors_total` - Total CDC errors by job and error type

### Initial Load Metrics

- `datasync_initial_load_jobs_total` - Total initial load jobs by status
- `datasync_initial_load_progress` - Progress percentage (0-100) per job
- `datasync_initial_load_rows_total` - Total rows processed per job

### API Metrics

- `datasync_api_requests_total` - Total API requests by method, endpoint, and status
- `datasync_api_request_duration_seconds` - Request latency histogram

### Connection Pool Metrics

- `datasync_db_connections_active` - Active database connections
- `datasync_db_connections_idle` - Idle database connections
- `datasync_db_connections_waiting` - Connections waiting for availability

### System Metrics

- `datasync_goroutines_count` - Number of active goroutines
- `datasync_memory_usage_bytes` - Memory usage in bytes
- `datasync_table_mappings_active` - Number of active table mappings

### Connector Metrics

- `datasync_connector_requests_total` - JT400 connector requests by operation and status
- `datasync_connector_request_duration_seconds` - Connector request latency

## Quick Start

### Start Monitoring Stack

```bash
# Start with monitoring profile
docker compose --profile monitoring up -d

# Or start everything including Kafka
docker compose --profile monitoring --profile kafka up -d
```

### Access Grafana

1. Open http://localhost:3001
2. Login with default credentials:
   - Username: `admin`
   - Password: `admin`
3. Dashboards are automatically provisioned

### Access Prometheus

- Prometheus UI: http://localhost:9090
- VictoriaMetrics UI: http://localhost:8428

### Metrics Endpoint

The 400Stream API exposes Prometheus metrics at:
- http://localhost:8080/metrics

## Dashboards

Four pre-configured dashboards are available:

### 1. 400Stream - Overview
**UID:** `datasync-overview`

High-level view of the entire platform:
- Active CDC jobs and table mappings
- Maximum CDC lag across all jobs
- Error rate trends
- CDC event throughput
- API request rates
- System resources (goroutines, connections, memory)

### 2. 400Stream - CDC Jobs
**UID:** `datasync-cdc`

Detailed CDC job monitoring:
- Job status distribution
- Per-job replication lag
- Events per second by type (insert/update/delete)
- Total events processed
- Error rates by job
- Lag trends over time

### 3. 400Stream - Initial Load
**UID:** `datasync-initial-load`

Bulk data migration tracking:
- Job status distribution
- Current job progress (0-100%)
- Progress over time
- Rows per second throughput
- Total rows processed
- Active and completed job counts

### 4. 400Stream - API
**UID:** `datasync-api`

API performance monitoring:
- Request rate and total requests
- P95 latency and error rate
- Request rate by method and status code
- Response time percentiles (p50, p95, p99)
- Top 10 endpoints by traffic
- Database connection pool metrics
- JT400 connector request rates

## Configuration

### Prometheus Configuration

Edit `deploy/prometheus/prometheus.yml` to:
- Adjust scrape intervals (default: 15s)
- Add additional scrape targets
- Configure alerting rules
- Set up remote write endpoints

### Grafana Provisioning

**Datasources:** `provisioning/datasources/datasource.yml`
- VictoriaMetrics (default)
- Prometheus (secondary)

**Dashboards:** `provisioning/dashboards/dashboard.yml`
- Auto-loads all JSON dashboards from `dashboards/` directory

### Dashboard Customization

To modify dashboards:

1. Edit dashboards in Grafana UI
2. Save and export as JSON
3. Copy JSON to `dashboards/` directory
4. Restart Grafana to apply changes

Or edit JSON files directly in `dashboards/` directory.

## Metrics Collection

The 400Stream API includes an automatic metrics collector that runs every 15 seconds to:

1. Count jobs by status (CDC and initial load)
2. Query CDC lag and event counts
3. Calculate initial load progress
4. Update connection pool stats
5. Collect system metrics (goroutines, memory)

The collector starts automatically when the API server starts.

## Alert Rules (Coming Soon)

Prometheus alerting rules can be added for:

- High CDC lag (> 10 seconds)
- Error rate spikes
- Job failures
- API latency degradation
- Resource exhaustion (connections, memory)

Example alert rule:

```yaml
groups:
  - name: datasync
    interval: 30s
    rules:
      - alert: HighCDCLag
        expr: datasync_cdc_lag_milliseconds > 10000
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "CDC lag is high for job {{ $labels.job_name }}"
          description: "Lag is {{ $value }}ms"
```

## Troubleshooting

### Metrics not appearing in Grafana

1. Check API is exposing metrics:
   ```bash
   curl http://localhost:8080/metrics
   ```

2. Check Prometheus is scraping:
   ```bash
   curl http://localhost:9090/api/v1/targets
   ```

3. Verify Grafana datasource connection:
   - Grafana → Configuration → Data Sources → Test

### High memory usage

Prometheus and VictoriaMetrics retain metrics for 30 days by default. To reduce:

```yaml
# In prometheus.yml
storage:
  tsdb:
    retention.time: 7d
```

### Dashboard not loading

1. Check dashboard JSON is valid
2. Verify datasource UID matches provisioning config
3. Check Grafana logs: `docker compose logs grafana`

## Production Recommendations

1. **Use VictoriaMetrics** for long-term storage (more efficient than Prometheus)
2. **Set up alerts** for critical metrics
3. **Enable authentication** in Grafana (change default admin password)
4. **Configure remote write** to external monitoring systems
5. **Set appropriate retention periods** based on storage capacity
6. **Use separate Prometheus instances** for different environments
7. **Enable TLS** for Grafana and Prometheus endpoints

## Resources

- [Prometheus Documentation](https://prometheus.io/docs/)
- [VictoriaMetrics Documentation](https://docs.victoriametrics.com/)
- [Grafana Documentation](https://grafana.com/docs/)
- [Prometheus Best Practices](https://prometheus.io/docs/practices/)
