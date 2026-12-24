#!/bin/sh
# LocalStack の起動が終わったときに実行される（compose.yaml でマウント）。画像のバケットを作り、CORS を設定する
set -e
BUCKET=sns-app-images

awslocal s3 mb "s3://$BUCKET" 2>/dev/null || true
awslocal s3api put-bucket-cors --bucket "$BUCKET" --cors-configuration file:///opt/sns-app/s3-cors.json
echo "S3 bucket $BUCKET is ready"
