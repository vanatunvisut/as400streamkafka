-- Rollback: Initial Schema
-- Version: 000001

DROP TRIGGER IF EXISTS update_table_mappings_updated_at ON table_mappings;
DROP TRIGGER IF EXISTS update_target_connections_updated_at ON target_connections;
DROP TRIGGER IF EXISTS update_source_connections_updated_at ON source_connections;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS alert_history;
DROP TABLE IF EXISTS alert_rules;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS cdc_metrics;
DROP TABLE IF EXISTS cdc_jobs;
DROP TABLE IF EXISTS initial_load_job_tables;
DROP TABLE IF EXISTS initial_load_jobs;
DROP TABLE IF EXISTS column_mappings;
DROP TABLE IF EXISTS table_mappings;
DROP TABLE IF EXISTS target_connections;
DROP TABLE IF EXISTS source_connections;
DROP TABLE IF EXISTS users;

DROP EXTENSION IF EXISTS "uuid-ossp";
