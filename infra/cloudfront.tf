# 画像の配信。S3 は公開せず、CloudFront（OAC）だけが読める。
# 画像の URL（https://<配信のドメイン>/<キー>）は画像ごとに変わらないので、ブラウザと CloudFront がキャッシュする
resource "aws_cloudfront_origin_access_control" "images" {
  name                              = "${var.project}-images"
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

# AWS が用意しているキャッシュの設定（クエリ文字列・Cookie をキャッシュのキーに含めない）
data "aws_cloudfront_cache_policy" "optimized" {
  name = "Managed-CachingOptimized"
}

# キーはアップロードのたびに新しくなり、同じキーの中身は変わらないので、ブラウザに長くキャッシュさせる
resource "aws_cloudfront_response_headers_policy" "images" {
  name = "${var.project}-images"

  custom_headers_config {
    items {
      header   = "Cache-Control"
      value    = "public, max-age=31536000, immutable"
      override = true
    }
  }
}

resource "aws_cloudfront_distribution" "images" {
  enabled = true
  comment = "${var.project} images"
  # 日本を含む地域の拠点だけを使う（すべての拠点より安い）
  price_class = "PriceClass_200"

  origin {
    origin_id                = "images"
    domain_name              = aws_s3_bucket.images.bucket_regional_domain_name
    origin_access_control_id = aws_cloudfront_origin_access_control.images.id
  }

  default_cache_behavior {
    target_origin_id           = "images"
    viewer_protocol_policy     = "redirect-to-https"
    allowed_methods            = ["GET", "HEAD"]
    cached_methods             = ["GET", "HEAD"]
    cache_policy_id            = data.aws_cloudfront_cache_policy.optimized.id
    response_headers_policy_id = aws_cloudfront_response_headers_policy.images.id
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}

# この配信からの読み取りだけを許可する（公開のポリシーではないので、公開アクセスのブロックとも両立する）
data "aws_iam_policy_document" "images" {
  statement {
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.images.arn}/*"]

    principals {
      type        = "Service"
      identifiers = ["cloudfront.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "AWS:SourceArn"
      values   = [aws_cloudfront_distribution.images.arn]
    }
  }
}

resource "aws_s3_bucket_policy" "images" {
  bucket = aws_s3_bucket.images.id
  policy = data.aws_iam_policy_document.images.json

  # 公開アクセスのブロックを先に設定する
  depends_on = [aws_s3_bucket_public_access_block.images]
}
