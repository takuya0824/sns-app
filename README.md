# sns-app

投稿の作成・閲覧・編集・削除と、Cognito によるユーザー登録・ログインができる SNS アプリ（画面での名前は Hitokoto）。Go の REST API と、React + TypeScript の画面で構成する。

## 主な機能

- メールアドレス・パスワード・表示名でのユーザー登録（確認コードをメールで送り、入力するとそのままログインする）、ログイン・ログアウト。ログインの有効期限が切れると、自動でログイン画面に戻る
- 投稿の一覧・詳細・作成・更新・削除（ログインが必要）。投稿には画像を 1 枚添えられ、画像だけの投稿もできる。投稿者はトークンから決まり、編集・削除は投稿者本人だけができる
- タイムライン（新しい順、相対時刻の表示、タブに戻ったときに自動で再読み込み）。「すべて」と「フォロー中」を切り替えられる
- ほかのユーザーのフォロー・フォローの解除（プロフィールから）。「フォロー中」には、フォローしている人の投稿だけが出る
- ユーザーのプロフィール（`/profile/{id}`。表示名・自己紹介・そのユーザーの投稿）。投稿者の名前やアバターから開ける。自分のプロフィールでは表示名・自己紹介・プロフィール画像・カバー画像を編集でき（`/edit-profile`）、他人のプロフィールではフォローできる
- プロフィール画像・カバー画像・投稿の画像（JPEG・PNG、5MB まで）は、ブラウザから S3 に直接アップロードする（ローカル開発では LocalStack の S3）
- 投稿の文字数のカウンター、その場での編集、確認ダイアログ付きの削除。⌘ / Ctrl + Enter で投稿・保存、Esc で編集の取り消し
- 表示名が未設定のユーザーには、設定を促す
- ライト / ダークモード（OS の設定に合わせる）とスマートフォンの幅に対応

## スクリーンショット

ログイン画面（ログインと新規登録をタブで切り替える）

![ログイン画面](./docs/images/screenshot-login.png)

タイムライン（左に自分のカードと「すべて」「フォロー中」、右に投稿欄と投稿の一覧。投稿には画像を添えられ、自分の投稿だけ編集・削除のメニューが出る）

![タイムライン](./docs/images/screenshot-home.png)

プロフィール（カバー画像・プロフィール画像・自己紹介と、そのユーザーの投稿。他人のプロフィールではフォローできる）

![プロフィール](./docs/images/screenshot-profile.png)

## 技術スタック

| レイヤー | 技術 | バージョン |
|---|---|---|
| フロントエンド | React / TypeScript / Vite、React Router、CSS Modules | React 19 / TypeScript 7 / Vite 8 / React Router 8 |
| バックエンド | Go / Gin | Go 1.27 / Gin 1.12 |
| データベース | MySQL（ローカルは Docker Compose） | 8.4 |
| 認証 | Amazon Cognito（aws-sdk-go-v2）、JWT の検証（golang-jwt / keyfunc） | aws-sdk-go-v2 / jwt v5 / keyfunc v2 |
| 画像の保存 | Amazon S3（aws-sdk-go-v2。署名付きの POST でアップロード。ローカルは LocalStack） | aws-sdk-go-v2 / LocalStack 4.14 |
| 実行環境（AWS） | CloudFront（画面・API・画像をパスで振り分け）、S3、ALB、ECS Fargate（ARM64）、RDS for MySQL、Secrets Manager | - |
| IaC | Terraform（AWS プロバイダー） | Terraform 1.12 以上 / AWS プロバイダー 6.x |

## アーキテクチャ構成図

![アーキテクチャ構成図](./docs/images/architecture.png)

AWS 環境の構成（`infra/terraform/`）。ローカル開発では、画面は Vite の開発サーバー（`/api` を API へ転送）、DB は Docker の MySQL、S3 は LocalStack で、Cognito だけ AWS のもの（`infra/cognito-local/`）を使う。

## ディレクトリ構成

