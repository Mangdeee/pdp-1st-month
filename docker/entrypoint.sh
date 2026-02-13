#!/bin/sh
set -e

echo "Starting Task Manager API..."

# Wait for database to be ready
echo "Waiting for database to be ready..."
until pg_isready -h "${DB_HOST:-postgres}" -p "${DB_PORT:-5432}" -U "${DB_USER:-user}"; do
  echo "Database is unavailable - sleeping"
  sleep 2
done

echo "Database is ready!"

# Run migrations if migrate command is available
if command -v migrate >/dev/null 2>&1; then
    echo "Running database migrations..."
    migrate -path ./migrations -database "${DATABASE_URL}" up
    echo "Migrations completed!"
else
    echo "Migrate command not found, skipping migrations..."
fi

# Start the application
echo "Starting the application..."
exec ./task-manager
