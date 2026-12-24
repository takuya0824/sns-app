locals {
  api_port = 8080
  db_name  = "sns_app"
  db_user  = "sns_app"

  # 独自ドメインは使わず、CloudFront が割り当てるドメインで公開する。画面・API・画像は同じオリジン
  app_origin = "https://${aws_cloudfront_distribution.main.domain_name}"
  media_url  = "${local.app_origin}/media"
}