```
sns-app/
├── main.go                  # 起動（DB・Cognito・S3・ハンドラーを組み立てる）
├── handler/
│   ├── handler.go           # ルーティング・CSRF 対策（Origin の確認）・DB と Cognito と S3 のインターフェース
│   ├── auth_handler.go      # /signup・/confirmcode・/login・/logout
│   ├── current_user.go      # トークンの検証（ログアウト済みの拒否を含む）と、リクエストしたユーザーの取得・登録
│   ├── me_handler.go        # /me（自分の情報の確認、表示名・自己紹介・画像の変更）
│   ├── image_handler.go     # /uploads（画像のアップロードの準備）と、画像のキーの確認・URL
│   ├── post_handler.go      # /posts の CRUD（編集・削除は投稿者本人だけ）
│   ├── user_handler.go      # /users/{id}（プロフィール）と /users/{id}/posts（そのユーザーの投稿）
│   ├── follow_handler.go    # /users/{id}/follow（フォロー・解除）
│   └── *_test.go            # ハンドラーのテスト（DB と Cognito と S3 は偽物）
├── util/
│   ├── auth.go              # Cognito の呼び出しと、Cookie の JWT の検証
│   ├── auth_test.go         # テスト（テスト用の鍵・JWKS サーバー、偽の Cognito）
│   ├── storage.go           # S3 の呼び出し（アップロード用の署名付きフォーム、存在の確認、削除）と、表示用の画像の URL
│   └── storage_test.go      # テスト（テスト用の認証情報で署名だけを作る）
├── repository/
│   ├── database.go          # MySQL への接続
│   ├── user_repository.go   # users テーブルへの SQL
│   ├── post_repository.go   # posts テーブルへの SQL
│   ├── follow_repository.go # follows テーブルへの SQL
│   └── repository_test.go   # テスト（本物の MySQL を使う）
├── model/
│   ├── user.go              # User・Profile 構造体と、表示名・自己紹介のチェック
│   └── post.go              # Post 構造体
├── db/
│   ├── init/                # MySQL の初回起動時に実行する SQL（テーブル作成）
│   └── migrations/          # すでに動いている DB を変えるための SQL
├── frontend/
│   ├── vite.config.ts       # 開発サーバー（/api を API へ転送）
│   └── src/
│       ├── main.tsx         # 入口
│       ├── App.tsx          # URL ごとの画面（ログインしていなければログイン画面）
│       ├── api/             # API の呼び出し（client.ts: 共通処理、endpoints.ts: 各 API）
│       ├── auth/            # ログイン状態（メールアドレスと有効期限）の保存と管理
│       ├── pages/           # AuthPage（ログイン・登録・確認）、AppLayout（ヘッダーと左の列）、TimelinePage（/・/following）、ProfilePage（/profile/{id}）、EditProfilePage（/edit-profile）
│       ├── components/      # ボタン・入力欄・投稿カードと一覧・トースト・確認ダイアログなど
│       ├── hooks/           # usePosts（一覧の取得）、useMe、useNow、useAutosize
│       ├── lib/             # 日時の表示、パスワードの条件、文字数
│       └── styles/global.css # 色・余白などのデザインの基本
├── infra/
│   ├── cognito-local/       # ローカル開発用の Cognito のユーザープールを作る Terraform
│   ├── terraform/           # AWS で動かす環境（VPC・ALB・ECS・RDS・Cognito・S3・CloudFront など）を作る Terraform
│   └── localstack/          # LocalStack の起動時に画像のバケットを作るスクリプトと、バケットの CORS の設定
├── .github/workflows/       # CI（コードを変えた PR でテスト・ビルドを実行）
├── compose.yaml             # ローカル開発用の MySQL と LocalStack（S3）
├── Dockerfile               # API のイメージ（distroless。.dockerignore でビルドに要るファイルだけを送る）
├── .env.example             # 環境変数サンプル
└── docs/images/             # README の画像（スクリーンショット・アーキテクチャ構成図）
```

## 必要な環境

| ツール | バージョン |
|---|---|
| Go | 1.27.5 以上 |
| Node.js | 20.19 以上、または 22.12 以上（Vite 8 の要件） |
| npm | 10 以上 |
| Docker / Docker Compose | Compose v2 |
| Terraform | 1.12 以上 |
| AWS CLI（認証情報の設定済み。Terraform で使う） | v2 |

## セットアップ手順

### 1. Cognito を作る（Terraform）

ローカル開発でも、Cognito は本物の AWS のユーザープールを使う（LocalStack の無料版に Cognito がないため）。使った分だけの料金で、少量なら無料枠に収まるので、作ったまま残してよい。S3 は手元の LocalStack を使う（手順 3）。

