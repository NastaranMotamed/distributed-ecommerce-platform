#!/bin/bash
set -e

# Create multiple databases
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
  CREATE DATABASE auth_service;
  CREATE DATABASE order_service;
  CREATE DATABASE payment_service;
  CREATE DATABASE notification_service;
EOSQL

echo "All databases created successfully"
