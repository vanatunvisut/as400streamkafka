-- Migration: Add Database Constraints and Indexes
-- Version: 000005
-- Purpose: Add missing constraints and indexes for data integrity and performance

-- =============================================================================
-- 1. ADD NOT NULL CONSTRAINTS
-- =============================================================================

-- source_connections: Ensure critical fields are NOT NULL
ALTER TABLE source_connections
ALTER COLUMN name SET NOT NULL,
ALTER COLUMN host SET NOT NULL,
ALTER COLUMN library SET NOT NULL,
ALTER COLUMN username SET NOT NULL,
ALTER COLUMN password_encrypted SET NOT NULL;

-- target_connections: Ensure critical fields are NOT NULL
ALTER TABLE target_connections
ALTER COLUMN name SET NOT NULL,
ALTER COLUMN db_type SET NOT NULL,
ALTER COLUMN host SET NOT NULL,
ALTER COLUMN port SET NOT NULL,
ALTER COLUMN database_name SET NOT NULL,
ALTER COLUMN username SET NOT NULL,
ALTER COLUMN password_encrypted SET NOT NULL;

-- table_mappings: Ensure critical fields are NOT NULL
ALTER TABLE table_mappings
ALTER COLUMN name SET NOT NULL,
ALTER COLUMN source_connection_id SET NOT NULL,
ALTER COLUMN target_connection_id SET NOT NULL,
ALTER COLUMN source_table SET NOT NULL,
ALTER COLUMN target_table SET NOT NULL;

-- column_mappings: Ensure critical fields are NOT NULL
ALTER TABLE column_mappings
ALTER COLUMN table_mapping_id SET NOT NULL,
ALTER COLUMN source_column SET NOT NULL,
ALTER COLUMN source_data_type SET NOT NULL,
ALTER COLUMN target_column SET NOT NULL,
ALTER COLUMN target_data_type SET NOT NULL,
ALTER COLUMN ordinal_position SET NOT NULL;

-- initial_load_jobs: Ensure critical fields are NOT NULL
ALTER TABLE initial_load_jobs
ALTER COLUMN source_connection_id SET NOT NULL,
ALTER COLUMN target_connection_id SET NOT NULL;

-- cdc_jobs: Ensure critical fields are NOT NULL
ALTER TABLE cdc_jobs
ALTER COLUMN table_mapping_id SET NOT NULL;

-- audit_logs: Ensure critical fields are NOT NULL
ALTER TABLE audit_logs
ALTER COLUMN action SET NOT NULL,
ALTER COLUMN entity_type SET NOT NULL;

-- alert_rules: Ensure critical fields are NOT NULL
ALTER TABLE alert_rules
ALTER COLUMN name SET NOT NULL,
ALTER COLUMN rule_type SET NOT NULL,
ALTER COLUMN condition SET NOT NULL;

-- alert_history: Ensure critical fields are NOT NULL
ALTER TABLE alert_history
ALTER COLUMN severity SET NOT NULL,
ALTER COLUMN message SET NOT NULL;

-- job_progress: Ensure critical fields are NOT NULL
ALTER TABLE job_progress
ALTER COLUMN job_id SET NOT NULL,
ALTER COLUMN job_type SET NOT NULL,
ALTER COLUMN table_name SET NOT NULL;

-- =============================================================================
-- 2. ADD CHECK CONSTRAINTS
-- =============================================================================
-- Note: Some tables may have unnamed inline CHECK constraints from initial schema.
-- PostgreSQL allows multiple CHECK constraints on the same column, so we can safely
-- add named constraints without dropping the unnamed ones. This provides better
-- documentation and makes constraints easier to manage.

-- users: Add CHECK constraint for role
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_users_role'
        AND table_name = 'users'
    ) THEN
        ALTER TABLE users
        ADD CONSTRAINT chk_users_role
        CHECK (role IN ('admin', 'user', 'viewer'));
    END IF;
END $$;

-- source_connections: Add CHECK constraint for status
-- Skip if already exists (inline constraint from initial schema)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_source_connections_status'
        AND table_name = 'source_connections'
    ) THEN
        ALTER TABLE source_connections
        ADD CONSTRAINT chk_source_connections_status
        CHECK (status IN ('online', 'offline', 'error', 'unknown'));
    END IF;
END $$;