```bash
cd infra/cognito-local
terraform init
terraform apply
```

作成されるもの:

| リソース | 名前 |
|---|---|
| ユーザープール | `sns-app-users`（ap-northeast-1） |
| アプリクライアント | `sns-app-api`（クライアントシークレットあり、`USER_PASSWORD_AUTH`） |

state はローカルの `infra/cognito-local/terraform.tfstate` に保存される。クライアントシークレットが平文で入るので、git には含めない（`.gitignore` で除外している）。

### 2. 環境変数を設定する

```bash
cp .env.example .env
```

`DB_PASSWORD` を決めて入れ、Cognito の 3 つは Terraform の出力から入れる。S3 の 3 つは、LocalStack を使うので `.env.example` の値のままでよい。

```bash
cd infra/cognito-local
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
| `S3_BUCKET` | 画像を保存する S3 のバケット名。未設定だと API は起動しない | `sns-app-images` |
| `S3_ENDPOINT` | S3 の接続先。LocalStack を使うときだけ設定する | `http://localhost:4566` |
| `MEDIA_URL` | 画像を表示する URL の先頭。API は `MEDIA_URL/キー` を画像の URL として返す。未設定だと API は起動しない | `http://localhost:4566/sns-app-images` |
| `ALLOWED_ORIGIN` | フロントのオリジン。`GET`・`HEAD` 以外のリクエストは、`Origin` ヘッダーがこの値と一致しないと 403 になる。未設定だと API は起動しない | `http://localhost:5174` |

`S3_ENDPOINT` があるとき（LocalStack）、API は S3 の呼び出しに決まったダミーの認証情報を使う（LocalStack は検査しない）ので、AWS の認証情報は要らない。Cognito の呼び出しにも認証情報を使わない。

### 3. ローカルで起動する

```bash
docker compose up -d --wait   # MySQL と LocalStack を起動（MySQL が healthy になるまで待つ）
go run .                      # API を起動
```

別のターミナルで、画面を起動する。

```bash
cd frontend
npm install
npm run dev
```

| サービス | URL |
|---|---|
| フロントエンド | http://localhost:5174 |
| バックエンド API | http://localhost:8080（開発サーバーが `/api` を転送する） |
| DB | localhost:3306（`root` / `.env` の `DB_PASSWORD`） |
| S3（LocalStack） | http://localhost:4566（バケット `sns-app-images`。画像は `http://localhost:4566/sns-app-images/<キー>`） |

- MySQL が起動していないと、API は起動直後に終了する
- LocalStack は起動のたびに `infra/localstack/init-s3.sh` でバケットと CORS を作る。無料版の LocalStack はデータを保存しないので、コンテナを止めるとアップロードした画像は消える（DB に残ったキーの画像は表示されなくなる）
- `db/init/` の SQL は、MySQL のボリュームが空のとき（初回起動時）だけ実行される。作り直すときは `docker compose down -v` でボリュームごと消す
- 画面は `/api/posts` のような相対パスで API を呼ぶ。`frontend/vite.config.ts` のプロキシが `/api` を外して API へ転送するので、ブラウザから見ると同じオリジンになる
- 画面の URL（`/profile/2` など）は React Router が扱う。開発サーバーは知らない URL にも `index.html` を返すので、どの画面で再読み込みしても開ける
- フロントエンドの開発サーバーのポートは 5174 に固定している。使われていると、別のポートに切り替えずに起動が失敗する

#### DB の変更を反映する

すでに動いている DB には `db/init/` の変更が反映されないので、`db/migrations/` の SQL を番号順に手で実行する。

```bash
set -a; . ./.env; set +a
docker exec -i -e MYSQL_PWD="$DB_PASSWORD" sns-app-db \
  mysql -uroot "$DB_NAME" --default-character-set=utf8mb4 < db/migrations/<ファイル名>
```

