-- Migration: Fix ON DELETE CASCADE for initial_load_jobs table
-- The original schema created foreign keys without CASCADE, causing issues when deleting connections

-- Drop and recreate foreign key for source_connection_id with CASCADE
DO $$
BEGIN
    -- Find and drop the existing constraint (it might have an auto-generated name)
    DECLARE
        constraint_name_var TEXT;
    BEGIN
        SELECT tc.constraint_name INTO constraint_name_var
        FROM information_schema.table_constraints tc
        JOIN information_schema.key_column_usage kcu ON tc.constraint_name = kcu.constraint_name
        WHERE tc.table_name = 'initial_load_jobs'
        AND tc.constraint_type = 'FOREIGN KEY'
        AND kcu.column_name = 'source_connection_id'
        LIMIT 1;

        IF constraint_name_var IS NOT NULL THEN
            EXECUTE 'ALTER TABLE initial_load_jobs DROP CONSTRAINT ' || constraint_name_var;
            RAISE NOTICE 'Dropped constraint: %', constraint_name_var;
        END IF;
    END;

    -- Add new constraint with CASCADE
    ALTER TABLE initial_load_jobs
    ADD CONSTRAINT fk_initial_load_jobs_source_connection
    FOREIGN KEY (source_connection_id) REFERENCES source_connections(id) ON DELETE CASCADE;

    RAISE NOTICE 'Added fk_initial_load_jobs_source_connection with ON DELETE CASCADE';
END $$;

-- Drop and recreate foreign key for target_connection_id with CASCADE
DO $$
BEGIN
    -- Find and drop the existing constraint
    DECLARE
        constraint_name_var TEXT;
    BEGIN
        SELECT tc.constraint_name INTO constraint_name_var
        FROM information_schema.table_constraints tc
        JOIN information_schema.key_column_usage kcu ON tc.constraint_name = kcu.constraint_name
        WHERE tc.table_name = 'initial_load_jobs'
        AND tc.constraint_type = 'FOREIGN KEY'
        AND kcu.column_name = 'target_connection_id'
        LIMIT 1;

        IF constraint_name_var IS NOT NULL THEN
            EXECUTE 'ALTER TABLE initial_load_jobs DROP CONSTRAINT ' || constraint_name_var;
            RAISE NOTICE 'Dropped constraint: %', constraint_name_var;
        END IF;
    END;

    -- Add new constraint with CASCADE
    ALTER TABLE initial_load_jobs
    ADD CONSTRAINT fk_initial_load_jobs_target_connection
    FOREIGN KEY (target_connection_id) REFERENCES target_connections(id) ON DELETE CASCADE;

    RAISE NOTICE 'Added fk_initial_load_jobs_target_connection with ON DELETE CASCADE';
END $$;

-- Also fix initial_load_job_tables -> table_mappings if needed
DO $$
BEGIN
    DECLARE
        constraint_name_var TEXT;
    BEGIN
        SELECT tc.constraint_name INTO constraint_name_var
        FROM information_schema.table_constraints tc
        JOIN information_schema.key_column_usage kcu ON tc.constraint_name = kcu.constraint_name
        WHERE tc.table_name = 'initial_load_job_tables'
        AND tc.constraint_type = 'FOREIGN KEY'
        AND kcu.column_name = 'table_mapping_id'
        LIMIT 1;

        -- Check if it already has CASCADE (we can't easily check this, so we'll just recreate)
        IF constraint_name_var IS NOT NULL THEN
            EXECUTE 'ALTER TABLE initial_load_job_tables DROP CONSTRAINT ' || constraint_name_var;
            RAISE NOTICE 'Dropped constraint: %', constraint_name_var;
        END IF;
    END;

    -- Add new constraint with CASCADE
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_initial_load_job_tables_mapping'
        AND table_name = 'initial_load_job_tables'
    ) THEN
        ALTER TABLE initial_load_job_tables
        ADD CONSTRAINT fk_initial_load_job_tables_mapping
        FOREIGN KEY (table_mapping_id) REFERENCES table_mappings(id) ON DELETE CASCADE;

        RAISE NOTICE 'Added fk_initial_load_job_tables_mapping with ON DELETE CASCADE';
    END IF;
END $$;

-- Add comments
COMMENT ON CONSTRAINT fk_initial_load_jobs_source_connection ON initial_load_jobs IS 'Foreign key to source_connections with CASCADE delete';
COMMENT ON CONSTRAINT fk_initial_load_jobs_target_connection ON initial_load_jobs IS 'Foreign key to target_connections with CASCADE delete';
