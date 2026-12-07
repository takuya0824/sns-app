package main

import (
	"log"
	"net/http"
	"os"

	"sns-app/handler"
	"sns-app/repository"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	// .envファイルから環境変数を読み込む
	godotenv.Load()
}

// 全リクエストに共通のセキュリティの処理
// フロントは同じオリジンから（開発中は Vite のプロキシ経由で）呼ぶので、CORS は許可しない
func secure(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// ブラウザに Content-Type を推測させない（JSON やエラーの text/plain を HTML として扱わせない）
		c.Header("X-Content-Type-Options", "nosniff")

		// CSRF 対策: GET・HEAD 以外は、許可したオリジンのページからのリクエストだけを受け付ける
		method := c.Request.Method
		if method != http.MethodGet && method != http.MethodHead && c.GetHeader("Origin") != allowedOrigin {
			c.String(http.StatusForbidden, "許可されていないオリジンです")
			c.Abort()
		}
	}
}

func main() {

	// 環境変数からデータを取得
	apiport := os.Getenv("API_PORT")             // APIサーバのポート
	username := os.Getenv("DB_USERNAME")         // DBのユーザ名
	password := os.Getenv("DB_PASSWORD")         // DBのパスワード
	host := os.Getenv("DB_HOST")                 // DBのホスト
	port := os.Getenv("DB_PORT")                 // DBのポート
	dbname := os.Getenv("DB_NAME")               // DB名
	allowedOrigin := os.Getenv("ALLOWED_ORIGIN") // フロントのオリジン（CSRF 対策）
	if allowedOrigin == "" {
		log.Fatal("ALLOWED_ORIGIN が設定されていません")
	}

	// データベースの接続を初期化
	err := repository.InitDB(username, password, host, port, dbname)
	if err != nil {
		log.Fatalf("データベースに接続できません: %v", err)
	}
	defer repository.CloseDB() // プログラム終了時にデータベース接続を閉じる

	// ルーティングの設定
	r := gin.New()
	// 末尾の / をリダイレクトしない（リダイレクトはミドルウェアを通らずに返るため）。メソッドが違うときは 405 にする
	r.RedirectTrailingSlash = false
	r.HandleMethodNotAllowed = true
	r.Use(secure(allowedOrigin))
	r.POST("/posts", handler.CreateHandler)
	r.GET("/posts", handler.IndexHandler)
	r.GET("/posts/:id", handler.ShowHandler)
	r.PUT("/posts/:id", handler.UpdateHandler)
	r.DELETE("/posts/:id", handler.DeleteHandler)
	r.POST("/signup", handler.SignupHandler)
	r.POST("/confirmcode", handler.ConfirmSignupHandler)
	r.POST("/login", handler.LoginHandler)
	r.POST("/logout", handler.LogoutHandler)
	r.GET("/me", handler.GetMeHandler)
	r.PUT("/me", handler.UpdateMeHandler)

	// APIサーバを起動
	log.Println("APIサーバを起動しました。ポート: " + apiport)
	if err := r.Run(":" + apiport); err != nil {
		log.Fatal(err)
	}
}