-- target_connections: Add CHECK constraints
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_target_connections_status'
        AND table_name = 'target_connections'
    ) THEN
        ALTER TABLE target_connections
        ADD CONSTRAINT chk_target_connections_status
        CHECK (status IN ('online', 'offline', 'error', 'unknown'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_target_connections_db_type'
        AND table_name = 'target_connections'
    ) THEN
        ALTER TABLE target_connections
        ADD CONSTRAINT chk_target_connections_db_type
        CHECK (db_type IN ('postgresql', 'mysql', 'sqlserver'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_target_connections_port'
        AND table_name = 'target_connections'
    ) THEN
        ALTER TABLE target_connections
        ADD CONSTRAINT chk_target_connections_port
        CHECK (port > 0 AND port <= 65535);
    END IF;
END $$;

-- initial_load_jobs: Add CHECK constraints
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_initial_load_jobs_status'
        AND table_name = 'initial_load_jobs'
    ) THEN
        ALTER TABLE initial_load_jobs
        ADD CONSTRAINT chk_initial_load_jobs_status
        CHECK (status IN ('pending', 'running', 'paused', 'completed', 'failed', 'cancelled'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_initial_load_jobs_counts'
        AND table_name = 'initial_load_jobs'
    ) THEN
        ALTER TABLE initial_load_jobs
        ADD CONSTRAINT chk_initial_load_jobs_counts
        CHECK (completed_tables >= 0 AND completed_tables <= total_tables);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_initial_load_jobs_rows'
        AND table_name = 'initial_load_jobs'
    ) THEN
        ALTER TABLE initial_load_jobs
        ADD CONSTRAINT chk_initial_load_jobs_rows
        CHECK (processed_rows >= 0 AND processed_rows <= total_rows);
    END IF;
END $$;

-- initial_load_job_tables: Add CHECK constraints
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_initial_load_job_tables_status'
        AND table_name = 'initial_load_job_tables'
    ) THEN
        ALTER TABLE initial_load_job_tables
        ADD CONSTRAINT chk_initial_load_job_tables_status
        CHECK (status IN ('pending', 'running', 'paused', 'completed', 'failed', 'skipped'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_initial_load_job_tables_rows'
        AND table_name = 'initial_load_job_tables'
    ) THEN
        ALTER TABLE initial_load_job_tables
        ADD CONSTRAINT chk_initial_load_job_tables_rows
        CHECK (processed_rows >= 0 AND (total_rows IS NULL OR processed_rows <= total_rows));
    END IF;
END $$;

-- cdc_jobs: Add CHECK constraint for status
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_cdc_jobs_status'
        AND table_name = 'cdc_jobs'
    ) THEN
        ALTER TABLE cdc_jobs
        ADD CONSTRAINT chk_cdc_jobs_status
        CHECK (status IN ('stopped', 'running', 'paused', 'error'));
    END IF;
END $$;

-- alert_rules: Add CHECK constraint for rule_type
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_alert_rules_rule_type'
        AND table_name = 'alert_rules'
    ) THEN
        ALTER TABLE alert_rules
        ADD CONSTRAINT chk_alert_rules_rule_type
        CHECK (rule_type IN ('lag_threshold', 'error_rate', 'connection_down', 'job_failed'));
    END IF;
END $$;

-- alert_history: Add CHECK constraint for severity
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_alert_history_severity'
        AND table_name = 'alert_history'
    ) THEN
        ALTER TABLE alert_history
        ADD CONSTRAINT chk_alert_history_severity
        CHECK (severity IN ('info', 'warning', 'critical'));
    END IF;
END $$;

