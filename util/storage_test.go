package util

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// テスト用の認証情報で署名する（署名は手元で計算するだけなので、AWS には接続しない）
func newTestStorage() *Storage {
	client := s3.New(s3.Options{
		Region:      region,
		Credentials: credentials.NewStaticCredentialsProvider("test-access-key", "test-secret", ""),
	})
	return newStorage(client, "test-bucket", "https://media.example.com")
}

func TestPresignUpload(t *testing.T) {
	key := "users/1/avatar/abc.png"
	before := time.Now()

	uploadURL, fields, err := newTestStorage().PresignUpload(context.Background(), key, "image/png")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(uploadURL, "test-bucket") {
		t.Errorf("url = %q, want バケットの URL", uploadURL)
	}
	if fields["key"] != key || fields["Content-Type"] != "image/png" {
		t.Errorf("fields = %v, want key と Content-Type", fields)
	}

	raw, err := base64.StdEncoding.DecodeString(fields["policy"])
	if err != nil {
		t.Fatalf("policy を読めない: %v", err)
	}
	var policy struct {
		Expiration time.Time `json:"expiration"`
		Conditions []any     `json:"conditions"`
	}
	if err := json.Unmarshal(raw, &policy); err != nil {
		t.Fatal(err)
	}
	// 有効期限は 60 秒
	if d := policy.Expiration.Sub(before); d < 50*time.Second || d > 70*time.Second {
		t.Errorf("有効期限 = %v 後, want 60 秒後", d)
	}
	// S3 が守らせる条件: そのキーだけ・大きさ・Content-Type
	conditions, _ := json.Marshal(policy.Conditions)
	for _, want := range []string{
		`{"key":"` + key + `"}`,
		`["content-length-range",1,5242880]`,
		`["eq","$Content-Type","image/png"]`,
	} {
		if !strings.Contains(string(conditions), want) {
			t.Errorf("conditions = %s, want %s を含む", conditions, want)
		}
	}
}

func TestImageURL(t *testing.T) {
	// MEDIA_URL の末尾の / はあってもなくてもよい
	for _, mediaURL := range []string{"https://media.example.com", "https://media.example.com/"} {
		s := newStorage(s3.New(s3.Options{Region: region}), "test-bucket", mediaURL)
		if got, want := s.ImageURL("users/1/avatar/abc.png"), "https://media.example.com/users/1/avatar/abc.png"; got != want {
			t.Errorf("MEDIA_URL=%q: ImageURL = %q, want %q", mediaURL, got, want)
		}
	}
}

// S3_ENDPOINT（LocalStack）を渡すと、アップロード先はパス形式の URL になる
func TestNewStorage_Endpoint(t *testing.T) {
	s, err := NewStorage(context.Background(), "test-bucket", "http://localhost:4566/test-bucket", "http://localhost:4566")
	if err != nil {
		t.Fatal(err)
	}
	uploadURL, _, err := s.PresignUpload(context.Background(), "users/1/avatar/abc.png", "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if want := "http://localhost:4566/test-bucket"; uploadURL != want {
		t.Errorf("url = %q, want %q", uploadURL, want)
	}
}

func TestNewStorage_Required(t *testing.T) {
	if _, err := NewStorage(context.Background(), "", "https://media.example.com", ""); err == nil {
		t.Error("バケット名が空なのにエラーにならない")
	}
	if _, err := NewStorage(context.Background(), "test-bucket", "", ""); err == nil {
		t.Error("MEDIA_URL が空なのにエラーにならない")
	}
}
