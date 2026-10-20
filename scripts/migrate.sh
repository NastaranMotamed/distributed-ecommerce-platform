#!/bin/sh
set -eu

# The pinned migration container receives DB_URL via its environment, never Make.
case "${DB_URL:-}" in
  postgres://*|postgresql://*) ;;
  *) echo 'Migration requires a PostgreSQL DB_URL.' >&2; exit 2 ;;
esac
case "$DB_URL" in *replace_me*) echo 'Replace the DB_URL placeholder locally.' >&2; exit 2 ;; esac
case "${1:-up}" in
  up|version) action=${1:-up}; set -- "$action" ;;
  down) action=down; set -- down 1 ;;
  *) echo 'Allowed migration actions: up, version, down (one version).' >&2; exit 2 ;;
esac
output=$(mktemp)
trap 'rm -f "$output"' EXIT HUP INT TERM
if migrate -path /migrations -database "$DB_URL" "$@" >"$output" 2>&1; then
  if grep -q 'no change' "$output"; then
    echo 'Migrations already current.'
  elif [ "$action" = version ]; then
    # Only the version number and dirty marker are safe to display.
    sed -n '/^[0-9][0-9]*\( (dirty)\)\{0,1\}$/p' "$output"
  else
    echo "Migration $action completed."
  fi
else
  if grep -qi 'dirty database' "$output"; then
    echo 'Migration failed: database has a dirty migration version; investigate before retrying.' >&2
  else
    echo 'Migration failed: check database connectivity, credentials, and migration SQL. Raw output suppressed to protect credentials.' >&2
  fi
  exit 1
fi
