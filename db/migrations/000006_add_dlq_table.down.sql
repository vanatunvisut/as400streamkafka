-- Drop DLQ metrics table
DROP TABLE IF EXISTS cdc_dlq_metrics;

-- Remove retry statistics columns from CDC jobs
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS dlq_count;
ALTER TABLE cdc_jobs DROP COLUMN IF EXISTS retry_count;

-- Drop DLQ table
DROP TABLE IF EXISTS cdc_dlq;
