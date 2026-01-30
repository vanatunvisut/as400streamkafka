-- Migration: 400Stream Schema Rollback
-- Version: 000010
-- Purpose: Rollback to DataSync schema with target database support

-- =============================================================================
-- 1. RECREATE TARGET_CONNECTIONS TABLE
-- =============================================================================

CREATE TABLE IF NOT EXISTS target_connections (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    db_type VARCHAR(50) NOT NULL,
    host VARCHAR(255) NOT NULL,
    port INTEGER NOT NULL,
    database_name VARCHAR(100) NOT NULL,
    schema_name VARCHAR(100),
    username VARCHAR(100) NOT NULL,
    password_encrypted TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'unknown',
    last_health_check TIMESTAMP WITH TIME ZONE,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Recreate target_connections indexes
CREATE INDEX IF NOT EXISTS idx_target_connections_status ON target_connections(status);
CREATE INDEX IF NOT EXISTS idx_target_connections_created_by ON target_connections(created_by);
CREATE INDEX IF NOT EXISTS idx_target_connections_db_type ON target_connections(db_type);
CREATE INDEX IF NOT EXISTS idx_target_connections_name ON target_connections(name);

CREATE UNIQUE INDEX IF NOT EXISTS idx_target_connections_name_user
ON target_connections(name, created_by)
WHERE created_by IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_target_connections_name_system
ON target_connections(name)
WHERE created_by IS NULL;

-- Add updated_at trigger
DROP TRIGGER IF EXISTS update_target_connections_updated_at ON target_connections;
CREATE TRIGGER update_target_connections_updated_at
    BEFORE UPDATE ON target_connections
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- =============================================================================
-- 2. RECREATE TABLE_MAPPINGS TABLE
-- =============================================================================

CREATE TABLE IF NOT EXISTS table_mappings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    source_connection_id UUID NOT NULL REFERENCES source_connections(id) ON DELETE CASCADE,
    target_connection_id UUID NOT NULL REFERENCES target_connections(id) ON DELETE CASCADE,
    source_table VARCHAR(100) NOT NULL,
    target_table VARCHAR(100) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Recreate table_mappings indexes
CREATE INDEX IF NOT EXISTS idx_table_mappings_source ON table_mappings(source_connection_id);
CREATE INDEX IF NOT EXISTS idx_table_mappings_target ON table_mappings(target_connection_id);
CREATE INDEX IF NOT EXISTS idx_table_mappings_is_active ON table_mappings(is_active);
CREATE INDEX IF NOT EXISTS idx_table_mappings_created_by ON table_mappings(created_by);
CREATE INDEX IF NOT EXISTS idx_table_mappings_name ON table_mappings(name);

CREATE UNIQUE INDEX IF NOT EXISTS idx_table_mappings_name_user
ON table_mappings(name, created_by)
WHERE created_by IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_table_mappings_name_system
ON table_mappings(name)
WHERE created_by IS NULL;

-- Add updated_at trigger
DROP TRIGGER IF EXISTS update_table_mappings_updated_at ON table_mappings;
CREATE TRIGGER update_table_mappings_updated_at
    BEFORE UPDATE ON table_mappings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- =============================================================================
-- 3. RECREATE COLUMN_MAPPINGS TABLE
-- =============================================================================

CREATE TABLE IF NOT EXISTS column_mappings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    table_mapping_id UUID NOT NULL REFERENCES table_mappings(id) ON DELETE CASCADE,
    source_column VARCHAR(100) NOT NULL,
    source_data_type VARCHAR(50) NOT NULL,
    target_column VARCHAR(100) NOT NULL,
    target_data_type VARCHAR(50) NOT NULL,
    transformation_rule JSONB,
    is_primary_key BOOLEAN DEFAULT false,
    ordinal_position INTEGER NOT NULL
);

-- Recreate column_mappings indexes
CREATE INDEX IF NOT EXISTS idx_column_mappings_table ON column_mappings(table_mapping_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_column_mappings_unique ON column_mappings(table_mapping_id, source_column);
CREATE UNIQUE INDEX IF NOT EXISTS idx_column_mappings_target_unique ON column_mappings(table_mapping_id, target_column);
CREATE INDEX IF NOT EXISTS idx_column_mappings_is_pk ON column_mappings(table_mapping_id, is_primary_key) WHERE is_primary_key = true;

-- =============================================================================
-- 4. RECREATE INITIAL_LOAD_JOB_TABLES TABLE
-- =============================================================================

CREATE TABLE IF NOT EXISTS initial_load_job_tables (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    job_id UUID NOT NULL REFERENCES initial_load_jobs(id) ON DELETE CASCADE,
    table_mapping_id UUID NOT NULL REFERENCES table_mappings(id),
    status VARCHAR(20) DEFAULT 'pending',
    total_rows BIGINT DEFAULT 0,
    processed_rows BIGINT DEFAULT 0,
    last_processed_key TEXT,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    error_message TEXT
);

-- Recreate initial_load_job_tables indexes
CREATE INDEX IF NOT EXISTS idx_initial_load_job_tables_status ON initial_load_job_tables(status);
CREATE INDEX IF NOT EXISTS idx_initial_load_job_tables_mapping ON initial_load_job_tables(table_mapping_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_initial_load_job_tables_unique ON initial_load_job_tables(job_id, table_mapping_id);

-- =============================================================================
-- 5. ADD BACK REMOVED COLUMNS TO CDC_JOBS
-- =============================================================================

ALTER TABLE cdc_jobs ADD COLUMN IF NOT EXISTS target_connection_id UUID REFERENCES target_connections(id);
ALTER TABLE cdc_jobs ADD COLUMN IF NOT EXISTS table_mapping_id UUID REFERENCES table_mappings(id);
ALTER TABLE cdc_jobs ADD COLUMN IF NOT EXISTS sink_connector_name VARCHAR(255);

-- Recreate cdc_jobs indexes
CREATE INDEX IF NOT EXISTS idx_cdc_jobs_target_connection ON cdc_jobs(target_connection_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_cdc_jobs_sink_connector_name_unique ON cdc_jobs(sink_connector_name) WHERE sink_connector_name IS NOT NULL;

-- =============================================================================
-- 6. ADD BACK REMOVED COLUMNS TO INITIAL_LOAD_JOBS
-- =============================================================================

ALTER TABLE initial_load_jobs ADD COLUMN IF NOT EXISTS target_connection_id UUID REFERENCES target_connections(id);

-- Recreate initial_load_jobs indexes
CREATE INDEX IF NOT EXISTS idx_initial_load_jobs_target ON initial_load_jobs(target_connection_id);

-- =============================================================================
-- 7. REMOVE STREAM_ID COLUMNS
-- =============================================================================

-- Drop indexes first
DROP INDEX IF EXISTS idx_cdc_jobs_stream_id;
DROP INDEX IF EXISTS idx_initial_load_jobs_stream_id;

-- Drop stream_id columns
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS stream_id;
ALTER TABLE initial_load_jobs DROP COLUMN IF EXISTS stream_id;

-- =============================================================================
-- 8. DROP STREAMS TABLE
-- =============================================================================

DROP INDEX IF EXISTS idx_streams_source_connection;
DROP INDEX IF EXISTS idx_streams_is_active;
DROP INDEX IF EXISTS idx_streams_created_by;
DROP INDEX IF EXISTS idx_streams_name;
DROP INDEX IF EXISTS idx_streams_kafka_topic;
DROP INDEX IF EXISTS idx_streams_name_user;
DROP INDEX IF EXISTS idx_streams_name_system;

DROP TABLE IF EXISTS streams CASCADE;
