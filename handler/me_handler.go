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
	h.withUserURLs(user)
	c.JSON(http.StatusOK, user)
}

// PUT /me — 表示名・自己紹介・プロフィール画像・カバー画像の変更（すべてを置き換える。省いた項目は空になる）。
// 画像は POST /uploads でアップロードしたキーを送る。空にすると画像を外す
func (h *Handler) UpdateMe(c *gin.Context) {
	user := h.currentUser(c)
	if user == nil {
		return
	}

	var req struct {
		DisplayName string `json:"display_name"`
		Bio         string `json:"bio"`
		AvatarKey   string `json:"avatar_key"`
		CoverKey    string `json:"cover_key"`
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

	if !h.checkImageKey(c, user.ID, "avatar", req.AvatarKey, user.AvatarKey) ||
		!h.checkImageKey(c, user.ID, "cover", req.CoverKey, user.CoverKey) {
		return
	}

	fields := model.ProfileFields{DisplayName: displayName, Bio: bio, AvatarKey: req.AvatarKey, CoverKey: req.CoverKey}
	if err := h.users.UpdateProfile(user.ID, fields); err != nil {
		c.String(http.StatusInternalServerError, "プロフィールの変更に失敗しました")
		return
	}

	// 替えた・外した画像は、もう使わないので消す
	if user.AvatarKey != req.AvatarKey {
		h.deleteImage(c, user.AvatarKey)
	}
	if user.CoverKey != req.CoverKey {
		h.deleteImage(c, user.CoverKey)
	}

	user.DisplayName = displayName
	user.Bio = bio
	user.AvatarKey = req.AvatarKey
	user.CoverKey = req.CoverKey
	h.withUserURLs(user)
	c.JSON(http.StatusOK, user)
}
