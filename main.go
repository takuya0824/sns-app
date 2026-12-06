package main

import (
	"log"
	"net/http"
	"os"

	"sns-app/handler"
	"sns-app/repository"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func init() {
	// .envファイルから環境変数を読み込む
	godotenv.Load()
}

// 全リクエストに共通のセキュリティの処理
// フロントは同じオリジンから（開発中は Vite のプロキシ経由で）呼ぶので、CORS は許可しない
func secure(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ブラウザに Content-Type を推測させない（JSON やエラーの text/plain を HTML として扱わせない）
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// CSRF 対策: GET・HEAD 以外は、許可したオリジンのページからのリクエストだけを受け付ける
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("Origin") != allowedOrigin {
			http.Error(w, "許可されていないオリジンです", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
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
	r := mux.NewRouter()
	r.HandleFunc("/posts", handler.CreateHandler).Methods("POST")
	r.HandleFunc("/posts", handler.IndexHandler).Methods("GET")
	r.HandleFunc("/posts/{id:[0-9]+}", handler.ShowHandler).Methods("GET")
	r.HandleFunc("/posts/{id:[0-9]+}", handler.UpdateHandler).Methods("PUT")
	r.HandleFunc("/posts/{id:[0-9]+}", handler.DeleteHandler).Methods("DELETE")
	r.HandleFunc("/signup", handler.SignupHandler).Methods("POST")
	r.HandleFunc("/confirmcode", handler.ConfirmSignupHandler).Methods("POST")
	r.HandleFunc("/login", handler.LoginHandler).Methods("POST")
	r.HandleFunc("/logout", handler.LogoutHandler).Methods("POST")
	r.HandleFunc("/me", handler.GetMeHandler).Methods("GET")
	r.HandleFunc("/me", handler.UpdateMeHandler).Methods("PUT")

	// APIサーバを起動
	log.Println("APIサーバを起動しました。ポート: " + apiport)
	if err := http.ListenAndServe(":"+apiport, secure(allowedOrigin, r)); err != nil {
		log.Fatal(err)
	}
}
