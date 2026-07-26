#!/bin/bash
set -e

MIGRATIONS_DIR="$(cd "$(dirname "$0")/../internal/database/migrations" && pwd)"

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-postgres}"
DB_NAME="${DB_NAME:-catalog_db}"

export PGPASSWORD="$DB_PASSWORD"

if [ "$1" = "up" ]; then
    echo "Running migrations up..."
    for f in $(ls "$MIGRATIONS_DIR"/*.up.sql | sort); do
        echo "Applying: $(basename $f)"
        psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$f"
    done
    echo "Migrations applied successfully."
elif [ "$1" = "down" ]; then
    echo "Running migrations down..."
    for f in $(ls "$MIGRATIONS_DIR"/*.down.sql | sort -r); do
        echo "Rolling back: $(basename $f)"
        psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$f"
    done
    echo "Migrations rolled back successfully."
else
    echo "Usage: $0 {up|down}"
    exit 1
fi