| ファイル | 内容 |
|---|---|
| `001_add_users.sql` | `users` テーブルを追加し、`posts.user_id` に外部キーを付ける。**既存の投稿はすべて削除する** |
| `002_add_signed_out_at.sql` | `users` にログアウトした日時の列 `signed_out_at` を足す |
| `003_add_follows.sql` | フォローの表 `follows` を足す |
| `004_add_users_bio.sql` | `users` に自己紹介の列 `bio` を足す |
| `005_add_user_images.sql` | `users` にプロフィール画像・カバー画像のキーの列 `avatar_key`・`cover_key` を足す |
| `006_add_posts_image.sql` | `posts` に投稿の画像のキーの列 `image_key` を足す |

### API をコンテナで動かす

AWS（ECS）で動かすイメージを、手元でもビルドして確かめられる。

```bash
docker build --platform linux/arm64 -t sns-app-api .
```

- Go でビルドした 1 つのバイナリを、シェルのない最小のイメージ（`gcr.io/distroless/static-debian12:nonroot`）に入れる。root ではないユーザーで動く
- タイムゾーンのデータはバイナリに入れている（`time/tzdata`）。DSN の `loc=Asia/Tokyo` に要る
- 環境変数は `.env` と同じものを渡す（イメージには `.env` を入れない）。コンテナから手元の MySQL・LocalStack につなぐときは、`DB_HOST` を `host.docker.internal` に、`S3_ENDPOINT` を `http://host.docker.internal:4566` にする

### 動作確認

```bash
curl -i http://localhost:8080/posts
# → HTTP/1.1 401 Unauthorized（Cookie なし）
```

ログインすると、アクセストークンが Cookie に入る。curl では `-c`・`-b` で Cookie を保存・送信し、`GET`・`HEAD` 以外には `Origin` を付ける。

```bash
curl -s -c cookies.txt -X POST http://localhost:8080/login \
  -H 'Origin: http://localhost:5174' -H 'Content-Type: application/json' \
  -d '{"email":"<メールアドレス>","password":"<パスワード>"}'
# → {"expires_at":"2026-12-06T07:00:00Z"}

curl -s -b cookies.txt http://localhost:8080/posts
```

## AWS 環境

`infra/terraform/` で、AWS で画面と API を動かす環境を作る。見せるときだけ作り、使わないときは消す（作っている間は 1 か月あたり約 8,000〜9,000 円。大きいのは ALB と RDS）。ローカル開発用の Cognito（`infra/cognito-local/`）とは、state もリソースも別にする。

| 部分 | 使うもの |
|---|---|
| 入口 | CloudFront 1 つ。`/api/*` は ALB（`/api` を外して API へ）、`/media/*` は画像のバケット（`/media` を外してキーに）、それ以外は画面のバケット。画面・API・画像が同じオリジンになるので、Cookie（`SameSite=Strict`）と `Origin` の確認がローカルと同じに動く |
| 画面 | S3（`npm run build` の `dist/`）。React Router の URL は、CloudFront Function で `index.html` にする |
| API | ALB → ECS Fargate（ARM64、タスク 1 つ）。ALB は CloudFront からだけ受ける（セキュリティグループで CloudFront の IP の一覧だけを許し、CloudFront が付ける秘密のヘッダー `X-Origin-Verify` がなければ 403） |
| DB | RDS for MySQL 8.4（`db.t4g.micro`、シングル AZ、プライベートサブネット）。`time_zone` を `Asia/Tokyo` にする |
| 認証 | AWS 環境用の Cognito のユーザープール（設定はローカル開発用と同じ） |
| パスワード | DB のパスワードと Cognito のクライアントシークレットは Secrets Manager に入れ、ECS がタスクの起動時に環境変数へ入れる |
| ネットワーク | VPC（2 AZ）。NAT ゲートウェイは作らず、ECS のタスクはパブリックサブネットでパブリック IP を持つ（受け付けるのは ALB からだけ） |

### 作る

```bash
cd infra/terraform
terraform init
terraform apply
```

state はローカルの `infra/terraform/terraform.tfstate` に保存される。DB のパスワードなどが平文で入るので、git には含めない。

### API・DB・画面を用意する

1. API のイメージを ARM64 でビルドし、ECR に push する（ECS は push されるまで起動に失敗し続け、push すると起動する）

   ```bash
   REPO=$(terraform -chdir=infra/terraform output -raw ecr_repository_url)
   aws ecr get-login-password --region ap-northeast-1 | docker login --username AWS --password-stdin "${REPO%%/*}"
   docker build --platform linux/arm64 -t "${REPO}:latest" .
   docker push "${REPO}:latest"
   ```

