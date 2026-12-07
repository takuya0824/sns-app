package handler

import (
	"fmt"
	"net/http"

	"sns-app/model"

	"github.com/gin-gonic/gin"
)

// GET /me — ログインしているユーザーの情報
func (h *Handler) GetMe(c *gin.Context) {
	user := h.currentUser(c)
	if user == nil {
		return
	}
	c.JSON(http.StatusOK, user)
}

// PUT /me — 表示名の変更
func (h *Handler) UpdateMe(c *gin.Context) {
	user := h.currentUser(c)
	if user == nil {
		return
	}

	var req struct {
		DisplayName string `json:"display_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.String(http.StatusBadRequest, "リクエストの形式が不正です")
		return
	}

	displayName, ok := model.NormalizeDisplayName(req.DisplayName)
	if !ok {
		c.String(http.StatusBadRequest, fmt.Sprintf("表示名は1〜%d文字で入力してください", model.MaxDisplayNameLength))
		return
	}

	if err := h.users.UpdateDisplayName(user.ID, displayName); err != nil {
		c.String(http.StatusInternalServerError, "表示名の変更に失敗しました")
		return
	}

	user.DisplayName = displayName
	c.JSON(http.StatusOK, user)
}
