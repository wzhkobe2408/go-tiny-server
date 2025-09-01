-- Create database if not exists
CREATE DATABASE IF NOT EXISTS todo_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Use the database
USE todo_db;

-- Note: Tables will be automatically created by GORM AutoMigrate
-- The application will handle table creation and schema management

-- Insert some sample data (only if table exists)
INSERT INTO todos (title, description, completed) VALUES
('Learn Go', 'Study Go programming language basics', FALSE),
('Build REST API', 'Create a RESTful API with Go and MySQL', FALSE),
('Docker Deployment', 'Deploy the application using Docker', FALSE)
ON DUPLICATE KEY UPDATE updated_at = CURRENT_TIMESTAMP;
