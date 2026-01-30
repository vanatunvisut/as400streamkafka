-- Migration: Initial Schema
-- Version: 000001

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    role VARCHAR(20) DEFAULT 'user' CHECK (role IN ('admin', 'user', 'viewer')),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Source connections table
CREATE TABLE IF NOT EXISTS source_connections (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    host VARCHAR(255) NOT NULL,
    port INTEGER DEFAULT 446,
    library VARCHAR(100) NOT NULL,
    username VARCHAR(100) NOT NULL,
    password_encrypted TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'unknown',
    last_health_check TIMESTAMP WITH TIME ZONE,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Target connections table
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

-- Table mappings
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

-- Column mappings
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

-- Initial load jobs
CREATE TABLE IF NOT EXISTS initial_load_jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100),
    status VARCHAR(20) DEFAULT 'pending',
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

-- Initial load job tables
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

-- CDC jobs
CREATE TABLE IF NOT EXISTS cdc_jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100),
    status VARCHAR(20) DEFAULT 'stopped',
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

-- CDC metrics
CREATE TABLE IF NOT EXISTS cdc_metrics (
    id BIGSERIAL PRIMARY KEY,
    cdc_job_id UUID NOT NULL REFERENCES cdc_jobs(id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    lag_ms INTEGER DEFAULT 0,
    inserts_count INTEGER DEFAULT 0,
    updates_count INTEGER DEFAULT 0,
    deletes_count INTEGER DEFAULT 0,
    errors_count INTEGER DEFAULT 0
);

-- Audit logs
CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    action VARCHAR(50) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id UUID,
    details JSONB,
    ip_address INET,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Alert rules
CREATE TABLE IF NOT EXISTS alert_rules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    rule_type VARCHAR(50) NOT NULL,
    condition JSONB NOT NULL,
    notification_channels JSONB DEFAULT '[]',
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Alert history
CREATE TABLE IF NOT EXISTS alert_history (
    id BIGSERIAL PRIMARY KEY,
    alert_rule_id UUID REFERENCES alert_rules(id) ON DELETE SET NULL,
    severity VARCHAR(20) NOT NULL,
    message TEXT NOT NULL,
    details JSONB,
    acknowledged BOOLEAN DEFAULT false,
    acknowledged_by UUID REFERENCES users(id),
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_source_connections_status ON source_connections(status);
CREATE INDEX IF NOT EXISTS idx_target_connections_status ON target_connections(status);
CREATE INDEX IF NOT EXISTS idx_table_mappings_source ON table_mappings(source_connection_id);
CREATE INDEX IF NOT EXISTS idx_table_mappings_target ON table_mappings(target_connection_id);
CREATE INDEX IF NOT EXISTS idx_column_mappings_table ON column_mappings(table_mapping_id);
CREATE INDEX IF NOT EXISTS idx_initial_load_jobs_status ON initial_load_jobs(status);
CREATE INDEX IF NOT EXISTS idx_cdc_jobs_status ON cdc_jobs(status);
CREATE INDEX IF NOT EXISTS idx_cdc_metrics_job_time ON cdc_metrics(cdc_job_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created ON audit_logs(created_at DESC);

-- Update timestamp function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_source_connections_updated_at ON source_connections;
CREATE TRIGGER update_source_connections_updated_at
    BEFORE UPDATE ON source_connections
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_target_connections_updated_at ON target_connections;
CREATE TRIGGER update_target_connections_updated_at
    BEFORE UPDATE ON target_connections
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_table_mappings_updated_at ON table_mappings;
CREATE TRIGGER update_table_mappings_updated_at
    BEFORE UPDATE ON table_mappings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Insert default admin user
INSERT INTO users (email, password_hash, name, role, is_active)
VALUES (
    'admin@400stream.local',
    '$2a$10$bQtK1dJ/0TVcO3h9jUtsL.KrXv4P9K72g/8UKx0TBIoww8kPceEGm',
    'Admin User',
    'admin',
    true
) ON CONFLICT (email) DO NOTHING;
