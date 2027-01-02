#!/usr/bin/env bash
# BI-FW-01/02: ローカルの隔離Compose MySQLのみを使用し、試験用スキーマを破棄する。
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"
if [ -f .env ]; then set -a; source .env; set +a; fi
: "${MYSQL_ROOT_PASSWORD:?test Compose root password is required}"
./scripts/fetch-migration-tools.sh --driver-only
docker compose up -d --wait db
OK_DB="flyway_ok_$$"
FAIL_DB="flyway_fail_$$"
WORK=$(mktemp -d)
mysql() { docker compose exec -T -e MYSQL_PWD="$MYSQL_ROOT_PASSWORD" db mysql -uroot --batch --skip-column-names "$@"; }
cleanup() { mysql -e "DROP DATABASE IF EXISTS $OK_DB; DROP DATABASE IF EXISTS $FAIL_DB;"; rm -rf "$WORK"; }
trap cleanup EXIT
mysql -e "CREATE DATABASE $OK_DB CHARACTER SET utf8mb4; CREATE DATABASE $FAIL_DB CHARACTER SET utf8mb4;"
flyway() {
  local schema=$1; shift
  docker compose run --rm -e "FLYWAY_URL=jdbc:mysql://db:3306/$schema" -e FLYWAY_USER=root -e "FLYWAY_PASSWORD=$MYSQL_ROOT_PASSWORD" flyway "$@"
}
snapshot() {
  mysql "$OK_DB" -e "SELECT installed_rank,version,script,checksum,success FROM flyway_schema_history ORDER BY installed_rank; SELECT * FROM books ORDER BY book_id; SELECT * FROM words ORDER BY word_id;"
}
flyway "$OK_DB" migrate
snapshot > "$WORK/before"
flyway "$OK_DB" migrate
snapshot > "$WORK/after"
diff -u "$WORK/before" "$WORK/after"
[ "$(mysql "$OK_DB" -e "SELECT COUNT(*) FROM flyway_schema_history WHERE success=1 AND version IN ('1','2');")" = 2 ]
[ "$(mysql "$OK_DB" -e "SELECT COUNT(*) FROM books WHERE shared_key='starter-en-ja' AND user_id IS NULL;")" = 1 ]
[ "$(mysql "$OK_DB" -e 'SELECT COUNT(*) FROM words;')" = 12 ]
echo 'BI-FW-01: initial migration and unchanged repeat succeeded'
flyway "$FAIL_DB" -target=1 migrate
# binary log有効時のCREATE TRIGGER権限は、試験用Composeのrootに限定する。
mysql "$FAIL_DB" -e "CREATE TRIGGER reject_seed BEFORE INSERT ON words FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='BI-FW-02 injected failure';"
if flyway "$FAIL_DB" migrate; then echo 'BI-FW-02: migration unexpectedly succeeded' >&2; exit 1; fi
[ "$(mysql "$FAIL_DB" -e 'SELECT COUNT(*) FROM books;')" = 0 ]
[ "$(mysql "$FAIL_DB" -e 'SELECT COUNT(*) FROM words;')" = 0 ]
echo 'BI-FW-02: rejected card insertion left no book or cards'
./scripts/test-setup.sh
