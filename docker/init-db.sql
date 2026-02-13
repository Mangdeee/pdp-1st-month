-- Initialize databases for Task Manager
-- This script runs when the PostgreSQL container starts for the first time

-- Create test database for integration tests
CREATE DATABASE testdb;
GRANT ALL PRIVILEGES ON DATABASE testdb TO "user";

-- Create tasks table in main database
\c taskdb;

CREATE TABLE IF NOT EXISTS tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at DESC);

-- Create tasks table in test database
\c testdb;

CREATE TABLE IF NOT EXISTS tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for test database
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at DESC);

-- Insert some sample data in main database
\c taskdb;

INSERT INTO tasks (title, description, status) VALUES 
    ('Learn Go Fundamentals', 'Master goroutines, channels, error handling, and Go idioms', 'pending'),
    ('Build Production API', 'Create REST API with proper middleware and database integration', 'in_progress'),
    ('Write Comprehensive Tests', 'Implement unit tests, integration tests, and API testing', 'pending'),
    ('Setup Development Environment', 'Configure debugging, linting, and development best practices', 'completed')
ON CONFLICT DO NOTHING;
