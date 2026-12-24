package handler

import (
	"errors"
	"net/http"
	"strconv"

	"sns-app/repository"

	"github.com/gin-gonic/gin"
)

// パスのユーザー ID を読む。数字でなければ 404 を書いて false を返す
func userID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.String(http.StatusNotFound, "ユーザーが見つかりません")
		return 0, false
	}
	return id, true
}

// ユーザーがいるかを確かめる。いなければ 404 を書いて false を返す
func (h *Handler) ensureUserExists(c *gin.Context, id int) bool {
	exists, err := h.users.UserExists(id)
	if err != nil {
		c.String(http.StatusInternalServerError, "ユーザーの確認に失敗しました")
		return false
	}
	if !exists {
		c.String(http.StatusNotFound, "ユーザーが見つかりません")
		return false
	}
	return true
}

// GET /users/:id — プロフィール（表示名・自己紹介・フォローしているか）。メールアドレスは返さない
func (h *Handler) ShowUser(c *gin.Context) {
	// 数字でない ID は、存在しないパスと同じく認証より先に 404 にする
	id, ok := userID(c)
	if !ok {
		return
	}
	user := h.currentUser(c)
	if user == nil {
		return
	}

	profile, err := h.users.FindProfile(id, user.ID)
	if errors.Is(err, repository.ErrNotFound) {
		c.String(http.StatusNotFound, "ユーザーが見つかりません")
		return
	}
	if err != nil {
		c.String(http.StatusInternalServerError, "プロフィールの取得に失敗しました")
		return
	}
	profile.AvatarURL = h.imageURL(profile.AvatarKey)
	profile.CoverURL = h.imageURL(profile.CoverKey)
	c.JSON(http.StatusOK, profile)
}

// GET /users/:id/posts — そのユーザーの投稿の一覧（新しい順）。いないユーザーは 404（0 件の [] と区別する）
func (h *Handler) IndexUserPosts(c *gin.Context) {
	id, ok := userID(c)
	if !ok {
		return
	}
	user := h.currentUser(c)
	if user == nil {
		return
	}
	if !h.ensureUserExists(c, id) {
		return
	}

	posts, err := h.posts.SearchUserPosts(id, user.ID)
	if err != nil {
		c.String(http.StatusInternalServerError, "投稿の取得に失敗しました")
		return
	}
	h.withPostURLs(posts)
	c.JSON(http.StatusOK, posts)
}
