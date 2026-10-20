#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"

command -v docker >/dev/null || { echo 'Docker is required.' >&2; exit 1; }
docker compose version >/dev/null || { echo 'Docker Compose v2 is required.' >&2; exit 1; }
command -v make >/dev/null || { echo 'Make is required.' >&2; exit 1; }

if [ ! -f .env ]; then
  (umask 077; cp .env.example .env)
  echo 'Created .env from the safe example. Replace placeholders locally, then rerun setup.'
  echo 'See CONFIGURATION.md; existing environment files are never overwritten.'
  exit 1
fi

docker compose --env-file .env config --quiet
# make up initializes all databases, applies migrations, builds, and waits for health.
make up
echo 'Setup complete. Use make logs or make ps to inspect the services.'
