-- Add sink_connector_name column to cdc_jobs table for JDBC Sink Connector tracking
ALTER TABLE cdc_jobs ADD COLUMN IF NOT EXISTS sink_connector_name VARCHAR(255);
