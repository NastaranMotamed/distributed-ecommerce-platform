#!/bin/bash
set -euo pipefail

# Database creation only. Versioned table migrations run through make db-migrate.
# Identifier/literal quoting and a session lock make repeat/concurrent runs safe.
psql -X -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname postgres <<'SQL'
SELECT pg_advisory_lock(73041001);
SELECT format('CREATE DATABASE %I', name)
FROM (VALUES ('auth_service'), ('order_service'), ('payment_service'), ('notification_service'), ('catalog_service')) AS databases(name)
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = name)
\gexec
SELECT pg_advisory_unlock(73041001);
SQL
printf 'Service databases are ready. Run make db-migrate for application tables.\n'