2. DB にスキーマを当てる。`db/init/01_schema.sql` を、1 回だけ動かす ECS のタスク（`mysql` のクライアント）で実行する（`terraform output db_init_run_task` の値を使う）

   ```bash
   aws ecs run-task --cluster sns-app --launch-type FARGATE --task-definition sns-app-db-init \
     --network-configuration "awsvpcConfiguration={subnets=[<subnet-id>,<subnet-id>],securityGroups=[<security-group-id>],assignPublicIp=ENABLED}"
   ```

3. 画面をビルドして S3 に置く。`assets/`（ファイル名にハッシュが入る）は長くキャッシュさせ、`index.html` などはキャッシュさせない

   ```bash
   BUCKET=$(terraform -chdir=infra/terraform output -raw frontend_bucket)
   cd frontend && npm run build
   aws s3 sync dist/assets "s3://$BUCKET/assets" --delete --cache-control "public, max-age=31536000, immutable"
   aws s3 sync dist "s3://$BUCKET" --delete --exclude "assets/*" --cache-control "no-cache"
   ```

`terraform output -raw app_url`（`https://<distribution-id>.cloudfront.net`）を開く。

### 消す

```bash
cd infra/terraform
terraform destroy
```

RDS のスナップショットは残さず、S3 のバケット・ECR のイメージも中身ごと消す。次に作るときは、DB は空から始まる。

消したら、GitHub の変数 `AWS_DEPLOY_ROLE_ARN` も消す（残っていると、`main` への push でデプロイが動いて失敗する）。

### GitHub Actions でデプロイする

`main` への push でデプロイさせるには、`terraform output` の値を GitHub のリポジトリの変数と Secret に登録する（デプロイの動きは「CI/CD」）。

```bash
cd infra/terraform
terraform output -raw github_variables   # → 変数（AWS_DEPLOY_ROLE_ARN・ECR_REPOSITORY_URL・ECS_CLUSTER・ECS_SERVICE・FRONTEND_BUCKET・CLOUDFRONT_DISTRIBUTION_ID）
terraform output -raw aws_account_id     # → Secret の AWS_ACCOUNT_ID
```

変数のロールの ARN などにはアカウント ID が入り、Actions のログは誰でも読める。アカウント ID を Secret にも登録すると、ログのどこに出ても `***` に置き換わる。Secret が未登録なら、デプロイは止まる。

```bash
terraform output -raw github_variables | while IFS='=' read -r name value; do gh variable set "$name" --body "$value"; done
terraform output -raw aws_account_id | gh secret set AWS_ACCOUNT_ID
```

## API

