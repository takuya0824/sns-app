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

// PUT /me — 表示名と自己紹介の変更（両方を置き換える。bio を省くと空になる）
func (h *Handler) UpdateMe(c *gin.Context) {
	user := h.currentUser(c)
	if user == nil {
		return
	}

	var req struct {
		DisplayName string `json:"display_name"`
		Bio         string `json:"bio"`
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

	bio, ok := model.NormalizeBio(req.Bio)
	if !ok {
		c.String(http.StatusBadRequest, fmt.Sprintf("自己紹介は%d文字以内で入力してください", model.MaxBioLength))
		return
	}

	if err := h.users.UpdateProfile(user.ID, displayName, bio); err != nil {
		c.String(http.StatusInternalServerError, "プロフィールの変更に失敗しました")
		return
	}

	user.DisplayName = displayName
	user.Bio = bio
	c.JSON(http.StatusOK, user)
}
