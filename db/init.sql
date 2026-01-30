-- Initialize 400Stream Database
-- This script runs when the PostgreSQL container starts

-- Create database if not exists (handled by POSTGRES_DB env var)
-- Just ensure extensions are available

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Insert default admin user (password: admin123)
-- In production, change this immediately!
INSERT INTO users (email, password_hash, name, role, is_active)
VALUES (
    'admin@400stream.local',
    '$2a$10$bQtK1dJ/0TVcO3h9jUtsL.KrXv4P9K72g/8UKx0TBIoww8kPceEGm', -- admin123
    'Admin User',
    'admin',
    true
) ON CONFLICT (email) DO NOTHING;
