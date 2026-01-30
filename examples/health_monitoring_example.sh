#!/bin/bash

# CDC Health Monitoring Examples
# This script demonstrates how to use the health monitoring API endpoints

# Configuration
API_URL="http://localhost:8080/api/v1"
TOKEN="your-jwt-token-here"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=========================================="
echo "CDC Health Monitoring API Examples"
echo "=========================================="
echo ""

# Example 1: Get health status for a specific CDC job
echo -e "${YELLOW}Example 1: Get Health Status for a CDC Job${NC}"
echo "Endpoint: GET /api/v1/cdc-jobs/:id/health"
echo ""
echo "Request:"
echo "  curl -H \"Authorization: Bearer \$TOKEN\" \\"
echo "       ${API_URL}/cdc-jobs/123e4567-e89b-12d3-a456-426614174000/health"
echo ""
echo "Expected Response:"
cat << 'EOF'
{
  "success": true,
  "data": {
    "job_id": "123e4567-e89b-12d3-a456-426614174000",
    "is_healthy": true,
    "last_health_check": "2026-01-25T10:30:00Z",
    "failure_count": 0,
    "source_connector": {
      "name": "datasync-abc123",
      "state": "RUNNING",
      "worker_id": "kafka-connect:8083",
      "task_count": 1,
      "running_tasks": 1,
      "failed_tasks": 0
    },
    "sink_connector": {
      "name": "datasync-sink-abc123",
      "state": "RUNNING",
      "worker_id": "kafka-connect:8083",
      "task_count": 1,
      "running_tasks": 1,
      "failed_tasks": 0
    },
    "metrics": {
      "timestamp": "2026-01-25T10:29:00Z",
      "lag_ms": 0,
      "inserts_count": 1500,
      "updates_count": 320,
      "deletes_count": 45,
      "errors_count": 0
    }
  }
}
EOF
echo ""
echo "=========================================="
echo ""

# Example 2: Get health status for all monitored jobs
echo -e "${YELLOW}Example 2: Get Health Status for All CDC Jobs${NC}"
echo "Endpoint: GET /api/v1/cdc-jobs/health/all"
echo ""
echo "Request:"
echo "  curl -H \"Authorization: Bearer \$TOKEN\" \\"
echo "       ${API_URL}/cdc-jobs/health/all"
echo ""
echo "Expected Response:"
cat << 'EOF'
{
  "success": true,
  "data": [
    {
      "job_id": "uuid1",
      "is_healthy": true,
      "last_health_check": "2026-01-25T10:30:00Z",
      "failure_count": 0,
      "source_connector_state": "RUNNING",
      "sink_connector_state": "RUNNING",
      "latest_metrics": {
        "lag_ms": 0,
        "errors_count": 0
      }
    },
    {
      "job_id": "uuid2",
      "is_healthy": false,
      "last_health_check": "2026-01-25T10:30:00Z",
      "failure_count": 2,
      "last_error": "Source connector state: FAILED",
      "source_connector_state": "FAILED",
      "sink_connector_state": "RUNNING",
      "latest_metrics": {
        "lag_ms": 5000,
        "errors_count": 3
      }
    }
  ],
  "total": 2
}
EOF
echo ""
echo "=========================================="
echo ""

# Example 3: Monitoring a CDC job lifecycle
echo -e "${YELLOW}Example 3: Complete CDC Job Monitoring Lifecycle${NC}"
echo ""
echo -e "${GREEN}Step 1: Start a CDC Job${NC}"
echo "  curl -X POST -H \"Authorization: Bearer \$TOKEN\" \\"
echo "       -H \"Content-Type: application/json\" \\"
echo "       -d '{...}' \\"
echo "       ${API_URL}/cdc-jobs/:id/start"
echo ""
echo -e "  → ${GREEN}Health monitoring automatically starts${NC}"
echo ""

echo -e "${GREEN}Step 2: Check Initial Health (after ~30s)${NC}"
echo "  curl -H \"Authorization: Bearer \$TOKEN\" \\"
echo "       ${API_URL}/cdc-jobs/:id/health"
echo ""
echo "  Response: is_healthy=true, failure_count=0"
echo ""

echo -e "${YELLOW}Step 3: Connector Failure Occurs${NC}"
echo "  → Health monitor detects FAILED state"
echo "  → Automatic restart initiated (attempt 1/3)"
echo "  → Job status updated with error message"
echo ""

