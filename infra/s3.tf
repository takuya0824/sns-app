# 画像（プロフィール画像・カバー画像・投稿の画像）の保存先
# ブラウザは API が発行した署名付き POST で直接アップロードし、CloudFront（cloudfront.tf）の URL で表示する。
# バケットは公開しない（読めるのは CloudFront だけ）
resource "aws_s3_bucket" "images" {
  # バケット名は世界で一意なので、AWS に後ろを付けてもらう
  bucket_prefix = "${var.project}-images-"
  # 開発用なので、terraform destroy で画像ごと消せるようにする
  force_destroy = true
}

resource "aws_s3_bucket_public_access_block" "images" {
  bucket = aws_s3_bucket.images.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# ブラウザから直接アップロードするための CORS。表示は <img> で読むだけなので、POST だけを許可する
resource "aws_s3_bucket_cors_configuration" "images" {
  bucket = aws_s3_bucket.images.id

  cors_rule {
    allowed_methods = ["POST"]
    allowed_origins = var.allowed_origins
    max_age_seconds = 3000
  }
}
