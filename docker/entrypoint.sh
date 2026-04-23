#!/bin/sh
# Like Asteria: optional "exec" passthrough (e.g. extract compose env: docker run --rm image cat /deploy/compose.env).
# Otherwise: apply SQL migrations, then start the API.
set -e
cd /app
if [ "$#" -gt 0 ]; then
  exec "$@"
fi
# Migrations: always hit Postgres (not PgBouncer) — transaction pool breaks DDL.
if [ -n "${POSTGRES_DIRECT_HOST:-}" ]; then
  POSTGRES_IP="${POSTGRES_DIRECT_HOST}" \
  POSTGRES_INTERNAL_PORT="${POSTGRES_DIRECT_PORT:-5432}" \
  ./dbmigrate -up
else
  ./dbmigrate -up
fi
exec ./server
