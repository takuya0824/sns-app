# sns-app 用の Cognito ユーザープール
# util/auth.go の実装に合わせている:
#   - Username にメールアドレスを使う（SignUp / InitiateAuth）
#   - クライアントシークレットあり（SECRET_HASH を計算している）
#   - USER_PASSWORD_AUTH フローでログイン
#   - 確認コードはメールで送る（ConfirmSignUp）

resource "aws_cognito_user_pool" "this" {
  name = "${var.project}-users"

  # メールアドレスをユーザー名として使う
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

  # 確認コード方式（リンクではなくコード）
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

  # Cognito 標準のメール送信（1日あたりの送信数に上限あり。学習用途なら十分）
  email_configuration {
    email_sending_account = "COGNITO_DEFAULT"
  }

  # 学習用なので terraform destroy で消せるようにしておく
  deletion_protection = "INACTIVE"
}

resource "aws_cognito_user_pool_client" "api" {
  name         = "${var.project}-api"
  user_pool_id = aws_cognito_user_pool.this.id

  # サーバー（Go）から呼ぶのでシークレットあり
  generate_secret = true

  # API はトークンを更新しない（期限が来たらログインし直す）ので、ALLOW_REFRESH_TOKEN_AUTH は許可しない
  explicit_auth_flows = [
    "ALLOW_USER_PASSWORD_AUTH",
  ]

  # 存在しないユーザーかどうかをエラーで判別できないようにする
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
