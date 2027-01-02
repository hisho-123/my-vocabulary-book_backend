#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"
set -a
source .env
set +a
# Flywayの終了コードを起動条件にし、失敗したスキーマでAPIを開始しない。
./scripts/fetch-migration-tools.sh --driver-only
docker compose up -d --wait db
docker compose run --rm flyway
cd src
exec go run .
