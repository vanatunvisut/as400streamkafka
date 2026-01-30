-- DataSync Database Schema
-- PostgreSQL

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- =============================================================================
-- Users & Authentication
-- =============================================================================

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    role VARCHAR(20) DEFAULT 'user' CHECK (role IN ('admin', 'user', 'viewer')),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);

-- =============================================================================
-- Source Connections (AS/400)
-- =============================================================================

CREATE TABLE source_connections (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    host VARCHAR(255) NOT NULL,
    port INTEGER DEFAULT 446,
    library VARCHAR(100) NOT NULL,
    username VARCHAR(100) NOT NULL,
    password_encrypted TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'unknown' CHECK (status IN ('online', 'offline', 'error', 'unknown')),
    last_health_check TIMESTAMP WITH TIME ZONE,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_source_connections_status ON source_connections(status);

-- =============================================================================
-- Target Connections
-- =============================================================================

CREATE TABLE target_connections (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    db_type VARCHAR(50) NOT NULL CHECK (db_type IN ('postgresql', 'mysql', 'sqlserver')),
    host VARCHAR(255) NOT NULL,
    port INTEGER NOT NULL,
    database_name VARCHAR(100) NOT NULL,
    schema_name VARCHAR(100),
    username VARCHAR(100) NOT NULL,
    password_encrypted TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'unknown' CHECK (status IN ('online', 'offline', 'error', 'unknown')),
    last_health_check TIMESTAMP WITH TIME ZONE,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_target_connections_status ON target_connections(status);

-- =============================================================================
-- Table Mappings
-- =============================================================================

CREATE TABLE table_mappings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    source_connection_id UUID NOT NULL REFERENCES source_connections(id) ON DELETE CASCADE,
    target_connection_id UUID NOT NULL REFERENCES target_connections(id) ON DELETE CASCADE,
    source_table VARCHAR(100) NOT NULL,
    target_table VARCHAR(100) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(source_connection_id, source_table, target_connection_id, target_table)
);

CREATE INDEX idx_table_mappings_source ON table_mappings(source_connection_id);
CREATE INDEX idx_table_mappings_target ON table_mappings(target_connection_id);

-- =============================================================================
-- Column Mappings
-- =============================================================================

CREATE TABLE column_mappings (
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

CREATE INDEX idx_column_mappings_table ON column_mappings(table_mapping_id);

-- =============================================================================
-- Initial Load Jobs
-- =============================================================================

CREATE TABLE initial_load_jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'paused', 'completed', 'failed', 'cancelled')),
    source_connection_id UUID NOT NULL REFERENCES source_connections(id),
    target_connection_id UUID NOT NULL REFERENCES target_connections(id),
    config JSONB DEFAULT '{}',
    total_tables INTEGER DEFAULT 0,
    completed_tables INTEGER DEFAULT 0,
    total_rows BIGINT DEFAULT 0,
    processed_rows BIGINT DEFAULT 0,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    error_message TEXT,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_initial_load_jobs_status ON initial_load_jobs(status);
CREATE INDEX idx_initial_load_jobs_created ON initial_load_jobs(created_at DESC);

-- =============================================================================
-- Initial Load Job Tables
-- =============================================================================

CREATE TABLE initial_load_job_tables (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    job_id UUID NOT NULL REFERENCES initial_load_jobs(id) ON DELETE CASCADE,
    table_mapping_id UUID NOT NULL REFERENCES table_mappings(id),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'paused', 'completed', 'failed', 'skipped')),
    total_rows BIGINT DEFAULT 0,
    processed_rows BIGINT DEFAULT 0,
    last_processed_key TEXT,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    error_message TEXT
);

CREATE INDEX idx_initial_load_job_tables_job ON initial_load_job_tables(job_id);

-- =============================================================================
-- CDC Jobs
-- =============================================================================

CREATE TABLE cdc_jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100),
    status VARCHAR(20) DEFAULT 'stopped' CHECK (status IN ('stopped', 'running', 'paused', 'error')),
    table_mapping_id UUID NOT NULL REFERENCES table_mappings(id),
    journal_name VARCHAR(100),
    journal_library VARCHAR(100),
    last_journal_position TEXT,
    started_at TIMESTAMP WITH TIME ZONE,
    stopped_at TIMESTAMP WITH TIME ZONE,
    error_message TEXT,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_cdc_jobs_status ON cdc_jobs(status);
CREATE INDEX idx_cdc_jobs_mapping ON cdc_jobs(table_mapping_id);

-- =============================================================================
-- CDC Metrics (Time-series)
-- =============================================================================

CREATE TABLE cdc_metrics (
    id BIGSERIAL PRIMARY KEY,
    cdc_job_id UUID NOT NULL REFERENCES cdc_jobs(id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    lag_ms INTEGER DEFAULT 0,
    inserts_count INTEGER DEFAULT 0,
    updates_count INTEGER DEFAULT 0,
    deletes_count INTEGER DEFAULT 0,
    errors_count INTEGER DEFAULT 0
);

CREATE INDEX idx_cdc_metrics_job_time ON cdc_metrics(cdc_job_id, timestamp DESC);

-- Partition by time for better performance (optional, for production)
-- CREATE INDEX idx_cdc_metrics_time ON cdc_metrics(timestamp DESC);

-- =============================================================================
-- Audit Logs
-- =============================================================================

CREATE TABLE audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    action VARCHAR(50) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id UUID,
    details JSONB,
    ip_address INET,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_audit_logs_user ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX idx_audit_logs_created ON audit_logs(created_at DESC);

-- =============================================================================
-- Alert Rules
-- =============================================================================

CREATE TABLE alert_rules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    rule_type VARCHAR(50) NOT NULL CHECK (rule_type IN ('lag_threshold', 'error_rate', 'connection_down', 'job_failed')),
    condition JSONB NOT NULL,
    notification_channels JSONB DEFAULT '[]',
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_alert_rules_active ON alert_rules(is_active) WHERE is_active = true;

-- =============================================================================
-- Alert History
-- =============================================================================

CREATE TABLE alert_history (
    id BIGSERIAL PRIMARY KEY,
    alert_rule_id UUID REFERENCES alert_rules(id) ON DELETE SET NULL,
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('info', 'warning', 'critical')),
    message TEXT NOT NULL,
    details JSONB,
    acknowledged BOOLEAN DEFAULT false,
    acknowledged_by UUID REFERENCES users(id),
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_alert_history_unack ON alert_history(acknowledged) WHERE acknowledged = false;
CREATE INDEX idx_alert_history_created ON alert_history(created_at DESC);

-- =============================================================================
-- Functions & Triggers
-- =============================================================================

-- Auto-update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply trigger to relevant tables
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_source_connections_updated_at
    BEFORE UPDATE ON source_connections
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_target_connections_updated_at
    BEFORE UPDATE ON target_connections
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_table_mappings_updated_at
    BEFORE UPDATE ON table_mappings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
