#!/usr/bin/env bash
# BI-FW-02: AWS/サービス/実DBへ接続せず、配備フックの失敗伝播を検証する。
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$WORK/bin" "$WORK/app/scripts" "$WORK/app/migration-tools/flyway-11.20.3" "$WORK/systemd"
touch "$WORK/app/my-vocabulary-book_backend"
cp "$ROOT/scripts/migrate.sh" "$WORK/app/scripts/"
cat > "$WORK/bin/aws" <<'MOCK'
#!/usr/bin/env bash
printf '%s\n' 'DB_HOST=unused' 'DB_PORT=3306' 'DB_NAME=test' 'DB_USER=test' 'DB_PASSWORD=test'
MOCK
cat > "$WORK/bin/systemctl" <<'MOCK'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$TEST_SYSTEMCTL_LOG"
MOCK
cat > "$WORK/app/migration-tools/flyway-11.20.3/flyway" <<'MOCK'
#!/usr/bin/env bash
printf '%s\n' "$*" > "$TEST_FLYWAY_LOG"
exit 42
MOCK
chmod +x "$WORK/bin/"* "$WORK/app/migration-tools/flyway-11.20.3/flyway"
export PATH="$WORK/bin:$PATH" APP_DIR="$WORK/app" ENV_FILE="$WORK/env"
export SYSTEMD_DIR="$WORK/systemd" LOG_DIR="$WORK/logs"
export TEST_SYSTEMCTL_LOG="$WORK/systemctl.log" TEST_FLYWAY_LOG="$WORK/flyway.log"
# CodeDeployと同様に、AfterInstall成功時だけApplicationStartへ進む。
if bash "$ROOT/scripts/setup.sh" && bash "$ROOT/scripts/start_app.sh"; then
  echo 'BI-FW-02: setup unexpectedly succeeded' >&2; exit 1
fi
[ -s "$TEST_FLYWAY_LOG" ]
[ ! -e "$TEST_SYSTEMCTL_LOG" ]
[ ! -e "$SYSTEMD_DIR/my-vocabulary-book.service" ]
echo 'BI-FW-02: migration failure blocked service registration and startup'
