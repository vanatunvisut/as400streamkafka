-- Migration: Remove Debezium CDC fields
-- Version: 000002 (down)

-- Drop indexes first
DROP INDEX IF EXISTS idx_cdc_jobs_connector_name;
DROP INDEX IF EXISTS idx_cdc_jobs_source_connection;
DROP INDEX IF EXISTS idx_cdc_jobs_target_connection;

-- Remove columns from cdc_jobs
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS source_connection_id;
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS target_connection_id;
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS tables;
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS snapshot_mode;
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS connector_name;
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS last_kafka_offset;
