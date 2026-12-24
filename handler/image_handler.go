package handler

import (
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"strings"

	"sns-app/model"

	"github.com/gin-gonic/gin"
)

// 受け付ける画像の種類と、キーに付ける拡張子
var imageExtensions = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
}

// 画像の用途。キーは users/{ユーザー ID}/{用途}/ の下に置く
var imageKinds = map[string]bool{"avatar": true, "cover": true, "post": true}

func imagePrefix(userID int, kind string) string {
	return fmt.Sprintf("users/%d/%s/", userID, kind)
}

// POST /uploads — 画像をブラウザから S3 へ直接アップロードするための署名付き POST を返す。
// キーはサーバーが決める（自分のフォルダの下、名前はランダム）。保存するには、返した key を PUT /me で送る
func (h *Handler) CreateUpload(c *gin.Context) {
	user := h.currentUser(c)
	if user == nil {
		return
	}

	var req struct {
		Kind        string `json:"kind"`
		ContentType string `json:"content_type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.String(http.StatusBadRequest, "リクエストの形式が不正です")
		return
	}
	if !imageKinds[req.Kind] {
		c.String(http.StatusBadRequest, "kind は avatar・cover・post のどれかを指定してください")
		return
	}
	ext, ok := imageExtensions[req.ContentType]
	if !ok {
		c.String(http.StatusBadRequest, "JPEG か PNG の画像を選んでください")
		return
	}

	key := imagePrefix(user.ID, req.Kind) + strings.ToLower(rand.Text()) + "." + ext
	url, fields, err := h.storage.PresignUpload(c.Request.Context(), key, req.ContentType)
	if err != nil {
		log.Print(err)
		c.String(http.StatusInternalServerError, "アップロードの準備に失敗しました")
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url, "fields": fields, "key": key})
}

// 保存しようとしている画像のキーを確かめる。空（画像を外す）と今のままのキーは、そのまま通す。
// 自分のフォルダのキーで、S3 にアップロードされていなければならない（他人の画像を登録させないため）。
// だめならレスポンスを書いて false を返す
func (h *Handler) checkImageKey(c *gin.Context, userID int, kind, key, current string) bool {
	if key == "" || key == current {
		return true
	}
	if !strings.HasPrefix(key, imagePrefix(userID, kind)) {
		c.String(http.StatusBadRequest, "画像のキーが不正です")
		return false
	}
	exists, err := h.storage.Exists(c.Request.Context(), key)
	if err != nil {
		log.Print(err)
		c.String(http.StatusInternalServerError, "画像の確認に失敗しました")
		return false
	}
	if !exists {
		c.String(http.StatusBadRequest, "画像がアップロードされていません")
		return false
	}
	return true
}

// 使わなくなった画像を消す。DB の更新の後に呼ぶので、失敗してもログに残すだけにする
func (h *Handler) deleteImage(c *gin.Context, key string) {
	if key == "" {
		return
	}
	if err := h.storage.Delete(c.Request.Context(), key); err != nil {
		log.Print(err)
	}
}

// キーから表示用の URL を作る。画像がなければ空（画面は代わりの表示をする）
func (h *Handler) imageURL(key string) string {
	if key == "" {
		return ""
	}
	return h.storage.ImageURL(key)
}

func (h *Handler) withUserURLs(u *model.User) {
	u.AvatarURL = h.imageURL(u.AvatarKey)
	u.CoverURL = h.imageURL(u.CoverKey)
}

func (h *Handler) withPostURL(p *model.Post) {
	p.AuthorAvatarURL = h.imageURL(p.AuthorAvatarKey)
	p.ImageURL = h.imageURL(p.ImageKey)
}

func (h *Handler) withPostURLs(posts []model.Post) {
	for i := range posts {
		h.withPostURL(&posts[i])
	}
}
