#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
DEST=${MIGRATION_TOOLS_DIR:-"$ROOT/migration-tools"}
mkdir -p "$DEST"
# 配備先のyumやJavaの状態に依存せず、CIで検証した実行環境をそのまま同梱する。
fetch() {
  local url=$1 target=$2 digest=$3
  if [ ! -f "$target" ]; then curl --fail --location --retry 3 "$url" -o "$target"; fi
  if command -v sha256sum >/dev/null; then
    printf '%s  %s\n' "$digest" "$target" | sha256sum --check -
  else
    printf '%s  %s\n' "$digest" "$target" | shasum -a 256 --check -
  fi
}
fetch 'https://repo1.maven.org/maven2/com/mysql/mysql-connector-j/9.3.0/mysql-connector-j-9.3.0.jar' "$DEST/mysql-connector-j-9.3.0.jar" '6c8e6692b521376d89bc5618c16cdeaf8c61854329f4fa25677ed08776c5bb76'
if [ "${1:-}" = '--driver-only' ]; then exit 0; fi
fetch 'https://github.com/flyway/flyway/releases/download/flyway-11.20.3/flyway-commandline-11.20.3-linux-x64.tar.gz' "$DEST/flyway-commandline-11.20.3-linux-x64.tar.gz" 'bc0c194fc784578a9f491495f3e4196aafde3182fac11d4e01f6398d7967cd98'
tar -xzf "$DEST/flyway-commandline-11.20.3-linux-x64.tar.gz" -C "$DEST"
cp "$DEST/mysql-connector-j-9.3.0.jar" "$DEST/flyway-11.20.3/drivers/"
rm "$DEST/flyway-commandline-11.20.3-linux-x64.tar.gz"
