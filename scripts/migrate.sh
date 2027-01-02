#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
: "${DB_HOST:?}" "${DB_PORT:?}" "${DB_NAME:?}" "${DB_USER:?}" "${DB_PASSWORD:?}"
# MySQL Connector/Jを明示し、MariaDB fallbackのURL互換性へ依存しない。
export FLYWAY_URL="jdbc:mysql://${DB_HOST}:${DB_PORT}/${DB_NAME}"
export FLYWAY_USER="$DB_USER"
export FLYWAY_PASSWORD="$DB_PASSWORD"
export FLYWAY_DRIVER=com.mysql.cj.jdbc.Driver
export FLYWAY_LOCATIONS="filesystem:${MIGRATIONS_DIR:-$ROOT/src/infra/db/migrations}"
export FLYWAY_CLEAN_DISABLED=true
exec "${FLYWAY_BIN:-$ROOT/migration-tools/flyway-11.20.3/flyway}" -connectRetries=30 migrate
