-- Migration: Add Debezium Server fields for Phase 1A
-- Version: 000003

-- =============================================================================
-- Job Progress Table
-- Tracks progress for both initial load and CDC jobs at the table level
-- =============================================================================
CREATE TABLE IF NOT EXISTS job_progress (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    job_id UUID NOT NULL,
    job_type VARCHAR(20) NOT NULL CHECK (job_type IN ('initial_load', 'cdc')),
    table_name VARCHAR(128) NOT NULL,
    source_row_count BIGINT,              -- Total rows in source (counted at start via JT400)
    processed_rows BIGINT DEFAULT 0,      -- Rows processed (counted from Kafka)
    kafka_topic VARCHAR(256),
    kafka_partition INTEGER,
    kafka_offset BIGINT,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    last_updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'failed', 'cancelled')),
    error_message TEXT,

    UNIQUE(job_id, table_name)
);

CREATE INDEX IF NOT EXISTS idx_job_progress_job_id ON job_progress(job_id);
CREATE INDEX IF NOT EXISTS idx_job_progress_status ON job_progress(status);
CREATE INDEX IF NOT EXISTS idx_job_progress_job_type ON job_progress(job_type);

COMMENT ON TABLE job_progress IS 'Tracks progress for initial load and CDC jobs at the table level';
COMMENT ON COLUMN job_progress.job_id IS 'Reference to initial_load_jobs.id or cdc_jobs.id';
COMMENT ON COLUMN job_progress.job_type IS 'Type of job: initial_load or cdc';
COMMENT ON COLUMN job_progress.source_row_count IS 'Total rows in source table (queried at job start)';
COMMENT ON COLUMN job_progress.processed_rows IS 'Number of rows processed (counted from Kafka messages)';
COMMENT ON COLUMN job_progress.kafka_topic IS 'Kafka topic being consumed for this table';
COMMENT ON COLUMN job_progress.kafka_offset IS 'Last processed Kafka offset';

-- =============================================================================
-- Add Debezium Server fields to initial_load_jobs
-- =============================================================================
ALTER TABLE initial_load_jobs
ADD COLUMN IF NOT EXISTS debezium_config TEXT;

ALTER TABLE initial_load_jobs
ADD COLUMN IF NOT EXISTS debezium_server_id VARCHAR(128);

ALTER TABLE initial_load_jobs
ADD COLUMN IF NOT EXISTS kafka_topic_prefix VARCHAR(128);

ALTER TABLE initial_load_jobs
ADD COLUMN IF NOT EXISTS snapshot_mode VARCHAR(50) DEFAULT 'initial_only';

-- Add index for server ID lookups
CREATE INDEX IF NOT EXISTS idx_initial_load_jobs_server_id ON initial_load_jobs(debezium_server_id);

COMMENT ON COLUMN initial_load_jobs.debezium_config IS 'Serialized Debezium Server configuration';
COMMENT ON COLUMN initial_load_jobs.debezium_server_id IS 'Unique identifier for the Debezium Server instance';
COMMENT ON COLUMN initial_load_jobs.kafka_topic_prefix IS 'Kafka topic prefix for this job (e.g., datasync.{job_id})';
COMMENT ON COLUMN initial_load_jobs.snapshot_mode IS 'Debezium snapshot mode: initial_only, initial, never';

-- =============================================================================
-- Add Debezium Server fields to cdc_jobs
-- =============================================================================
ALTER TABLE cdc_jobs
ADD COLUMN IF NOT EXISTS debezium_server_id VARCHAR(128);

ALTER TABLE cdc_jobs
ADD COLUMN IF NOT EXISTS kafka_topic_prefix VARCHAR(128);

-- Add index for Debezium server ID
CREATE INDEX IF NOT EXISTS idx_cdc_jobs_debezium_server_id ON cdc_jobs(debezium_server_id);

COMMENT ON COLUMN cdc_jobs.debezium_server_id IS 'Unique identifier for the Debezium Server instance';
COMMENT ON COLUMN cdc_jobs.kafka_topic_prefix IS 'Kafka topic prefix for CDC events';

-- =============================================================================
-- Create trigger for job_progress.last_updated_at
-- =============================================================================
CREATE OR REPLACE FUNCTION update_job_progress_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.last_updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

DROP TRIGGER IF EXISTS update_job_progress_updated_at ON job_progress;
CREATE TRIGGER update_job_progress_updated_at
    BEFORE UPDATE ON job_progress
    FOR EACH ROW EXECUTE FUNCTION update_job_progress_updated_at();
