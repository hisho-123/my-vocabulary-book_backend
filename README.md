# backend

## 目的

- バックエンドのコードをまとめる。
- Go使うので、クリーンアーキテクチャを目指す
  - ただ、アプリ自体が単純な構成なので、いい感じに省略する。


## ローカル環境の構築方法

### プロジェクトのクローン
- gitのインストール
```
sudo apt update & apt install git
```

- クローン
```
sudo git clone git@github.com:hisho-123/my-vocabulary-book_frontend.git
```

### goのインストール

- 依存パッケージのインストール
```
sudo apt update & apt install curl tar
```

- goのインストール
```
curl -OL https://go.dev/dl/go1.22.3.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.3.linux-amd64.tar.gz
```

- パスを通す
  - ~/.bashrc or ~/.zshrc に下記を追記
```
export PATH="$HOME/go/bin:$PATH"
```

- ~/.bashrc を再読み込み
```
source ~/.bashrc
```

### 確認
```
$ go version
go version go1.23.4 linux/amd64
```


## 構成

### コアドメイン

- 単語帳の復習

### サブドメイン

- 復習タイミングのスケジューリング
  - 復習間隔の算出
  - お知らせ

- オリジナルの単語帳の作成
  - 単語の翻訳

### 外部システム

- DeepL
  - 単語作成時に翻訳
- LINE notify
  - 復習周期により、通知

### ディレクトリ構成

| directory            | role                                      | this time          |
| ---                  | ---                                       | ---                |
| domain               | エンティティ・モデル                        | model.go, 共通機能  |
| usecase              | ビジネスロジック                            | 復習時期の計算, 認証 |
| Interface/Controller | apiの処理、usecaseを呼び出して実現           | net/httpを使用      |
| Interface/gateway    | 外部apiとの接続                             | front, DB, LINE, DeepL    |
| Infra                | ライブラリの依存関係                         | DBマイグレーション  |

＊本来のクリーンアーキテクチャでは、interface/gatewayではデータの取得しかやらないと思うが、今回はむしろコードが煩雑になるため、データの整形までやる。

```
backend
|
├── main.go
|
├── src
|    ├── domain
|    |    └── model
|    ├── usecase
|    ├── Interface
|    |    ├── controller
|    |    ├── presenter
|    |    └── gateway
|    └── Infra
|
├── db
|    └── migrations/V1__initial_schema.sql
```

## DB

```mermaid
erDiagram
    User {
        int id PK "AutoIncrement"
        varchar user_name "not Null, max length: 50"
        varchar password "hash"
        timestamp create_at
    }

    Vocabulary_book {
        int id PK "AutoIncrement"
        int user_id FK
        varchar book_name "max lingth: 10"
    }

    Word {
        int id PK "AutoIncrement"
        int vocabulary_book_id FK
        varchar word "max length: 50"
        varchar translated_word "max length: 50"
        int study_count
        timestamp study_at
        timestamp create_at
    }

    User ||--o{ Vocabulary_book : "has"
    Vocabulary_book ||--o{ Word : "contains"
```

### 接続方法

#### 環境変数のセットアップ

```bash
# .env.example をコピーして .env を作成
cp .env.example .env

# .env を編集して実際の値を設定
# JWT_KEY には任意の秘密鍵文字列を設定
```

#### Docker (MySQL) の起動

```bash
# .envのDB_*とMYSQL_ROOT_PASSWORDを設定する（空のDBから構築）
# dev.shがMySQL準備→Flyway→Go起動の順に実行する
./scripts/dev.sh
```

#### Go アプリの起動

```bash
# Docker、Flywayマイグレーション、Goを同じ.envで起動
./scripts/dev.sh
```

direnv を使う場合は `.envrc` に `dotenv` と記載することで自動読み込みできます。

#### MySQL への接続確認

```bash
# docker内に入る
docker compose exec db bash
  # mysql内に入る
  mysql -u root -p
    # DBの確認
    show databases;
    # my_vocabulary_book へアクセス
    use my_vocabulary_book;
    # tableの確認
    show tables;

# dockerに入ると同時にmysqlへ
docker compose exec db mysql -uroot -p
```

## deploy

### build
リポジトリのルートにて実施

