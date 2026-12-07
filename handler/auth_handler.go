package handler

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"sns-app/model"
	auth "sns-app/util"

	"github.com/gin-gonic/gin"
)

// POST /signup — Cognito にユーザーを登録する（確認コードがメールで届く）
func (h *Handler) Signup(c *gin.Context) {
	// リクエストボディで受け取る項目を定義
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}

	// リクエストボディの情報を読み取る
	if err := c.ShouldBindJSON(&req); err != nil {
		c.String(http.StatusBadRequest, "リクエストの形式が不正です")
		return
	}

	// 表示名（Cognito の name 属性に入れ、初めて API を使うときに users テーブルへ写す）
	displayName, ok := model.NormalizeDisplayName(req.Name)
	if !ok {
		c.String(http.StatusBadRequest, fmt.Sprintf("表示名は1〜%d文字で入力してください", model.MaxDisplayNameLength))
		return
	}

	if err := h.auth.Signup(req.Email, req.Password, displayName); err != nil {
		log.Println("Signupエラー:", err)
		c.String(http.StatusInternalServerError, "サインアップに失敗しました")
		return
	}

	// ユーザー作成に成功した場合は201 Createdを返す
	c.JSON(http.StatusCreated, gin.H{
		"message": "ユーザー登録が完了しました",
	})
}

// POST /confirmcode — 確認コードでサインアップを確定する
func (h *Handler) ConfirmSignup(c *gin.Context) {
	// リクエストボディの構造体を定義（メールアドレスと確認コードを受け取る）
	var req struct {
		Email            string `json:"email"`
		ConfirmationCode string `json:"confirmation_code"`
	}

	// JSONデコード処理（失敗した場合は400エラーを返す）
	if err := c.ShouldBindJSON(&req); err != nil {
		c.String(http.StatusBadRequest, "リクエストの形式が不正です")
		return
	}

	if err := h.auth.ConfirmCode(req.Email, req.ConfirmationCode); err != nil {
		c.String(http.StatusBadRequest, "確認コードの検証に失敗しました")
		return
	}

	// 成功時のレスポンスをJSON形式で返す
	c.JSON(http.StatusOK, gin.H{
		"message": "サインアップの確認が完了しました",
	})
}

// POST /login — ログインし、アクセストークンを Cookie に入れる
func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.String(http.StatusBadRequest, "リクエストの形式が不正です")
		return
	}

	accessToken, expiresIn, err := h.auth.Login(req.Email, req.Password)
	if err != nil {
		c.String(http.StatusUnauthorized, "ログインに失敗しました")
		return
	}

	// アクセストークンは JavaScript から読めない Cookie に入れ、本文では有効期限だけを返す
	setTokenCookie(c, accessToken, int(expiresIn))
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{
		"expires_at": time.Now().Add(time.Duration(expiresIn) * time.Second).UTC().Format(time.RFC3339),
	})
}

// POST /logout — Cognito のセッションを取り消し、Cookie を消す
// トークンがない・期限切れなどでも、Cookie は消して成功を返す
func (h *Handler) Logout(c *gin.Context) {
	setTokenCookie(c, "", -1)

	tokenUser, err := h.auth.Authenticate(c.Request)
	if err != nil {
		c.Status(http.StatusNoContent)
		return
	}

	if err := h.auth.GlobalSignOut(tokenUser.AccessToken); err != nil {
		log.Printf("Cognito のログアウトに失敗しました: %v", err)
	}
	// Cognito で取り消しても、手元の検証（署名・有効期限）は通ってしまうので、ログアウトした日時を記録して拒否する
	if err := h.users.RecordSignOut(tokenUser.Sub); err != nil {
		c.String(http.StatusInternalServerError, "ログアウトに失敗しました")
		return
	}
	c.Status(http.StatusNoContent)
}

// アクセストークンの Cookie を書く。maxAge が負なら Cookie を消す（Max-Age=0）
func setTokenCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(auth.AccessTokenCookie, value, maxAge, "/", "", true, true)
}
