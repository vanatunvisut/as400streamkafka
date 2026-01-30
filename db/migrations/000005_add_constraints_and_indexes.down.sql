-- Rollback: Add Database Constraints and Indexes
-- Version: 000005
-- Purpose: Rollback constraints and indexes added in 000005_add_constraints_and_indexes.up.sql

-- =============================================================================
-- 1. DROP PERFORMANCE INDEXES
-- =============================================================================

DROP INDEX IF EXISTS idx_job_progress_updated;
DROP INDEX IF EXISTS idx_job_progress_status_type;
DROP INDEX IF EXISTS idx_job_progress_job_table;
DROP INDEX IF EXISTS idx_alert_history_rule_id;
DROP INDEX IF EXISTS idx_alert_history_severity;
DROP INDEX IF EXISTS idx_alert_rules_rule_type;
DROP INDEX IF EXISTS idx_alert_rules_created_by;
DROP INDEX IF EXISTS idx_audit_logs_entity_created;
DROP INDEX IF EXISTS idx_audit_logs_action;
DROP INDEX IF EXISTS idx_audit_logs_user_created;
DROP INDEX IF EXISTS idx_cdc_metrics_errors;
DROP INDEX IF EXISTS idx_cdc_metrics_timestamp;
DROP INDEX IF EXISTS idx_cdc_jobs_status_started;
DROP INDEX IF EXISTS idx_cdc_jobs_created_by;
DROP INDEX IF EXISTS idx_initial_load_job_tables_mapping;
DROP INDEX IF EXISTS idx_initial_load_job_tables_status;
DROP INDEX IF EXISTS idx_initial_load_jobs_status_created;
DROP INDEX IF EXISTS idx_initial_load_jobs_created_by;
DROP INDEX IF EXISTS idx_initial_load_jobs_target;
DROP INDEX IF EXISTS idx_initial_load_jobs_source;
DROP INDEX IF EXISTS idx_column_mappings_is_pk;
DROP INDEX IF EXISTS idx_table_mappings_name;
DROP INDEX IF EXISTS idx_table_mappings_created_by;
DROP INDEX IF EXISTS idx_table_mappings_is_active;
DROP INDEX IF EXISTS idx_target_connections_name;
DROP INDEX IF EXISTS idx_target_connections_db_type;
DROP INDEX IF EXISTS idx_target_connections_created_by;
DROP INDEX IF EXISTS idx_source_connections_name;
DROP INDEX IF EXISTS idx_source_connections_created_by;
DROP INDEX IF EXISTS idx_users_role_active;
DROP INDEX IF EXISTS idx_users_is_active;
DROP INDEX IF EXISTS idx_users_role;

-- =============================================================================
-- 2. DROP UNIQUE INDEXES/CONSTRAINTS
-- =============================================================================

DROP INDEX IF EXISTS idx_initial_load_jobs_debezium_server_id_unique;
DROP INDEX IF EXISTS idx_cdc_jobs_debezium_server_id_unique;
DROP INDEX IF EXISTS idx_cdc_jobs_sink_connector_name_unique;
DROP INDEX IF EXISTS idx_cdc_jobs_connector_name_unique;
DROP INDEX IF EXISTS idx_initial_load_job_tables_unique;
DROP INDEX IF EXISTS idx_alert_rules_name;
DROP INDEX IF EXISTS idx_column_mappings_target_unique;
DROP INDEX IF EXISTS idx_column_mappings_unique;
DROP INDEX IF EXISTS idx_table_mappings_name_system;
DROP INDEX IF EXISTS idx_table_mappings_name_user;
DROP INDEX IF EXISTS idx_target_connections_name_system;
DROP INDEX IF EXISTS idx_target_connections_name_user;
DROP INDEX IF EXISTS idx_source_connections_name_system;
DROP INDEX IF EXISTS idx_source_connections_name_user;

-- =============================================================================
-- 3. DROP CHECK CONSTRAINTS
-- =============================================================================

ALTER TABLE job_progress DROP CONSTRAINT IF EXISTS chk_job_progress_rows;
ALTER TABLE job_progress DROP CONSTRAINT IF EXISTS chk_job_progress_job_type;
ALTER TABLE job_progress DROP CONSTRAINT IF EXISTS chk_job_progress_status;
ALTER TABLE alert_history DROP CONSTRAINT IF EXISTS chk_alert_history_severity;
ALTER TABLE alert_rules DROP CONSTRAINT IF EXISTS chk_alert_rules_rule_type;
ALTER TABLE cdc_jobs DROP CONSTRAINT IF EXISTS chk_cdc_jobs_status;
ALTER TABLE initial_load_job_tables DROP CONSTRAINT IF EXISTS chk_initial_load_job_tables_rows;
ALTER TABLE initial_load_job_tables DROP CONSTRAINT IF EXISTS chk_initial_load_job_tables_status;
ALTER TABLE initial_load_jobs DROP CONSTRAINT IF EXISTS chk_initial_load_jobs_rows;
ALTER TABLE initial_load_jobs DROP CONSTRAINT IF EXISTS chk_initial_load_jobs_counts;
ALTER TABLE initial_load_jobs DROP CONSTRAINT IF EXISTS chk_initial_load_jobs_status;
ALTER TABLE target_connections DROP CONSTRAINT IF EXISTS chk_target_connections_port;
ALTER TABLE target_connections DROP CONSTRAINT IF EXISTS chk_target_connections_db_type;
ALTER TABLE target_connections DROP CONSTRAINT IF EXISTS chk_target_connections_status;
ALTER TABLE source_connections DROP CONSTRAINT IF EXISTS chk_source_connections_status;
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_role;

