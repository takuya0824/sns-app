# Cognito のユーザープール（AWS 環境用）
# 設定はローカル開発用（infra/cognito-local/）と同じ（util/auth.go の呼び方と、frontend/src/lib/password.ts の条件に合わせている）。
# DB が別なので、ユーザープールも分ける

resource "aws_cognito_user_pool" "main" {
  name = var.project

  # メールアドレスをユーザー名にする（大文字・小文字は区別しない）
  username_attributes      = ["email"]
  auto_verified_attributes = ["email"]

  username_configuration {
    case_sensitive = false
  }

  password_policy {
    minimum_length                   = 8
    require_lowercase                = true
    require_uppercase                = true
    require_numbers                  = true
    require_symbols                  = false
    temporary_password_validity_days = 7
  }

  # 登録時のメール確認は、リンクではなく確認コード
  verification_message_template {
    default_email_option = "CONFIRM_WITH_CODE"
    email_subject        = "【SNS App】確認コード"
    email_message        = "確認コードは {####} です。"
  }

  account_recovery_setting {
    recovery_mechanism {
      name     = "verified_email"
      priority = 1
    }
  }

  # Cognito の標準のメール送信（1 日の送信数に上限がある）
  email_configuration {
    email_sending_account = "COGNITO_DEFAULT"
  }

  deletion_protection = "INACTIVE"
}

resource "aws_cognito_user_pool_client" "api" {
  name         = "${var.project}-api"
  user_pool_id = aws_cognito_user_pool.main.id

  # API（Go）から呼ぶのでシークレットあり
  generate_secret = true

  # API はトークンを更新しない（期限が来たらログインし直す）ので、ALLOW_REFRESH_TOKEN_AUTH は許可しない
  explicit_auth_flows = ["ALLOW_USER_PASSWORD_AUTH"]

  # 「ユーザーがいない」と「パスワード違い」を同じエラーにする
  prevent_user_existence_errors = "ENABLED"
  enable_token_revocation       = true

  access_token_validity  = 60
  id_token_validity      = 60
  refresh_token_validity = 30

  token_validity_units {
    access_token  = "minutes"
    id_token      = "minutes"
    refresh_token = "days"
  }
}

# クライアントシークレットは Secrets Manager に入れ、ECS がタスクの起動時に環境変数 COGNITO_CLIENT_SECRET へ入れる
resource "aws_secretsmanager_secret" "cognito_client_secret" {
  name                    = "${var.project}/cognito-client-secret"
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "cognito_client_secret" {
  secret_id     = aws_secretsmanager_secret.cognito_client_secret.id
  secret_string = aws_cognito_user_pool_client.api.client_secret
}
