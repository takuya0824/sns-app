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

// 投稿の作成・更新で受け取る本文
type postRequest struct {
	Content string `json:"content"`
}

func decodeContent(c *gin.Context) (string, bool) {
	var req postRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.String(http.StatusBadRequest, "リクエストの形式が不正です")
		return "", false
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		c.String(http.StatusBadRequest, "投稿の内容を入力してください")
		return "", false
	}
	return content, true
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

// 投稿者本人かを確かめる。投稿がなければ 404、本人でなければ 403 を書いて false を返す
func (h *Handler) authorizeOwner(c *gin.Context, postID int, user *model.User) bool {
	ownerID, err := h.posts.FindPostOwner(postID)
	if errors.Is(err, repository.ErrNotFound) {
		c.String(http.StatusNotFound, "投稿が見つかりません")
		return false
	}
	if err != nil {
		c.String(http.StatusInternalServerError, "投稿の取得に失敗しました")
		return false
	}
	if ownerID != user.ID {
		c.String(http.StatusForbidden, "この投稿を変更する権限がありません")
		return false
	}
	return true
}

// POST /posts — 投稿を作成する
func (h *Handler) CreatePost(c *gin.Context) {
	user := h.currentUser(c)
	if user == nil {
		return
	}

	content, ok := decodeContent(c)
	if !ok {
		return
	}

	// 投稿者はリクエストの本文ではなく、トークンから決める
	id, err := h.posts.CreatePost(content, user.ID)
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

	post.AuthorAvatarURL = h.imageURL(post.AuthorAvatarKey)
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

	content, ok := decodeContent(c)
	if !ok {
		return
	}
	if !h.authorizeOwner(c, id, user) {
		return
	}

	if err := h.posts.UpdatePost(id, content); err != nil {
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

	if !h.authorizeOwner(c, id, user) {
		return
	}

	if err := h.posts.DeletePost(id); err != nil {
		c.String(http.StatusInternalServerError, "削除処理に失敗しました")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "削除が成功しました",
	})
}
