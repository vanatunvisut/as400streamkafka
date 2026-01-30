-- Remove sink_connector_name column from cdc_jobs table
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS sink_connector_name;
