#!/bin/bash
set -euo pipefail

APP_DIR=${APP_DIR:-/opt/my-vocabulary-book}
ENV_FILE=${ENV_FILE:-/etc/my-vocabulary-book/env}
SYSTEMD_DIR=${SYSTEMD_DIR:-/etc/systemd/system}
LOG_DIR=${LOG_DIR:-/var/log/app}

# バイナリに実行権限を付与
chmod +x "$APP_DIR/my-vocabulary-book_backend"

# env ディレクトリを確保し、SSM Parameter Store から env ファイルを取得
mkdir -p "$(dirname "$ENV_FILE")"
aws ssm get-parameter \
  --name "/mvb/backend/env" \
  --with-decryption \
  --query Parameter.Value \
  --output text \
  --region ap-northeast-1 \
  > "$ENV_FILE"

# マイグレーション失敗時はサービス登録・起動へ進ませない。
set -a
source "$ENV_FILE"
set +a
MIGRATIONS_DIR="$APP_DIR/migrations" FLYWAY_BIN="$APP_DIR/migration-tools/flyway-11.20.3/flyway" "$APP_DIR/scripts/migrate.sh"

# systemd unit ファイルを配置 (初回のみ)
if [ ! -f "$SYSTEMD_DIR/my-vocabulary-book.service" ]; then
    cat > "$SYSTEMD_DIR/my-vocabulary-book.service" <<'EOF'
[Unit]
Description=my-vocabulary-book backend
After=network.target

[Service]
ExecStart=/opt/my-vocabulary-book/my-vocabulary-book_backend
Restart=always
EnvironmentFile=/etc/my-vocabulary-book/env
StandardOutput=append:/var/log/app/my-vocabulary-book.log
StandardError=append:/var/log/app/my-vocabulary-book.log

[Install]
WantedBy=multi-user.target
EOF
    systemctl daemon-reload
    systemctl enable my-vocabulary-book
fi

# ログディレクトリを確保
mkdir -p "$LOG_DIR"
touch "$LOG_DIR/my-vocabulary-book.log"

exit 0
