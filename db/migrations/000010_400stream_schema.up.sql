-- Migration: 400Stream Schema Transformation
-- Version: 000010
-- Purpose: Transform DataSync into 400Stream by removing target database support
--          and replacing table_mappings with streams

-- =============================================================================
-- 1. CREATE NEW STREAMS TABLE
-- =============================================================================

CREATE TABLE IF NOT EXISTS streams (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    source_connection_id UUID NOT NULL REFERENCES source_connections(id) ON DELETE CASCADE,
    source_table VARCHAR(100) NOT NULL,
    kafka_topic VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(source_connection_id, source_table)
);

-- Create indexes for streams table
CREATE INDEX IF NOT EXISTS idx_streams_source_connection ON streams(source_connection_id);
CREATE INDEX IF NOT EXISTS idx_streams_is_active ON streams(is_active);
CREATE INDEX IF NOT EXISTS idx_streams_created_by ON streams(created_by);
CREATE INDEX IF NOT EXISTS idx_streams_name ON streams(name);
CREATE INDEX IF NOT EXISTS idx_streams_kafka_topic ON streams(kafka_topic);

-- Unique stream names per user
CREATE UNIQUE INDEX IF NOT EXISTS idx_streams_name_user
ON streams(name, created_by)
WHERE created_by IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_streams_name_system
ON streams(name)
WHERE created_by IS NULL;

-- Add CHECK constraint for kafka_topic format
ALTER TABLE streams
ADD CONSTRAINT chk_streams_kafka_topic_format
CHECK (kafka_topic ~ '^[a-zA-Z0-9._-]+$');

-- Add trigger for updated_at
DROP TRIGGER IF EXISTS update_streams_updated_at ON streams;
CREATE TRIGGER update_streams_updated_at
    BEFORE UPDATE ON streams
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE streams IS 'Streams define source table to Kafka topic mappings';
COMMENT ON COLUMN streams.source_table IS 'AS/400 source table name (e.g., MYLIB.ORDERS)';
COMMENT ON COLUMN streams.kafka_topic IS 'Kafka topic for streaming data';

-- =============================================================================
-- 2. ADD STREAM_ID TO CDC_JOBS (before removing old columns)
-- =============================================================================

ALTER TABLE cdc_jobs ADD COLUMN IF NOT EXISTS stream_id UUID REFERENCES streams(id) ON DELETE CASCADE;

-- Create index for stream_id
CREATE INDEX IF NOT EXISTS idx_cdc_jobs_stream_id ON cdc_jobs(stream_id);

-- =============================================================================
-- 3. MODIFY INITIAL_LOAD_JOBS FOR KAFKA-ONLY
-- =============================================================================

-- Add stream_id to initial_load_jobs
ALTER TABLE initial_load_jobs ADD COLUMN IF NOT EXISTS stream_id UUID REFERENCES streams(id) ON DELETE CASCADE;

-- Create index for stream_id
CREATE INDEX IF NOT EXISTS idx_initial_load_jobs_stream_id ON initial_load_jobs(stream_id);

-- =============================================================================
-- 4. DROP FOREIGN KEY CONSTRAINTS REFERENCING TARGET TABLES
-- =============================================================================

-- Drop FK from cdc_jobs to target_connections
ALTER TABLE cdc_jobs DROP CONSTRAINT IF EXISTS fk_cdc_jobs_target_connection;
ALTER TABLE cdc_jobs DROP CONSTRAINT IF EXISTS cdc_jobs_target_connection_id_fkey;

-- Drop FK from cdc_jobs to table_mappings
ALTER TABLE cdc_jobs DROP CONSTRAINT IF EXISTS cdc_jobs_table_mapping_id_fkey;

-- Drop FK from initial_load_jobs to target_connections
ALTER TABLE initial_load_jobs DROP CONSTRAINT IF EXISTS initial_load_jobs_target_connection_id_fkey;

-- Drop FK from initial_load_job_tables to table_mappings
ALTER TABLE initial_load_job_tables DROP CONSTRAINT IF EXISTS initial_load_job_tables_table_mapping_id_fkey;

-- =============================================================================
-- 5. DROP TARGET-RELATED INDEXES
-- =============================================================================

DROP INDEX IF EXISTS idx_target_connections_status;
DROP INDEX IF EXISTS idx_target_connections_created_by;
DROP INDEX IF EXISTS idx_target_connections_db_type;
DROP INDEX IF EXISTS idx_target_connections_name;
DROP INDEX IF EXISTS idx_target_connections_name_user;
DROP INDEX IF EXISTS idx_target_connections_name_system;

DROP INDEX IF EXISTS idx_table_mappings_source;
DROP INDEX IF EXISTS idx_table_mappings_target;
DROP INDEX IF EXISTS idx_table_mappings_is_active;
DROP INDEX IF EXISTS idx_table_mappings_created_by;
DROP INDEX IF EXISTS idx_table_mappings_name;
DROP INDEX IF EXISTS idx_table_mappings_name_user;
DROP INDEX IF EXISTS idx_table_mappings_name_system;

DROP INDEX IF EXISTS idx_column_mappings_table;
DROP INDEX IF EXISTS idx_column_mappings_unique;
DROP INDEX IF EXISTS idx_column_mappings_target_unique;
DROP INDEX IF EXISTS idx_column_mappings_is_pk;

DROP INDEX IF EXISTS idx_initial_load_jobs_target;
DROP INDEX IF EXISTS idx_initial_load_job_tables_mapping;
DROP INDEX IF EXISTS idx_initial_load_job_tables_unique;

DROP INDEX IF EXISTS idx_cdc_jobs_target_connection;
DROP INDEX IF EXISTS idx_cdc_jobs_sink_connector_name_unique;

-- =============================================================================
-- 6. DROP TARGET-RELATED TABLES
-- =============================================================================

-- Drop tables in correct order (dependencies first)
DROP TABLE IF EXISTS column_mappings CASCADE;
DROP TABLE IF EXISTS initial_load_job_tables CASCADE;
DROP TABLE IF EXISTS table_mappings CASCADE;
DROP TABLE IF EXISTS target_connections CASCADE;

-- =============================================================================
-- 7. REMOVE TARGET-RELATED COLUMNS FROM CDC_JOBS
-- =============================================================================

-- Remove target-related columns from cdc_jobs
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS target_connection_id;
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS table_mapping_id;
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS sink_connector_name;

-- =============================================================================
-- 8. REMOVE TARGET-RELATED COLUMNS FROM INITIAL_LOAD_JOBS
-- =============================================================================

-- Remove target-related columns from initial_load_jobs
ALTER TABLE initial_load_jobs DROP COLUMN IF EXISTS target_connection_id;

-- =============================================================================
-- 9. ADD COMMENTS
-- =============================================================================

COMMENT ON COLUMN cdc_jobs.stream_id IS 'Reference to the stream (source table to Kafka topic mapping)';
COMMENT ON COLUMN initial_load_jobs.stream_id IS 'Reference to the stream for initial data load';