| メソッド | パス | 認証 | 内容 |
|---|---|---|---|
| `GET` | `/health` | 不要 | ヘルスチェック（ロードバランサー用）。`200` と `ok` を返す |
| `POST` | `/signup` | 不要 | ユーザー登録（`email`・`password`・`name`）。`name` は表示名（1〜30 文字）。確認コードがメールで届く |
| `POST` | `/confirmcode` | 不要 | 確認コードの入力（`email`・`confirmation_code`） |
| `POST` | `/login` | 不要 | ログイン（`email`・`password`）。アクセストークンを Cookie に入れ、本文では有効期限 `expires_at` を返す |
| `POST` | `/logout` | 不要 | ログアウト。Cognito のセッションを取り消し、Cookie を消す。`204 No Content` |
| `GET` | `/me` | 必要 | ログインしているユーザー（`id`・`email`・`display_name`・`bio`、画像のキー `avatar_key`・`cover_key` と URL `avatar_url`・`cover_url`） |
| `PUT` | `/me` | 必要 | プロフィールの変更（`display_name` は 1〜30 文字、`bio` は 160 文字まで、`avatar_key`・`cover_key`）。すべてを置き換えるので、省いた項目は空になる（画像なら外れる）。画像を替えた・外したときは、前の画像を S3 から消す |
| `POST` | `/uploads` | 必要 | 画像のアップロードの準備（`kind` は `avatar`・`cover`・`post`、`content_type` は `image/jpeg` か `image/png`）。S3 に送るフォームの `url`・`fields` と、画像の `key` を返す |
| `GET` | `/posts` | 必要 | 投稿の一覧（新しい順）。各投稿に投稿者の表示名 `author_name`・プロフィール画像の URL `author_avatar_url`、投稿の画像の URL `image_url`（なければ空）と、自分の投稿かどうか `is_mine` が付く。`?scope=following` を付けると、フォローしている人の投稿だけ（自分の投稿は入らない）。それ以外の `scope` は 400 |
| `POST` | `/posts` | 必要 | 投稿の作成（`content`・`image_key`）。`image_key` は `POST /uploads`（`kind` は `post`）で上げた画像で、なければ空。本文と画像のどちらかが要る。投稿者はトークンのユーザーになる |
| `GET` | `/posts/{id}` | 必要 | 投稿の詳細。なければ 404 |
| `PUT` | `/posts/{id}` | 必要 | 投稿の更新（`content`）。変えるのは本文だけで、画像はそのまま。画像のある投稿だけ、本文を空にできる。投稿者本人でなければ 403 |
| `DELETE` | `/posts/{id}` | 必要 | 投稿の削除。画像があれば S3 からも消す。投稿者本人でなければ 403 |
| `GET` | `/users/{id}` | 必要 | プロフィール（`id`・`display_name`・`bio`・`avatar_url`・`cover_url`・フォローしているか `is_following`）。メールアドレスと画像のキーは返さない。いなければ 404 |
| `GET` | `/users/{id}/posts` | 必要 | そのユーザーの投稿の一覧（新しい順、形は `/posts` と同じ）。いなければ 404 |
| `PUT` | `/users/{id}/follow` | 必要 | ユーザーをフォローする。`204 No Content`。すでにフォローしていても成功する。自分自身は 400、いないユーザーは 404 |
| `DELETE` | `/users/{id}/follow` | 必要 | フォローを外す。`204 No Content`。フォローしていなくても成功する。いないユーザーは 404 |

### 認証の仕組み

- **Cookie**: `/login` が、アクセストークンを `sns_app_access_token` に入れる。属性は `HttpOnly; Secure; SameSite=Strict; Path=/` で、`Max-Age` はトークンの有効期限（秒）。JavaScript からは読めない。`/logout` は同じ名前・属性で `Max-Age=0` を返して消す。`localhost` の Cookie はポートで分かれないので、ほかのプロジェクトとぶつからない名前にしている
- **`expires_at`**: アクセストークンの有効期限。RFC 3339 の UTC（例: `2026-12-06T07:00:00Z`）。JavaScript では `new Date(expires_at)` で読める
- **ログアウト**: トークンがない・期限切れなどで Cognito の `GlobalSignOut` が失敗しても、Cookie を消して `204` を返す。トークンが有効なら `users.signed_out_at` にログアウトした日時を記録する（DB への記録に失敗したときだけ `500`）
- **401（認証エラー）**: Cookie がない、トークンの署名・有効期限・発行元・種類（アクセストークン）・クライアント ID のどれかが合わない、またはトークンの発行日時（`iat`）が `signed_out_at` 以前（同じ秒を含む）。`GlobalSignOut` はそのユーザーのすべてのセッションを取り消すので、ほかの端末のトークンも 401 になる
- **403（Origin の不一致）**: `GET`・`HEAD` 以外のリクエストで、`Origin` ヘッダーが `ALLOWED_ORIGIN` と一致しない（`Origin` がない場合を含む）。`/signup`・`/confirmcode`・`/login`・`/logout` も対象。認証の確認より先に行う
- **CORS**: 許可しない。フロントは同じオリジンから（開発中は Vite のプロキシ経由で）呼ぶ

### 画像のアップロードと表示

画像は API を通さず、ブラウザから S3 に直接送る。

1. 画面が `POST /uploads` を呼ぶ。API は、キー（`users/{自分の id}/{kind}/{ランダムな名前}.{拡張子}`）を決め、S3 の署名付きのフォーム（有効期限 60 秒）を返す。フォームの条件で、そのキー・`Content-Type`・大きさ（1 バイト〜5MB）を S3 が確かめる
2. 画面が、返った `url` に `fields` と画像を `multipart/form-data` で `POST` する（S3 のバケットの CORS で、フロントのオリジンからの `POST` だけを許可している）
3. 画面が `PUT /me`（投稿の画像なら `POST /posts`）でキーを送る。API は、キーが自分の `users/{id}/{kind}/` の下にあることと、S3 に実際にあることを確かめてから保存する（どちらかが違えば 400）

