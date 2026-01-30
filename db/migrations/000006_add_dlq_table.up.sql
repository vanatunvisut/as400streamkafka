-- Add Dead Letter Queue (DLQ) table for failed CDC messages
CREATE TABLE IF NOT EXISTS cdc_dlq (
    id BIGSERIAL PRIMARY KEY,
    cdc_job_id UUID NOT NULL REFERENCES cdc_jobs(id) ON DELETE CASCADE,
    connector_name VARCHAR(255) NOT NULL,

    -- Kafka message details
    kafka_topic VARCHAR(255) NOT NULL,
    kafka_partition INT NOT NULL,
    kafka_offset BIGINT NOT NULL,
    kafka_key TEXT,
    kafka_value TEXT NOT NULL,
    kafka_headers JSONB,

    -- Error details
    error_type VARCHAR(100) NOT NULL,  -- connection, authentication, conversion, schema_mismatch, constraint_violation
    error_message TEXT NOT NULL,
    error_stacktrace TEXT,

    -- Retry tracking
    retry_count INT NOT NULL DEFAULT 0,
    max_retries INT NOT NULL DEFAULT 3,
    last_retry_at TIMESTAMP,
    next_retry_at TIMESTAMP,

    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'pending',  -- pending, retrying, failed, resolved, archived
    resolved_at TIMESTAMP,
    resolved_by UUID REFERENCES users(id),

    -- Timestamps
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Index for querying by CDC job
CREATE INDEX idx_cdc_dlq_job_id ON cdc_dlq(cdc_job_id);

-- Index for querying by status
CREATE INDEX idx_cdc_dlq_status ON cdc_dlq(status);

-- Index for querying by error type
CREATE INDEX idx_cdc_dlq_error_type ON cdc_dlq(error_type);

-- Index for querying by next retry time (for scheduled retries)
CREATE INDEX idx_cdc_dlq_next_retry ON cdc_dlq(next_retry_at) WHERE status = 'pending';

-- Index for Kafka message lookup (prevent duplicates)
CREATE UNIQUE INDEX idx_cdc_dlq_kafka_message ON cdc_dlq(kafka_topic, kafka_partition, kafka_offset);

-- Add retry statistics to CDC jobs
ALTER TABLE cdc_jobs ADD COLUMN IF NOT EXISTS retry_count INT NOT NULL DEFAULT 0;
ALTER TABLE cdc_jobs ADD COLUMN IF NOT EXISTS dlq_count INT NOT NULL DEFAULT 0;

-- Add DLQ metrics tracking
CREATE TABLE IF NOT EXISTS cdc_dlq_metrics (
    id BIGSERIAL PRIMARY KEY,
    cdc_job_id UUID NOT NULL REFERENCES cdc_jobs(id) ON DELETE CASCADE,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    total_messages INT NOT NULL DEFAULT 0,
    pending_messages INT NOT NULL DEFAULT 0,
    failed_messages INT NOT NULL DEFAULT 0,
    resolved_messages INT NOT NULL DEFAULT 0,

    CONSTRAINT unique_cdc_job_timestamp UNIQUE (cdc_job_id, timestamp)
);

CREATE INDEX idx_cdc_dlq_metrics_job_id ON cdc_dlq_metrics(cdc_job_id);
CREATE INDEX idx_cdc_dlq_metrics_timestamp ON cdc_dlq_metrics(timestamp);
