package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"sns-app/model"
	"sns-app/repository"
	auth "sns-app/util"
)

// リクエストのトークンを検証し、リクエストしたユーザーを返す
// users テーブルにまだいなければ、Cognito からメールアドレスと表示名を取得して登録する
// 失敗したときはエラーのレスポンスを書いて nil を返すので、呼び出し側はそのまま return する
func currentUser(w http.ResponseWriter, r *http.Request) *model.User {
	tokenUser, err := auth.Authenticate(r)
	if errors.Is(err, auth.ErrUnauthorized) {
		http.Error(w, "認証エラー", http.StatusUnauthorized)
		return nil
	}
	if err != nil {
		log.Printf("認証の確認に失敗しました: %v", err)
		http.Error(w, "認証の確認に失敗しました", http.StatusInternalServerError)
		return nil
	}

	user, err := repository.FindUserBySub(tokenUser.Sub)
	if err == nil {
		// ログアウトより前に発行されたトークンは使えない
		// （iat も signed_out_at も秒単位なので、同じ秒に発行されたものも拒否する）
		if user.SignedOutAt != nil && !tokenUser.IssuedAt.After(*user.SignedOutAt) {
			http.Error(w, "認証エラー", http.StatusUnauthorized)
			return nil
		}
		return user
	}
	if !errors.Is(err, repository.ErrNotFound) {
		http.Error(w, "ユーザーの取得に失敗しました", http.StatusInternalServerError)
		return nil
	}

	// 初めてのアクセス
	email, name, err := auth.GetUserProfile(tokenUser.AccessToken)
	if err != nil {
		log.Printf("Cognito からのユーザー情報の取得に失敗しました: %v", err)
		http.Error(w, "ユーザー情報の取得に失敗しました", http.StatusInternalServerError)
		return nil
	}
	// 表示名が登録されていない・長すぎる場合は空にしておき、画面で設定してもらう
	displayName, ok := model.NormalizeDisplayName(name)
	if !ok {
		displayName = ""
	}

	user, err = repository.CreateUser(tokenUser.Sub, email, displayName)
	if err != nil {
		http.Error(w, "ユーザーの登録に失敗しました", http.StatusInternalServerError)
		return nil
	}
	return user
}

// JSON のレスポンスを返す
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("レスポンスの書き込みに失敗しました: %v", err)
	}
}
