#!/bin/bash
set -e

# Create test database for integration tests
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE DATABASE testdb;
    GRANT ALL PRIVILEGES ON DATABASE testdb TO $POSTGRES_USER;
EOSQL

echo "Test database created successfully"
