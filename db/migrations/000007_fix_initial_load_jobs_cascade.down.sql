-- Rollback: Remove CASCADE from initial_load_jobs foreign keys
-- Note: This restores the original behavior (no cascade), which may cause issues

-- Drop CASCADE constraints and recreate without CASCADE
DO $$
BEGIN
    -- Drop the CASCADE constraint for source_connection_id
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_initial_load_jobs_source_connection'
        AND table_name = 'initial_load_jobs'
    ) THEN
        ALTER TABLE initial_load_jobs DROP CONSTRAINT fk_initial_load_jobs_source_connection;
    END IF;

    -- Recreate without CASCADE (original behavior)
    ALTER TABLE initial_load_jobs
    ADD CONSTRAINT initial_load_jobs_source_connection_id_fkey
    FOREIGN KEY (source_connection_id) REFERENCES source_connections(id);
END $$;

DO $$
BEGIN
    -- Drop the CASCADE constraint for target_connection_id
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_initial_load_jobs_target_connection'
        AND table_name = 'initial_load_jobs'
    ) THEN
        ALTER TABLE initial_load_jobs DROP CONSTRAINT fk_initial_load_jobs_target_connection;
    END IF;

    -- Recreate without CASCADE (original behavior)
    ALTER TABLE initial_load_jobs
    ADD CONSTRAINT initial_load_jobs_target_connection_id_fkey
    FOREIGN KEY (target_connection_id) REFERENCES target_connections(id);
END $$;

DO $$
BEGIN
    -- Drop the CASCADE constraint for table_mapping_id
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_initial_load_job_tables_mapping'
        AND table_name = 'initial_load_job_tables'
    ) THEN
        ALTER TABLE initial_load_job_tables DROP CONSTRAINT fk_initial_load_job_tables_mapping;
    END IF;

    -- Recreate without CASCADE (original behavior)
    ALTER TABLE initial_load_job_tables
    ADD CONSTRAINT initial_load_job_tables_table_mapping_id_fkey
    FOREIGN KEY (table_mapping_id) REFERENCES table_mappings(id);
END $$;
