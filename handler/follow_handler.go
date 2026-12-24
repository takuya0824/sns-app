package handler

import (
	"net/http"
	"strconv"

	"sns-app/model"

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

// フォローの相手がいるかを確かめる。いなければ 404 を書いて false を返す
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

// 認証して、フォローの相手を確かめる。だめならレスポンスを書いて nil を返す
func (h *Handler) followTarget(c *gin.Context) (*model.User, int) {
	// 数字でない ID は、存在しないパスと同じく認証より先に 404 にする
	followeeID, ok := userID(c)
	if !ok {
		return nil, 0
	}
	user := h.currentUser(c)
	if user == nil {
		return nil, 0
	}
	if !h.ensureUserExists(c, followeeID) {
		return nil, 0
	}
	return user, followeeID
}

// PUT /users/:id/follow — フォローする。すでにフォローしていても成功（何度送っても同じ結果）
func (h *Handler) Follow(c *gin.Context) {
	user, followeeID := h.followTarget(c)
	if user == nil {
		return
	}
	if followeeID == user.ID {
		c.String(http.StatusBadRequest, "自分自身はフォローできません")
		return
	}

	if err := h.users.Follow(user.ID, followeeID); err != nil {
		c.String(http.StatusInternalServerError, "フォローに失敗しました")
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /users/:id/follow — フォローを外す。フォローしていなくても成功
func (h *Handler) Unfollow(c *gin.Context) {
	user, followeeID := h.followTarget(c)
	if user == nil {
		return
	}

	if err := h.users.Unfollow(user.ID, followeeID); err != nil {
		c.String(http.StatusInternalServerError, "フォローの解除に失敗しました")
		return
	}
	c.Status(http.StatusNoContent)
}
