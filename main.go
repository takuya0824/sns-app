package main

import (
	"context"
	"log"
	"os"
	// タイムゾーンのデータをバイナリに入れる（DSN の loc=Asia/Tokyo に要る。イメージに tzdata がなくても動くように）
	_ "time/tzdata"

	"sns-app/handler"
	"sns-app/repository"
	auth "sns-app/util"

	"github.com/joho/godotenv"
)

func init() {
	// .envファイルから環境変数を読み込む
	godotenv.Load()
}

func main() {
	allowedOrigin := os.Getenv("ALLOWED_ORIGIN") // フロントのオリジン（CSRF 対策）
	if allowedOrigin == "" {
		log.Fatal("ALLOWED_ORIGIN が設定されていません")
	}

	db, err := repository.Open(
		os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_NAME"))
	if err != nil {
		log.Fatalf("データベースに接続できません: %v", err)
	}
	defer db.Close()

	authClient, err := auth.New(os.Getenv("COGNITO_CLIENT_ID"), os.Getenv("COGNITO_CLIENT_SECRET"), os.Getenv("JWKS_URL"))
	if err != nil {
		log.Fatalf("Cognito の設定を読み込めません: %v", err)
	}

	storage, err := auth.NewStorage(context.Background(), os.Getenv("S3_BUCKET"), os.Getenv("MEDIA_URL"), os.Getenv("S3_ENDPOINT"))
	if err != nil {
		log.Fatalf("S3 の設定を読み込めません: %v", err)
	}

	repo := repository.New(db)
	r := handler.New(repo, repo, authClient, storage).Router(allowedOrigin)

	apiport := os.Getenv("API_PORT")
	log.Println("APIサーバを起動しました。ポート: " + apiport)
	if err := r.Run(":" + apiport); err != nil {
		log.Fatal(err)
	}
}
