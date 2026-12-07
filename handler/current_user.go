package handler

import (
	"errors"
	"log"
	"net/http"

	"sns-app/model"
	"sns-app/repository"
	auth "sns-app/util"

	"github.com/gin-gonic/gin"
)

// リクエストのトークンを検証し、リクエストしたユーザーを返す
// users テーブルにまだいなければ、Cognito からメールアドレスと表示名を取得して登録する
// 失敗したときはエラーのレスポンスを書いて nil を返すので、呼び出し側はそのまま return する
func (h *Handler) currentUser(c *gin.Context) *model.User {
	tokenUser, err := h.auth.Authenticate(c.Request)
	if errors.Is(err, auth.ErrUnauthorized) {
		c.String(http.StatusUnauthorized, "認証エラー")
		return nil
	}
	if err != nil {
		log.Printf("認証の確認に失敗しました: %v", err)
		c.String(http.StatusInternalServerError, "認証の確認に失敗しました")
		return nil
	}

	user, err := h.users.FindUserBySub(tokenUser.Sub)
	if err == nil {
		// ログアウトより前に発行されたトークンは使えない
		// （iat も signed_out_at も秒単位なので、同じ秒に発行されたものも拒否する）
		if user.SignedOutAt != nil && !tokenUser.IssuedAt.After(*user.SignedOutAt) {
			c.String(http.StatusUnauthorized, "認証エラー")
			return nil
		}
		return user
	}
	if !errors.Is(err, repository.ErrNotFound) {
		c.String(http.StatusInternalServerError, "ユーザーの取得に失敗しました")
		return nil
	}

	// 初めてのアクセス
	email, name, err := h.auth.GetUserProfile(tokenUser.AccessToken)
	if err != nil {
		log.Printf("Cognito からのユーザー情報の取得に失敗しました: %v", err)
		c.String(http.StatusInternalServerError, "ユーザー情報の取得に失敗しました")
		return nil
	}
	// 表示名が登録されていない・長すぎる場合は空にしておき、画面で設定してもらう
	displayName, ok := model.NormalizeDisplayName(name)
	if !ok {
		displayName = ""
	}

	user, err = h.users.CreateUser(tokenUser.Sub, email, displayName)
	if err != nil {
		c.String(http.StatusInternalServerError, "ユーザーの登録に失敗しました")
		return nil
	}
	return user
}
