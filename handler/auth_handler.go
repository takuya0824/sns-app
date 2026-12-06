package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"sns-app/model"
	"sns-app/repository"
	auth "sns-app/util"

	"github.com/aws/aws-sdk-go/aws"
)

func SignupHandler(w http.ResponseWriter, r *http.Request) {
	// リクエストボディで受け取る項目を定義
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}

	// リクエストボディの情報を読み取る
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "リクエストの形式が不正です", http.StatusBadRequest)
		return
	}

	// 表示名（Cognito の name 属性に入れ、初めて API を使うときに users テーブルへ写す）
	displayName, ok := model.NormalizeDisplayName(req.Name)
	if !ok {
		http.Error(w, fmt.Sprintf("表示名は1〜%d文字で入力してください", model.MaxDisplayNameLength), http.StatusBadRequest)
		return
	}

	// CognitoのクライアントIDとシークレットを環境変数から取得
	clientID := os.Getenv("COGNITO_CLIENT_ID")
	clientSecret := os.Getenv("COGNITO_CLIENT_SECRET")

	// サインアップ処理を実行
	_, err := auth.Signup(clientID, clientSecret, req.Email, req.Password, displayName)
	if err != nil {
		log.Println("Signupエラー:", err)
		http.Error(w, "サインアップに失敗しました", http.StatusInternalServerError)
		return
	}

	// ユーザー作成に成功した場合は201 Createdを返す
	writeJSON(w, http.StatusCreated, map[string]string{
		"message": "ユーザー登録が完了しました",
	})
}

// ConfirmSignupハンドラ関数
func ConfirmSignupHandler(w http.ResponseWriter, r *http.Request) {
	// リクエストボディの構造体を定義（メールアドレスと確認コードを受け取る）
	var req struct {
		Email            string `json:"email"`
		ConfirmationCode string `json:"confirmation_code"`
	}

	// JSONデコード処理（失敗した場合は400エラーを返す）
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "リクエストの形式が不正です", http.StatusBadRequest)
		return
	}

	// 環境変数からCognitoのクライアントIDとシークレットを取得
	clientID := os.Getenv("COGNITO_CLIENT_ID")
	clientSecret := os.Getenv("COGNITO_CLIENT_SECRET")

	// 確認コードをCognitoに送信してサインアップを確定
	_, err := auth.ConfirmCode(clientID, clientSecret, req.Email, req.ConfirmationCode)
	if err != nil {
		http.Error(w, "確認コードの検証に失敗しました", http.StatusBadRequest)
		return
	}

	// 成功時のレスポンスをJSON形式で返す
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "サインアップの確認が完了しました",
	})
}

// Loginハンドラ関数
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "リクエストの形式が不正です", http.StatusBadRequest)
		return
	}

	clientID := os.Getenv("COGNITO_CLIENT_ID")
	clientSecret := os.Getenv("COGNITO_CLIENT_SECRET")

	authResult, err := auth.Login(clientID, clientSecret, req.Email, req.Password)
	if err != nil {
		http.Error(w, "ログインに失敗しました", http.StatusUnauthorized)
		return
	}

	// アクセストークンは JavaScript から読めない Cookie に入れ、本文では有効期限だけを返す
	expiresIn := aws.Int64Value(authResult.ExpiresIn)
	setTokenCookie(w, aws.StringValue(authResult.AccessToken), int(expiresIn))
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{
		"expires_at": time.Now().Add(time.Duration(expiresIn) * time.Second).UTC().Format(time.RFC3339),
	})
}

// POST /logout — Cognito のセッションを取り消し、Cookie を消す
// トークンがない・期限切れなどでも、Cookie は消して成功を返す
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	setTokenCookie(w, "", -1)

	tokenUser, err := auth.Authenticate(r)
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if err := auth.GlobalSignOut(tokenUser.AccessToken); err != nil {
		log.Printf("Cognito のログアウトに失敗しました: %v", err)
	}
	// Cognito で取り消しても、手元の検証（署名・有効期限）は通ってしまうので、ログアウトした日時を記録して拒否する
	if err := repository.RecordSignOut(tokenUser.Sub); err != nil {
		http.Error(w, "ログアウトに失敗しました", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// アクセストークンの Cookie を書く。maxAge が負なら Cookie を消す（Max-Age=0）
func setTokenCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.AccessTokenCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}
