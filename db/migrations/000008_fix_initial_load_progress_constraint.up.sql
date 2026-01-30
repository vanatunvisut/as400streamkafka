-- Fix the initial_load_jobs rows constraint to allow total_rows = 0 (unknown)
-- during active loading. Previously, processed_rows <= total_rows prevented
-- progress updates when total_rows hadn't been set yet.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'chk_initial_load_jobs_rows'
        AND table_name = 'initial_load_jobs'
    ) THEN
        ALTER TABLE initial_load_jobs
        DROP CONSTRAINT chk_initial_load_jobs_rows;
    END IF;

    ALTER TABLE initial_load_jobs
    ADD CONSTRAINT chk_initial_load_jobs_rows
    CHECK (processed_rows >= 0 AND (total_rows = 0 OR processed_rows <= total_rows));
END $$;
