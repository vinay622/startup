#!/bin/bash

# Give & Get - Backend Startup Script

set -e

echo "=== Give & Get API Server ==="
echo ""

# Check if PostgreSQL is available
if command -v psql &> /dev/null; then
    echo "PostgreSQL client found"
else
    echo "Warning: psql not found. Make sure PostgreSQL is running."
fi

# Set default environment variables
export PORT="${PORT:-8080}"
export DATABASE_URL="${DATABASE_URL:-postgres://postgres:postgres@localhost:5432/giveandget?sslmode=disable}"
export JWT_SECRET="${JWT_SECRET:-giveandget-secret-change-in-production}"
export FRONTEND_URL="${FRONTEND_URL:-http://localhost:5173}"

echo "Starting server on port $PORT..."
echo "Database: $DATABASE_URL"
echo ""

# Build and run
cd "$(dirname "$0")/backend"
echo "Building backend..."
go build -o /tmp/giveandget-server ./cmd/server
echo "Build complete. Starting server..."

/tmp/giveandget-server