- リポジトリ移動
```
cd src/
```

- モージュールを管理
```
go mod tidy
```

- ビルドを実行
```
go build -o ../bin/backend
```

- バイナリファイルの確認
```
ls -l ../bin/backend
```

- 起動確認
```
./bin/backend
```
```
curl http://localhost:8080
# 404が返ってくること
```

### 起動

現在の配備は後述の「CodeDeploy」で行う。以下の旧手動手順を使う場合も、API起動前に接続先の空DBへFlywayを適用する。既存DBの移行は対象外。

- [単語帳アプリ](https://my-vocabulary-book.hisho-123.com/) にデプロイした手順を記載
  リポジトリのルートにて実施
```
# サーバーへバイナリファイルをアップロード
scp bin/backend {{server名}}:.
# サーバーに接続
ssh {{server名}}
```

サーバー上での作業
```
# ログファイルの作成
mkdir -p /var/log/app/
touch /var/log/app/my-vocabulary-book.log

# バックグラウンドで起動、アプリログをログファイルに出力する。
nohup ./my-vocabulary-book/backend > /var/log/app/my-vocabulary-book.log 2>&1 &
```
## エラーハンドリング早見表

### ログイン画面(/login)

#### ログイン(POST /login)

| status code | 内容                                       |
|-------------|-------------------------------------------|
| 400         | 入力内容の不正（JSON形式エラー）           |
| 401         | 認証失敗（ユーザー不存在/パスワード不一致） |
| 500         | サーバーエラー（DB接続失敗など）           |

#### サインアップ(POST /register)

| status code | 内容                                |
|-------------|-------------------------------------|
| 400         | 入力内容の不正、ユーザー名が50文字超過 |
| 409         | ユーザー名が既に存在                |
| 500         | サーバーエラー                      |


### ホーム画面(/home)

#### 認証確認(GET /home)

| status code | 内容                       |
|-------------|----------------------------|
| 401         | トークンなし/トークン無効  |
| 500         | サーバーエラー             |

### 単語帳画面(/book)

#### 単語帳一覧の取得(GET /book-list)

| status code | 内容                       |
|-------------|---------------------------|
| 401         | トークンなし/トークン無効  |
| 500         | データの取得失敗           |

#### 単語帳の取得(GET /book)

| status code | 内容                                   |
|-------------|---------------------------------------|
| 400         | bookIdのフォーマットエラー             |
| 401         | トークンなし/トークン無効              |
| 403         | 他ユーザーの単語帳へのアクセス         |
| 404         | 単語帳が存在しない                     |
| 500         | データベース接続エラー                 |


### 作成画面(/create)

#### 単語帳の作成(POST /book)

| status code | 内容                                   |
|-------------|---------------------------------------|
| 400         | 入力内容の不正（空文字、必須項目なし） |
| 401         | トークンなし/トークン無効              |
| 422         | 単語帳タイトル/単語/翻訳が長すぎる     |
| 500         | サーバーエラー                         |


### その他機能
#### ユーザー削除(DELETE /user-delete)

| status code | 内容                       |
|-------------|---------------------------|
| 401         | トークンなし/トークン無効  |
| 404         | ユーザーが存在しない       |
| 500         | サーバーエラー             |


#### 単語帳の削除(DELETE /book-delete)

| status code | 内容                           |
|-------------|-------------------------------|
| 400         | 入力内容の不正                 |
| 401         | トークンなし/トークン無効      |
| 403         | 他ユーザーの単語帳への操作     |
| 404         | 単語帳が存在しない             |
| 500         | サーバーエラー                 |


## ローカル起動（既存DBなし）

必要なものはGo 1.23.3以降、Docker Compose v2（`--wait`対応）、curl、tar、SHA256検証コマンド（sha256sumまたはshasum）。Flyway公式イメージはlinux/amd64を指定しているため、Apple SiliconはDocker側のamd64エミュレーションを有効にする。

```bash
cp .env.example .env
# MYSQL_ROOT_PASSWORDとDB_PASSWORDを同じローカル専用パスワードへ変更。
# DB_USER=root、DB_HOST=127.0.0.1、DB_PORT=3306、DB_NAME=my_vocabulary_bookを設定。
# JWT_KEYもローカル専用値へ変更する。
./scripts/dev.sh
```

`dev.sh` は固定版MySQL Connector/Jを取得・SHA256検証後、MySQLの準備を待ってFlywayを実行し、成功した場合だけGo APIを起動する。APIは `http://localhost/api`（ポート80）。DockerがDB自体を作成し、Flyway 11.20.3が接続先に `V1__initial_schema.sql` と `V2__seed_starter_book.sql` を順に適用する。従来の `schema.sql` とDockerの初期SQLマウントは使わない。

DBは `mysql-data` volumeへ保存する。再起動時はFlyway履歴により成功済みSQLを再実行しない。既存DBの移行や自動baseline登録は対象外。以前のSQLで作成したDBはこの新規構築手順の対象に含めず、別の空DB・volumeで始める。ローカルDBの公開先は127.0.0.1に制限している。

教材は全ログイン利用者向けの「基本英単語」1冊・12枚。`shared_key=starter-en-ja`、所有者なしで識別する。個人単語帳の所有者制限を維持し、共通教材の削除APIは403を返す。将来の教材変更は新しいバージョンのSQLを追加し、`shared_key` と帳内一意の `card_key` で既存IDを維持する。

## 検証

```bash
# 構文と配備フックの失敗伝播（AWS・systemdはモック）
bash -n scripts/*.sh
./scripts/test-setup.sh

# BI-FW-01/02: 隔離したローカルCompose MySQLで実行
# 試験用の2スキーマを作成し、終了時に削除する。実環境の設定は使用しない。
./scripts/test-migrations.sh

# 単体と実API/DB結合: 上記dev.shと同じFlyway適用済みの隔離DBを使用
set -a; source .env; set +a
cd src
go test ./...
go test -tags=integration ./... -coverpkg=./domain,./usecase,./interface/...,./infra/... -covermode=atomic -coverprofile=coverage-integration.out
```

`BI-追加-01` は共通教材＋本人の単語帳と単語数、`BI-共通-01〜03` は教材の同一内容・表示順・他人の403・不存在404・認証401・共通教材削除拒否・アカウント削除後の保持を検証する。`test-migrations.sh` は再実行前後の履歴・ID・内容の一致と、カード投入拒否トリガーによる教材全体のロールバックを検証する。トリガーを作るroot権限は試験用Composeのみに用いる。

Go coverageは命令網羅（C0）であり、分岐網羅（C1）の達成を示すものではない。サービス全体の目標と未計測事項はdocs側のテスト設計・実行記録で管理する。

## CodeDeploy

ワークフローはGoのLinux amd64バイナリ、SQL、scripts、Flyway 11.20.3のLinux x64 JRE同梱配布物、MySQL Connector/J 9.3.0を1つのzipへまとめる。`fetch-migration-tools.sh` は公式GitHub ReleaseとMaven Centralから固定URL・SHA256で取得し、配備先のJavaやyumへ依存しない。配布先はLinux x86_64を前提とする。

AppSpecは `/opt/my-vocabulary-book/` 以下にバイナリ、`migrations/`、`migration-tools/`、`scripts/` を配置する。AfterInstallはSSMの `/mvb/backend/env` を `/etc/my-vocabulary-book/env` へ取得し、その `DB_HOST`、`DB_PORT`、`DB_NAME`、`DB_USER`、`DB_PASSWORD` でFlywayを実行する。DB自体は事前に作成し、マイグレーション用利用者にテーブル作成・変更とデータ書き込み権限を与える。

ApplicationStop → AfterInstallのFlyway → ApplicationStartの順で実行する。Flywayが失敗すればAfterInstallが非0で終了し、新しいAPIの起動へ進まない。DBとFlyway履歴を確認して復旧し、失敗履歴の自動修復やbaseline登録は行わない。SSM取得用AWS CLIとCodeDeploy/systemdは配備ホストの既存前提。配布物の取得にはCIの外部ネットワーク接続が必要で、実環境への配備結果は今回の検証対象外。

MySQLドライバーの選択は [Flyway公式MySQL文書](https://documentation.red-gate.com/flyway/reference/database-driver-reference/mysql) に従い、Connector/Jと `com.mysql.cj.jdbc.Driver` を明示する。
