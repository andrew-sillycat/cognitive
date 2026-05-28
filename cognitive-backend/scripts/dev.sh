#!/usr/bin/env bash
set -euo pipefail

echo "Starting infrastructure services..."
docker-compose up -d

echo "Waiting for MySQL..."
until docker-compose exec mysql mysqladmin ping -h localhost --silent 2>/dev/null; do
    sleep 1
done

echo "Running migrations..."
alembic upgrade head

echo "Starting API server..."
uvicorn src.api.main:app --reload --port 8000
