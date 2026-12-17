#!/bin/sh
set -e

echo "[entrypoint] Menjalankan migrasi skema PostgreSQL..."
if [ "${RUN_SEED:-false}" = "true" ]; then
  /app/migrate-schema -migrations /app/database/migrations -seed /app/database/seeds/001_initial_seed.sql -with-seed
else
  /app/migrate-schema -migrations /app/database/migrations
fi

echo "[entrypoint] Menjalankan server backend Go..."
exec /app/server
