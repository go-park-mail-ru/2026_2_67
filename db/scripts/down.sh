#!/bin/bash

echo_env_var() {
  if [[ -n "$2" ]]; then
    echo "$1: $2"
  else
    echo "Env var '$1' not declared" >&2
    return 1
  fi
  return 0
}

ROOT_DIR=$(realpath "$(dirname "$0")/../../")
MIGRATIONS_DIRS=(
  "$ROOT_DIR/backend/services/auth/migrations"
  "$ROOT_DIR/backend/services/catalog/migrations"
  "$ROOT_DIR/backend/services/order/migrations"
  "$ROOT_DIR/backend/services/onlineconf/migrations"
)

set -a
source "$ROOT_DIR/.env"
set +a

if ! echo_env_var "DB_NAME" "$DB_NAME"; then
  exit 1
fi

if ! echo_env_var "DB_USER" "$DB_USER"; then
  exit 1
fi

for migrations_dir in "${MIGRATIONS_DIRS[@]}"; do
  for f in $(find "$migrations_dir" -maxdepth 1 -type f -name "*.down.sql" | sort -r); do
    echo "Rollback: $f"
    if ! sudo -u "$DB_USER" psql -d "$DB_NAME" -f "$f"; then
      echo "Error" >&2
    fi
  done
done