- 表示には、API が返す URL（`MEDIA_URL/キー`）を使う。キーには推測できないランダムな名前が入り、URL は画像ごとに変わらないので、ブラウザがキャッシュできる
- 画面は、保存のボタンを押したときにアップロードする（キャンセルしたら上げない）
- アップロードの後に `PUT /me` が失敗すると、その画像は S3 に残る

## テスト

```bash
go test ./...                                   # DB を使わないテストだけ（repository のテストはスキップ）
(set -a; . ./.env; set +a; go test -race ./...) # MySQL も使って、すべてのテストを実行
```

| パッケージ | 何を確かめるか | 外部への接続 |
|---|---|---|
| `handler` | ルーティング・CSRF 対策・認証・各 API のステータスコードとレスポンス・Cookie の属性・ログアウト後のトークンの拒否・画像のキーの確認と古い画像の削除 | なし（DB と Cognito と S3 は偽物） |
| `util` | トークンの検証（署名・有効期限・発行元・種類・クライアント ID）、Cognito に渡す値（`SECRET_HASH` など）、S3 の署名付きのフォームの条件と画像の URL | なし（テスト用の鍵と JWKS サーバー、偽の Cognito、テスト用の AWS の認証情報） |
| `repository` | SQL（並び順・JOIN・外部キー・重複の扱い・日時のタイムゾーン・絵文字） | MySQL |
| `model` | 表示名のチェック | なし |

- `repository` のテストは、`DB_HOST` などの接続情報があるときだけ動く。テスト専用のデータベース `sns_app_test` を作り直して使うので、開発用の `DB_NAME` のデータは消えない
- MySQL は `docker compose up -d --wait` で起動しておく

フロントエンドは、型チェックとビルドで確認する（テストコードはない）。

```bash
cd frontend
npm run typecheck   # 型チェックだけ
npm run build       # 型チェック + dist/ へのビルド
npm run preview     # ビルドしたものを確認する（ポートは 5174。開発サーバーと同時には起動できない）
```

## CI/CD

`.github/workflows/deploy-backend.yml` が、`develop`・`main` への PR のうち、Go のコード・`go.mod`・`go.sum`・`db/init/`・このワークフローを変えたものについて、MySQL を立てて `gofmt` の確認・`go vet`・`go test -race ./...` を実行する。CI では `repository` のテストをスキップせず、DB の設定がなければ失敗する。

`.github/workflows/deploy-frontend.yml` が、`develop`・`main` への PR のうち、`frontend/`・このワークフローを変えたものについて、Node.js 22 で `npm ci` と `npm run build`（型チェックを含む）を実行する。

リリース PR（`develop` → `main`）では、どちらも実行しない（`develop` への PR で確認済みのため）。

`main` への push（リリース PR のマージ）では、テスト・ビルドの後にデプロイする。デプロイするのは、GitHub の変数 `AWS_DEPLOY_ROLE_ARN` などを登録しているとき（AWS 環境があるとき）だけで、ないときはスキップする。

| ワークフロー | `main` への push で動く変更 | デプロイ |
|---|---|---|
| `deploy-backend.yml` | Go のコード・`go.mod`・`go.sum`・`Dockerfile`・`.dockerignore`・このワークフロー | ARM64 のランナーでイメージをビルドし、ECR に `latest` で push する。ECS のサービスのタスクを入れ替え、安定するまで待つ（新しいタスクが起動しなければ、サーキットブレーカーが前のタスクに戻す） |
| `deploy-frontend.yml` | `frontend/`・このワークフロー | 画面をビルドして S3 に置き、CloudFront のキャッシュを消す |

- AWS には GitHub の OIDC で入る（アクセスキーを置かない）。ロールは `main` のワークフローからだけ使え、できるのはイメージの push・ECS の更新・画面の配置・キャッシュの削除だけ
- ビルドは AWS にログインする前に済ませ、アクションはコミットのハッシュで指定する
- Terraform とスキーマの変更（`db/init/`）は自動では当てない（手元で `terraform apply` と、スキーマのタスクを動かす）

## ライセンス

MIT License。詳細は [LICENSE](./LICENSE) を参照。
