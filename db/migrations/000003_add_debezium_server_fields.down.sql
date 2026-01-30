-- Migration: Remove Debezium Server fields for Phase 1A
-- Version: 000003 (down)

-- =============================================================================
-- Drop trigger and function
-- =============================================================================
DROP TRIGGER IF EXISTS update_job_progress_updated_at ON job_progress;
DROP FUNCTION IF EXISTS update_job_progress_updated_at();

-- =============================================================================
-- Drop job_progress table
-- =============================================================================
DROP TABLE IF EXISTS job_progress;

-- =============================================================================
-- Remove Debezium Server fields from initial_load_jobs
-- =============================================================================
DROP INDEX IF EXISTS idx_initial_load_jobs_server_id;

ALTER TABLE initial_load_jobs DROP COLUMN IF EXISTS debezium_config;
ALTER TABLE initial_load_jobs DROP COLUMN IF EXISTS debezium_server_id;
ALTER TABLE initial_load_jobs DROP COLUMN IF EXISTS kafka_topic_prefix;
ALTER TABLE initial_load_jobs DROP COLUMN IF EXISTS snapshot_mode;

-- =============================================================================
-- Remove Debezium Server fields from cdc_jobs
-- =============================================================================
DROP INDEX IF EXISTS idx_cdc_jobs_debezium_server_id;

ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS debezium_server_id;
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS kafka_topic_prefix;
