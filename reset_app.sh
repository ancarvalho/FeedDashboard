#!/bin/bash
set -e

echo "Resetting application..."
if [ -f dashboard.db ]; then
    echo "Removing existing database..."
    rm -f dashboard.db dashboard.db-shm dashboard.db-wal
fi

echo "Purging generated code and assets..."
find . -name "*_templ.go" -type f -delete
find . -name "generated_*.templ" -type f -delete
find . -name "generated_*.go" -type f -delete
rm -rf core/app/embedded/static

echo "Running initialization..."
./init.sh

echo "Application reset complete. A new database with default seed data will be created on next startup."
