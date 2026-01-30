-- Migration: Add Debezium CDC fields
-- Version: 000002

-- Add new columns to cdc_jobs for Debezium integration
ALTER TABLE cdc_jobs
ADD COLUMN IF NOT EXISTS source_connection_id UUID REFERENCES source_connections(id);

ALTER TABLE cdc_jobs
ADD COLUMN IF NOT EXISTS target_connection_id UUID REFERENCES target_connections(id);

ALTER TABLE cdc_jobs
ADD COLUMN IF NOT EXISTS tables TEXT;

ALTER TABLE cdc_jobs
ADD COLUMN IF NOT EXISTS snapshot_mode VARCHAR(50) DEFAULT 'initial';

ALTER TABLE cdc_jobs
ADD COLUMN IF NOT EXISTS connector_name VARCHAR(100);

ALTER TABLE cdc_jobs
ADD COLUMN IF NOT EXISTS last_kafka_offset VARCHAR(255);

-- Add index on connector_name for faster lookups
CREATE INDEX IF NOT EXISTS idx_cdc_jobs_connector_name ON cdc_jobs(connector_name);

-- Add index on source_connection_id
CREATE INDEX IF NOT EXISTS idx_cdc_jobs_source_connection ON cdc_jobs(source_connection_id);

-- Add index on target_connection_id
CREATE INDEX IF NOT EXISTS idx_cdc_jobs_target_connection ON cdc_jobs(target_connection_id);

-- Comment on new columns
COMMENT ON COLUMN cdc_jobs.tables IS 'JSON array of table names to capture';
COMMENT ON COLUMN cdc_jobs.snapshot_mode IS 'Debezium snapshot mode: initial, schema_only, never, when_needed';
COMMENT ON COLUMN cdc_jobs.connector_name IS 'Name of the Debezium connector in Kafka Connect';
COMMENT ON COLUMN cdc_jobs.last_kafka_offset IS 'Last processed Kafka offset for recovery';
COMMENT ON COLUMN cdc_jobs.source_connection_id IS 'Reference to the AS/400 source connection';
COMMENT ON COLUMN cdc_jobs.target_connection_id IS 'Reference to the target database connection';
