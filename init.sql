-- Initialize the task_management database
-- This script runs when the PostgreSQL container starts for the first time

-- Create database if it doesn't exist (this is handled by POSTGRES_DB env var)
-- CREATE DATABASE task_management;

-- Connect to the database
\c task_management;

-- Create extensions if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create a function to generate UUIDs (if not available)
CREATE OR REPLACE FUNCTION gen_random_uuid() RETURNS uuid AS $$
BEGIN
    RETURN uuid_generate_v4();
END;
$$ LANGUAGE plpgsql;

-- The tables will be created by GORM AutoMigrate when the application starts
-- This file can be used for any additional database setup or seed data

-- Example: Insert some initial data (uncomment if needed)
-- INSERT INTO users (id, email, username, password, first_name, last_name, is_active, created_at, updated_at) 
-- VALUES 
--     (gen_random_uuid(), 'admin@example.com', 'admin', '$2a$10$N9qo8uLOickgx2ZMRZoMye.IjdQvOQ0/7xIamKprF9yOXcD8eaXG2', 'Admin', 'User', true, NOW(), NOW())
-- ON CONFLICT (email) DO NOTHING;