echo -e "${GREEN}Step 4: Check Health During Recovery${NC}"
echo "  curl -H \"Authorization: Bearer \$TOKEN\" \\"
echo "       ${API_URL}/cdc-jobs/:id/health"
echo ""
echo "  Response:"
cat << 'EOF'
  {
    "is_healthy": false,
    "failure_count": 1,
    "last_error": "Connector state: FAILED (retry 1/3)",
    "source_connector": {
      "state": "RUNNING",  // After successful restart
      ...
    }
  }
EOF
echo ""

echo -e "${GREEN}Step 5: Monitor Metrics Collection (every 60s)${NC}"
echo "  → Metrics automatically collected and stored"
echo "  → View in health response under 'metrics' field"
echo ""

echo -e "${GREEN}Step 6: Stop CDC Job${NC}"
echo "  curl -X POST -H \"Authorization: Bearer \$TOKEN\" \\"
echo "       ${API_URL}/cdc-jobs/:id/stop"
echo ""
echo -e "  → ${GREEN}Health monitoring automatically stops${NC}"
echo ""
echo "=========================================="
echo ""

# Example 4: Dashboard Integration
echo -e "${YELLOW}Example 4: Dashboard Integration${NC}"
echo ""
echo "For a monitoring dashboard, poll the all-health endpoint:"
echo ""
cat << 'EOF'
// JavaScript example
async function updateDashboard() {
  const response = await fetch('/api/v1/cdc-jobs/health/all', {
    headers: { 'Authorization': `Bearer ${token}` }
  });

  const { data } = await response.json();

  // Calculate summary stats
  const healthyJobs = data.filter(j => j.is_healthy).length;
  const unhealthyJobs = data.filter(j => !j.is_healthy).length;
  const totalErrors = data.reduce((sum, j) =>
    sum + (j.latest_metrics?.errors_count || 0), 0
  );

  // Update UI
  updateHealthWidget(healthyJobs, unhealthyJobs);
  updateErrorsWidget(totalErrors);
  updateJobsList(data);
}

// Poll every 30 seconds
setInterval(updateDashboard, 30000);
EOF
echo ""
echo "=========================================="
echo ""

# Example 5: Alerting Integration
echo -e "${YELLOW}Example 5: Alerting Integration Pattern${NC}"
echo ""
echo "Monitor health and trigger alerts:"
echo ""
cat << 'EOF'
// Monitor health and send alerts
async function monitorHealthAndAlert() {
  const { data } = await fetch('/api/v1/cdc-jobs/health/all')
    .then(r => r.json());

  for (const job of data) {
    // Alert on failures
    if (!job.is_healthy && job.failure_count >= 3) {
      await sendAlert({
        severity: 'critical',
        message: `CDC Job ${job.job_id} failed after ${job.failure_count} retries`,
        details: job.last_error
      });
    }

    // Alert on high lag
    if (job.latest_metrics?.lag_ms > 5000) {
      await sendAlert({
        severity: 'warning',
        message: `High replication lag detected: ${job.latest_metrics.lag_ms}ms`,
        job_id: job.job_id
      });
    }

    // Alert on errors
    if (job.latest_metrics?.errors_count > 10) {
      await sendAlert({
        severity: 'warning',
        message: `High error rate: ${job.latest_metrics.errors_count} errors`,
        job_id: job.job_id
      });
    }
  }
}
EOF
echo ""
echo "=========================================="
echo ""

# Example 6: Configuration
echo -e "${YELLOW}Example 6: Configuration (config.yaml)${NC}"
echo ""
cat << 'EOF'
cdc:
  # Health monitoring intervals
  health_check_interval: 30s  # How often to check connector health
  metrics_interval: 60s        # How often to collect and store metrics

  # Automatic restart configuration
  max_retries: 3               # Max automatic restart attempts
  retry_delay: 5s              # Delay between restart attempts

  # Other CDC settings
  batch_size: 1000
  flush_interval: 1s
  workers: 4
EOF
echo ""
echo "=========================================="
echo ""

echo -e "${GREEN}Health monitoring is automatically enabled for all CDC jobs!${NC}"
echo ""
echo "Key Features:"
echo "  ✓ Automatic monitoring when job starts"
echo "  ✓ Health checks every 30 seconds (configurable)"
echo "  ✓ Automatic restart on failure (max 3 attempts)"
echo "  ✓ Metrics collection every 60 seconds"
echo "  ✓ Monitoring restoration on server restart"
echo "  ✓ Graceful shutdown on server stop"
echo ""
echo "For more details, see: docs/CDC_HEALTH_MONITORING.md"
