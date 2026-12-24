package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"sns-app/model"
	"sns-app/repository"

	"github.com/gin-gonic/gin"
)

// 投稿の作成・更新で受け取る本文。画像は作成のときだけ受け取る（更新では変えない）
type postRequest struct {
	Content  string `json:"content"`
	ImageKey string `json:"image_key"`
}

func decodePost(c *gin.Context) (postRequest, bool) {
	var req postRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.String(http.StatusBadRequest, "リクエストの形式が不正です")
		return req, false
	}
	req.Content = strings.TrimSpace(req.Content)
	return req, true
}

// 本文と画像のどちらもない投稿は受け付けない。だめなら 400 を書いて false を返す
func requireContent(c *gin.Context, content, imageKey string) bool {
	if content == "" && imageKey == "" {
		c.String(http.StatusBadRequest, "投稿の内容を入力するか、画像を選んでください")
		return false
	}
	return true
}

// パスの投稿 ID を読む。数字でなければ 404 を書いて false を返す
func postID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.String(http.StatusNotFound, "投稿が見つかりません")
		return 0, false
	}
	return id, true
}

// 投稿者本人かを確かめ、投稿の画像のキーを返す。投稿がなければ 404、本人でなければ 403 を書いて false を返す
func (h *Handler) authorizeOwner(c *gin.Context, postID int, user *model.User) (imageKey string, ok bool) {
	ownerID, imageKey, err := h.posts.FindPostOwner(postID)
	if errors.Is(err, repository.ErrNotFound) {
		c.String(http.StatusNotFound, "投稿が見つかりません")
		return "", false
	}
	if err != nil {
		c.String(http.StatusInternalServerError, "投稿の取得に失敗しました")
		return "", false
	}
	if ownerID != user.ID {
		c.String(http.StatusForbidden, "この投稿を変更する権限がありません")
		return "", false
	}
	return imageKey, true
}

// POST /posts — 投稿を作成する
func (h *Handler) CreatePost(c *gin.Context) {
	user := h.currentUser(c)
	if user == nil {
		return
	}

	req, ok := decodePost(c)
	if !ok || !requireContent(c, req.Content, req.ImageKey) {
		return
	}
	// 画像は、自分の users/{id}/post/ にアップロードしたものだけ
	if !h.checkImageKey(c, user.ID, "post", req.ImageKey, "") {
		return
	}

	// 投稿者はリクエストの本文ではなく、トークンから決める
	id, err := h.posts.CreatePost(req.Content, req.ImageKey, user.ID)
	if err != nil {
		c.String(http.StatusInternalServerError, "投稿データの登録に失敗しました")
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "登録が成功しました",
		"id":      id,
	})
}

// GET /posts — 投稿の一覧（新しい順）。?scope=following なら、フォローしている人の投稿だけ
func (h *Handler) IndexPosts(c *gin.Context) {
	user := h.currentUser(c)
	if user == nil {
		return
	}

	var followingOnly bool
	switch c.Query("scope") {
	case "":
	case "following":
		followingOnly = true
	default:
		c.String(http.StatusBadRequest, "scope は following だけを指定できます")
		return
	}

	posts, err := h.posts.SearchPostAll(user.ID, followingOnly)
	if err != nil {
		c.String(http.StatusInternalServerError, "投稿データの検索に失敗しました")
		return
	}

	h.withPostURLs(posts)
	c.JSON(http.StatusOK, posts)
}

// GET /posts/:id — 投稿の詳細
func (h *Handler) ShowPost(c *gin.Context) {
	// 数字でない ID は、存在しないパスと同じく認証より先に 404 にする
	id, ok := postID(c)
	if !ok {
		return
	}

	user := h.currentUser(c)
	if user == nil {
		return
	}

	post, err := h.posts.SearchPost(id, user.ID)
	if errors.Is(err, repository.ErrNotFound) {
		c.String(http.StatusNotFound, "投稿が見つかりません")
		return
	}
	if err != nil {
		c.String(http.StatusInternalServerError, "投稿データの検索に失敗しました")
		return
	}

	h.withPostURL(&post)
	c.JSON(http.StatusOK, post)
}

// PUT /posts/:id — 投稿の更新（投稿者本人だけ）
func (h *Handler) UpdatePost(c *gin.Context) {
	// 数字でない ID は、存在しないパスと同じく認証より先に 404 にする
	id, ok := postID(c)
	if !ok {
		return
	}

	user := h.currentUser(c)
	if user == nil {
		return
	}

	req, ok := decodePost(c)
	if !ok {
		return
	}
	imageKey, ok := h.authorizeOwner(c, id, user)
	// 画像のある投稿だけ、本文を空にできる
	if !ok || !requireContent(c, req.Content, imageKey) {
		return
	}

	if err := h.posts.UpdatePost(id, req.Content); err != nil {
		c.String(http.StatusInternalServerError, "更新処理に失敗しました")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "更新が成功しました",
	})
}

// DELETE /posts/:id — 投稿の削除（投稿者本人だけ）
func (h *Handler) DeletePost(c *gin.Context) {
	// 数字でない ID は、存在しないパスと同じく認証より先に 404 にする
	id, ok := postID(c)
	if !ok {
		return
	}

	user := h.currentUser(c)
	if user == nil {
		return
	}

	imageKey, ok := h.authorizeOwner(c, id, user)
	if !ok {
		return
	}

	if err := h.posts.DeletePost(id); err != nil {
		c.String(http.StatusInternalServerError, "削除処理に失敗しました")
		return
	}
	h.deleteImage(c, imageKey)

	c.JSON(http.StatusOK, gin.H{
		"message": "削除が成功しました",
	})
}