-- =============================================================================
-- 4. DROP FOREIGN KEY CONSTRAINTS
-- =============================================================================

ALTER TABLE cdc_jobs DROP CONSTRAINT IF EXISTS fk_cdc_jobs_target_connection;
ALTER TABLE cdc_jobs DROP CONSTRAINT IF EXISTS fk_cdc_jobs_source_connection;

-- =============================================================================
-- 5. REMOVE NOT NULL CONSTRAINTS
-- =============================================================================
-- Note: We can't easily revert NOT NULL constraints without knowing the original state.
-- In a production system, you should:
-- 1. Keep the NOT NULL constraints (safer)
-- 2. Or manually verify and remove them if absolutely necessary
--
-- For this migration, we'll keep the NOT NULL constraints intact on rollback
-- as they represent data integrity requirements that should be maintained.
--
-- If you need to rollback NOT NULL constraints, add them here manually:
-- ALTER TABLE table_name ALTER COLUMN column_name DROP NOT NULL;

-- Example (commented out - uncomment only if you need to revert):
-- ALTER TABLE source_connections ALTER COLUMN name DROP NOT NULL;
-- ALTER TABLE source_connections ALTER COLUMN host DROP NOT NULL;
-- ALTER TABLE source_connections ALTER COLUMN library DROP NOT NULL;
-- ALTER TABLE source_connections ALTER COLUMN username DROP NOT NULL;
-- ALTER TABLE source_connections ALTER COLUMN password_encrypted DROP NOT NULL;
--
-- ALTER TABLE target_connections ALTER COLUMN name DROP NOT NULL;
-- ALTER TABLE target_connections ALTER COLUMN db_type DROP NOT NULL;
-- ALTER TABLE target_connections ALTER COLUMN host DROP NOT NULL;
-- ALTER TABLE target_connections ALTER COLUMN port DROP NOT NULL;
-- ALTER TABLE target_connections ALTER COLUMN database_name DROP NOT NULL;
-- ALTER TABLE target_connections ALTER COLUMN username DROP NOT NULL;
-- ALTER TABLE target_connections ALTER COLUMN password_encrypted DROP NOT NULL;
--
-- ALTER TABLE table_mappings ALTER COLUMN name DROP NOT NULL;
-- ALTER TABLE table_mappings ALTER COLUMN source_connection_id DROP NOT NULL;
-- ALTER TABLE table_mappings ALTER COLUMN target_connection_id DROP NOT NULL;
-- ALTER TABLE table_mappings ALTER COLUMN source_table DROP NOT NULL;
-- ALTER TABLE table_mappings ALTER COLUMN target_table DROP NOT NULL;
--
-- ALTER TABLE column_mappings ALTER COLUMN table_mapping_id DROP NOT NULL;
-- ALTER TABLE column_mappings ALTER COLUMN source_column DROP NOT NULL;
-- ALTER TABLE column_mappings ALTER COLUMN source_data_type DROP NOT NULL;
-- ALTER TABLE column_mappings ALTER COLUMN target_column DROP NOT NULL;
-- ALTER TABLE column_mappings ALTER COLUMN target_data_type DROP NOT NULL;
-- ALTER TABLE column_mappings ALTER COLUMN ordinal_position DROP NOT NULL;
--
-- ALTER TABLE initial_load_jobs ALTER COLUMN source_connection_id DROP NOT NULL;
-- ALTER TABLE initial_load_jobs ALTER COLUMN target_connection_id DROP NOT NULL;
--
-- ALTER TABLE cdc_jobs ALTER COLUMN table_mapping_id DROP NOT NULL;
--
-- ALTER TABLE audit_logs ALTER COLUMN action DROP NOT NULL;
-- ALTER TABLE audit_logs ALTER COLUMN entity_type DROP NOT NULL;
--
-- ALTER TABLE alert_rules ALTER COLUMN name DROP NOT NULL;
-- ALTER TABLE alert_rules ALTER COLUMN rule_type DROP NOT NULL;
-- ALTER TABLE alert_rules ALTER COLUMN condition DROP NOT NULL;
--
-- ALTER TABLE alert_history ALTER COLUMN severity DROP NOT NULL;
-- ALTER TABLE alert_history ALTER COLUMN message DROP NOT NULL;
--
-- ALTER TABLE job_progress ALTER COLUMN job_id DROP NOT NULL;
-- ALTER TABLE job_progress ALTER COLUMN job_type DROP NOT NULL;
-- ALTER TABLE job_progress ALTER COLUMN table_name DROP NOT NULL;
