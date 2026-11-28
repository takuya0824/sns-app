# sns-app

投稿の作成・閲覧・編集・削除と、Cognito によるユーザー登録・ログインを提供する Go の REST API。

## 主な機能

- メールアドレスとパスワードでのユーザー登録（確認コードをメールで送る）とログイン
- 投稿の一覧・詳細・作成・更新・削除（Bearer トークンでの認証が必要）

## 技術スタック

| レイヤー | 技術 | バージョン |
|---|---|---|
| バックエンド | Go / gorilla/mux | Go 1.25 / mux 1.8 |
| データベース | MySQL（ローカルは Docker Compose） | 8.4 |
| 認証 | Amazon Cognito（aws-sdk-go）、JWT の検証（golang-jwt / keyfunc） | aws-sdk-go v1.55 / jwt v5 / keyfunc v2 |
| IaC | Terraform（AWS プロバイダー） | Terraform 1.6 以上 / AWS プロバイダー 6.x |
| フロントエンド | sns-app-front（別リポジトリ、HTML / CSS / JavaScript） | - |

## アーキテクチャ構成図

![アーキテクチャ構成図](./docs/images/architecture.png)

## ディレクトリ構成

```
sns-app/
├── main.go                  # 起動・ルーティング・CORS
├── handler/
│   ├── auth_handler.go      # /signup・/confirmcode・/login
│   └── post_handler.go      # /posts の CRUD（各ハンドラーで認証を確認）
├── util/
│   └── auth.go              # Cognito の呼び出しと JWT の検証
├── repository/
│   ├── database.go          # MySQL への接続
│   └── post_repository.go   # posts テーブルへの SQL
├── model/
│   └── post.go              # Post 構造体
├── db/init/                 # MySQL の初回起動時に実行する SQL（テーブル作成・初期データ）
├── infra/                   # Cognito のユーザープールを作る Terraform
├── compose.yaml             # ローカル開発用の MySQL
├── .env.example             # 環境変数サンプル
└── docs/images/             # README の画像（アーキテクチャ構成図）
```

## 必要な環境

| ツール | バージョン |
|---|---|
| Go | 1.25 以上 |
| Docker / Docker Compose | Compose v2 |
| Terraform | 1.6 以上 |
| AWS CLI（認証情報の設定済み） | v2 |

## セットアップ手順

### 1. Cognito のユーザープールを作る（Terraform）

```bash
cd infra
terraform init
terraform apply
```

作成されるもの:

| リソース | 名前 |
|---|---|
| ユーザープール | `sns-app-users`（ap-northeast-1） |
| アプリクライアント | `sns-app-api`（クライアントシークレットあり、`USER_PASSWORD_AUTH`） |

state はローカルの `infra/terraform.tfstate` に保存される。クライアントシークレットが平文で入るので、git には含めない（`.gitignore` で除外している）。

### 2. 環境変数を設定する

```bash
cp .env.example .env
```

`DB_PASSWORD` を決めて入れ、Cognito の 3 つは Terraform の出力から入れる。

```bash
cd infra
terraform output -raw client_id      # → COGNITO_CLIENT_ID
terraform output -raw client_secret  # → COGNITO_CLIENT_SECRET
terraform output -raw jwks_url       # → JWKS_URL
```

| 変数名 | 説明 | 例 |
|---|---|---|
| `API_PORT` | API サーバーのポート | `8080` |
| `DB_USERNAME` | MySQL のユーザー。`compose.yaml` は root だけを作るので `root` にする | `root` |
| `DB_PASSWORD` | MySQL のパスワード。MySQL のコンテナの root のパスワードにもなる | - |
| `DB_HOST` | MySQL のホスト | `localhost` |
| `DB_PORT` | MySQL のポート。コンテナを公開するポートにもなる | `3306` |
| `DB_NAME` | データベース名。コンテナの初回起動時に作られる | `sns_app` |
| `COGNITO_CLIENT_ID` | Cognito のアプリクライアント ID | `terraform output -raw client_id` の値 |
| `COGNITO_CLIENT_SECRET` | Cognito のアプリクライアントのシークレット | `terraform output -raw client_secret` の値 |
| `JWKS_URL` | トークンの検証に使う Cognito の公開鍵の URL | `https://cognito-idp.ap-northeast-1.amazonaws.com/<user-pool-id>/.well-known/jwks.json` |

### 3. ローカルで起動する

```bash
docker compose up -d --wait   # MySQL を起動（healthy になるまで待つ）
go run .                      # API を起動
```

| サービス | URL |
|---|---|
| バックエンド API | http://localhost:8080 |
| DB | localhost:3306（`root` / `.env` の `DB_PASSWORD`） |

- MySQL が起動していないと、API は起動直後に終了する
- `db/init/` の SQL は、MySQL のボリュームが空のとき（初回起動時）だけ実行される。作り直すときは `docker compose down -v` でボリュームごと消す
- 画面から使うときは sns-app-front を起動する

### 動作確認

```bash
curl -i http://localhost:8080/posts
# → HTTP/1.1 401 Unauthorized（トークンなし）
```

ログインして受け取った `access_token` を付けると、投稿の一覧が返る。

```bash
curl -s -X POST http://localhost:8080/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"<メールアドレス>","password":"<パスワード>"}'
# → {"access_token":"...","id_token":"...","refresh_token":"..."}

curl -s http://localhost:8080/posts -H 'Authorization: Bearer <access_token>'
```

## API

| メソッド | パス | 認証 | 内容 |
|---|---|---|---|
| `POST` | `/signup` | 不要 | ユーザー登録（`email`・`password`）。確認コードがメールで届く |
| `POST` | `/confirmcode` | 不要 | 確認コードの入力（`email`・`confirmation_code`） |
| `POST` | `/login` | 不要 | ログイン（`email`・`password`）。`access_token`・`id_token`・`refresh_token` を返す |
| `GET` | `/posts` | 必要 | 投稿の一覧 |
| `POST` | `/posts` | 必要 | 投稿の作成（`content`・`user_id`） |
| `GET` | `/posts/{id}` | 必要 | 投稿の詳細 |
| `PUT` | `/posts/{id}` | 必要 | 投稿の更新（`content`・`user_id`） |
| `DELETE` | `/posts/{id}` | 必要 | 投稿の削除 |

認証が必要な API には `Authorization: Bearer <access_token>` を付ける。
