package util

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

const (
	// アップロードできる画像の大きさの上限（署名付き POST の条件にする）
	MaxImageSize = 5 * 1024 * 1024
	// 署名付き POST の有効期限（画像を選んでからすぐ送るので短くする）
	uploadExpires = 60 * time.Second
)

// 画像の保存先（S3 のバケット）と、表示に使う URL の先頭
type Storage struct {
	client   *s3.Client
	presign  *s3.PresignClient
	bucket   string
	mediaURL string
}

// endpoint はローカル開発で LocalStack（compose.yaml）を使うときだけ渡す。
// LocalStack は http://localhost:4566/<バケット>/<キー> の形（パス形式）で受け付けるので UsePathStyle にし、
// 認証情報は決まったダミーの値にする（LocalStack は検査しない）。
// endpoint が空なら本物の S3 で、認証情報は SDK の標準の探し方（環境変数・~/.aws の設定・IAM ロール）で読む
func NewStorage(ctx context.Context, bucket, mediaURL, endpoint string) (*Storage, error) {
	if bucket == "" {
		return nil, errors.New("S3_BUCKET が設定されていません")
	}
	if mediaURL == "" {
		return nil, errors.New("MEDIA_URL が設定されていません")
	}
	if endpoint != "" {
		return newStorage(s3.New(s3.Options{
			Region:       region,
			BaseEndpoint: aws.String(endpoint),
			UsePathStyle: true,
			Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		}), bucket, mediaURL), nil
	}
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, err
	}
	return newStorage(s3.NewFromConfig(cfg), bucket, mediaURL), nil
}

func newStorage(client *s3.Client, bucket, mediaURL string) *Storage {
	return &Storage{
		client:   client,
		presign:  s3.NewPresignClient(client),
		bucket:   bucket,
		mediaURL: strings.TrimSuffix(mediaURL, "/"),
	}
}

// ブラウザから key へ直接アップロードするための署名付き POST。url に fields とファイルを multipart で送る。
// 大きさ（1 バイト〜MaxImageSize）と Content-Type は署名の条件に入るので、S3 が守らせる
func (s *Storage) PresignUpload(ctx context.Context, key, contentType string) (url string, fields map[string]string, err error) {
	req, err := s.presign.PresignPostObject(ctx, &s3.PutObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)},
		func(o *s3.PresignPostOptions) {
			o.Expires = uploadExpires
			o.Conditions = []any{
				[]any{"content-length-range", 1, MaxImageSize},
				[]any{"eq", "$Content-Type", contentType},
			}
		})
	if err != nil {
		return "", nil, fmt.Errorf("署名付き POST を作れませんでした: %w", err)
	}
	req.Values["Content-Type"] = contentType
	return req.URL, req.Values, nil
}

// 画像を表示する URL（MEDIA_URL + キー）。画像ごとに変わらないので、ブラウザ（AWS では CloudFront も）がキャッシュできる
func (s *Storage) ImageURL(key string) string {
	return s.mediaURL + "/" + key
}

// key の画像がアップロードされているか
func (s *Storage) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("画像の確認に失敗しました: %w", err)
	}
	return true, nil
}

// 画像を消す（なくてもエラーにならない）
func (s *Storage) Delete(ctx context.Context, key string) error {
	if _, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)}); err != nil {
		return fmt.Errorf("画像の削除に失敗しました: %w", err)
	}
	return nil
}