-- job_progress: Add CHECK constraints
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_job_progress_status'
        AND table_name = 'job_progress'
    ) THEN
        ALTER TABLE job_progress
        ADD CONSTRAINT chk_job_progress_status
        CHECK (status IN ('pending', 'running', 'completed', 'failed', 'cancelled'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_job_progress_job_type'
        AND table_name = 'job_progress'
    ) THEN
        ALTER TABLE job_progress
        ADD CONSTRAINT chk_job_progress_job_type
        CHECK (job_type IN ('initial_load', 'cdc'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_job_progress_rows'
        AND table_name = 'job_progress'
    ) THEN
        ALTER TABLE job_progress
        ADD CONSTRAINT chk_job_progress_rows
        CHECK (processed_rows >= 0 AND (source_row_count IS NULL OR processed_rows <= source_row_count));
    END IF;
END $$;

-- =============================================================================
-- 3. ADD UNIQUE CONSTRAINTS
-- =============================================================================

-- source_connections: Ensure unique connection names per user
CREATE UNIQUE INDEX IF NOT EXISTS idx_source_connections_name_user
ON source_connections(name, created_by)
WHERE created_by IS NOT NULL;

-- For system-created connections (created_by IS NULL), ensure unique names globally
CREATE UNIQUE INDEX IF NOT EXISTS idx_source_connections_name_system
ON source_connections(name)
WHERE created_by IS NULL;

-- target_connections: Ensure unique connection names per user
CREATE UNIQUE INDEX IF NOT EXISTS idx_target_connections_name_user
ON target_connections(name, created_by)
WHERE created_by IS NOT NULL;

-- For system-created connections (created_by IS NULL), ensure unique names globally
CREATE UNIQUE INDEX IF NOT EXISTS idx_target_connections_name_system
ON target_connections(name)
WHERE created_by IS NULL;

-- table_mappings: Already has unique constraint on (source_connection_id, source_table, target_connection_id, target_table)
-- Add unique constraint on name per user
CREATE UNIQUE INDEX IF NOT EXISTS idx_table_mappings_name_user
ON table_mappings(name, created_by)
WHERE created_by IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_table_mappings_name_system
ON table_mappings(name)
WHERE created_by IS NULL;

-- column_mappings: Ensure unique column mapping per table mapping
CREATE UNIQUE INDEX IF NOT EXISTS idx_column_mappings_unique
ON column_mappings(table_mapping_id, source_column);

-- Also ensure unique target column per table mapping
CREATE UNIQUE INDEX IF NOT EXISTS idx_column_mappings_target_unique
ON column_mappings(table_mapping_id, target_column);

-- alert_rules: Ensure unique alert rule names
CREATE UNIQUE INDEX IF NOT EXISTS idx_alert_rules_name
ON alert_rules(name);

-- initial_load_job_tables: Ensure no duplicate table mappings per job
CREATE UNIQUE INDEX IF NOT EXISTS idx_initial_load_job_tables_unique
ON initial_load_job_tables(job_id, table_mapping_id);

-- cdc_jobs: Ensure unique connector names
CREATE UNIQUE INDEX IF NOT EXISTS idx_cdc_jobs_connector_name_unique
ON cdc_jobs(connector_name)
WHERE connector_name IS NOT NULL;

-- cdc_jobs: Ensure unique sink connector names
CREATE UNIQUE INDEX IF NOT EXISTS idx_cdc_jobs_sink_connector_name_unique
ON cdc_jobs(sink_connector_name)
WHERE sink_connector_name IS NOT NULL;

-- cdc_jobs: Ensure unique Debezium server IDs
CREATE UNIQUE INDEX IF NOT EXISTS idx_cdc_jobs_debezium_server_id_unique
ON cdc_jobs(debezium_server_id)
WHERE debezium_server_id IS NOT NULL;

-- initial_load_jobs: Ensure unique Debezium server IDs
CREATE UNIQUE INDEX IF NOT EXISTS idx_initial_load_jobs_debezium_server_id_unique
ON initial_load_jobs(debezium_server_id)
WHERE debezium_server_id IS NOT NULL;

-- =============================================================================
-- 4. ADD PERFORMANCE INDEXES
-- =============================================================================

-- Users table: Index on role and is_active for filtering
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_is_active ON users(is_active);
CREATE INDEX IF NOT EXISTS idx_users_role_active ON users(role, is_active) WHERE is_active = true;

-- source_connections: Index on created_by for filtering by user
CREATE INDEX IF NOT EXISTS idx_source_connections_created_by ON source_connections(created_by);
CREATE INDEX IF NOT EXISTS idx_source_connections_name ON source_connections(name);

-- target_connections: Index on created_by and db_type
CREATE INDEX IF NOT EXISTS idx_target_connections_created_by ON target_connections(created_by);
CREATE INDEX IF NOT EXISTS idx_target_connections_db_type ON target_connections(db_type);
CREATE INDEX IF NOT EXISTS idx_target_connections_name ON target_connections(name);

-- table_mappings: Index on is_active for filtering active mappings
CREATE INDEX IF NOT EXISTS idx_table_mappings_is_active ON table_mappings(is_active);
CREATE INDEX IF NOT EXISTS idx_table_mappings_created_by ON table_mappings(created_by);
CREATE INDEX IF NOT EXISTS idx_table_mappings_name ON table_mappings(name);

-- column_mappings: Index on is_primary_key for faster lookups
CREATE INDEX IF NOT EXISTS idx_column_mappings_is_pk ON column_mappings(table_mapping_id, is_primary_key)
WHERE is_primary_key = true;

-- initial_load_jobs: Additional indexes
CREATE INDEX IF NOT EXISTS idx_initial_load_jobs_source ON initial_load_jobs(source_connection_id);
CREATE INDEX IF NOT EXISTS idx_initial_load_jobs_target ON initial_load_jobs(target_connection_id);
CREATE INDEX IF NOT EXISTS idx_initial_load_jobs_created_by ON initial_load_jobs(created_by);
CREATE INDEX IF NOT EXISTS idx_initial_load_jobs_status_created ON initial_load_jobs(status, created_at DESC);

-- initial_load_job_tables: Index on status and table_mapping_id
CREATE INDEX IF NOT EXISTS idx_initial_load_job_tables_status ON initial_load_job_tables(status);
CREATE INDEX IF NOT EXISTS idx_initial_load_job_tables_mapping ON initial_load_job_tables(table_mapping_id);

-- cdc_jobs: Index on created_by
CREATE INDEX IF NOT EXISTS idx_cdc_jobs_created_by ON cdc_jobs(created_by);
CREATE INDEX IF NOT EXISTS idx_cdc_jobs_status_started ON cdc_jobs(status, started_at DESC);

-- cdc_metrics: Additional indexes for time-series queries
CREATE INDEX IF NOT EXISTS idx_cdc_metrics_timestamp ON cdc_metrics(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_cdc_metrics_errors ON cdc_metrics(cdc_job_id, timestamp DESC)
WHERE errors_count > 0;

-- audit_logs: Additional indexes for common queries
CREATE INDEX IF NOT EXISTS idx_audit_logs_user_created ON audit_logs(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action);
CREATE INDEX IF NOT EXISTS idx_audit_logs_entity_created ON audit_logs(entity_type, created_at DESC);

-- alert_rules: Index on created_by
CREATE INDEX IF NOT EXISTS idx_alert_rules_created_by ON alert_rules(created_by);
CREATE INDEX IF NOT EXISTS idx_alert_rules_rule_type ON alert_rules(rule_type, is_active)
WHERE is_active = true;

-- alert_history: Additional indexes
CREATE INDEX IF NOT EXISTS idx_alert_history_severity ON alert_history(severity, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_alert_history_rule_id ON alert_history(alert_rule_id, created_at DESC);

-- job_progress: Additional indexes for monitoring
CREATE INDEX IF NOT EXISTS idx_job_progress_job_table ON job_progress(job_id, table_name);
CREATE INDEX IF NOT EXISTS idx_job_progress_status_type ON job_progress(status, job_type);
CREATE INDEX IF NOT EXISTS idx_job_progress_updated ON job_progress(last_updated_at DESC);

-- =============================================================================
-- 5. ADD FOREIGN KEY CONSTRAINTS (if missing)
-- =============================================================================

-- cdc_jobs: Add foreign keys for source and target connections (from migration 000002)
-- These might already exist, so we'll check with conditional logic
DO $$
BEGIN
    -- Add foreign key for source_connection_id if it doesn't exist
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_cdc_jobs_source_connection'
        AND table_name = 'cdc_jobs'
    ) THEN
        ALTER TABLE cdc_jobs
        ADD CONSTRAINT fk_cdc_jobs_source_connection
        FOREIGN KEY (source_connection_id) REFERENCES source_connections(id) ON DELETE CASCADE;
    END IF;

    -- Add foreign key for target_connection_id if it doesn't exist
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_cdc_jobs_target_connection'
        AND table_name = 'cdc_jobs'
    ) THEN
        ALTER TABLE cdc_jobs
        ADD CONSTRAINT fk_cdc_jobs_target_connection
        FOREIGN KEY (target_connection_id) REFERENCES target_connections(id) ON DELETE CASCADE;
    END IF;
END $$;

-- =============================================================================
-- 6. ADD COMMENTS FOR DOCUMENTATION
-- =============================================================================

COMMENT ON CONSTRAINT chk_users_role ON users IS 'Valid user roles: admin, user, viewer';
COMMENT ON CONSTRAINT chk_source_connections_status ON source_connections IS 'Valid connection status values';
COMMENT ON CONSTRAINT chk_target_connections_status ON target_connections IS 'Valid connection status values';
COMMENT ON CONSTRAINT chk_target_connections_db_type ON target_connections IS 'Valid database types: postgresql, mysql, sqlserver';
COMMENT ON CONSTRAINT chk_target_connections_port ON target_connections IS 'Valid port range: 1-65535';
COMMENT ON CONSTRAINT chk_initial_load_jobs_status ON initial_load_jobs IS 'Valid job status values';
COMMENT ON CONSTRAINT chk_initial_load_jobs_counts ON initial_load_jobs IS 'Completed tables cannot exceed total tables';
COMMENT ON CONSTRAINT chk_initial_load_jobs_rows ON initial_load_jobs IS 'Processed rows cannot exceed total rows';
COMMENT ON CONSTRAINT chk_cdc_jobs_status ON cdc_jobs IS 'Valid CDC job status values';
COMMENT ON CONSTRAINT chk_alert_rules_rule_type ON alert_rules IS 'Valid alert rule types';
COMMENT ON CONSTRAINT chk_alert_history_severity ON alert_history IS 'Valid severity levels';
