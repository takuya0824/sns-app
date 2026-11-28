package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"sns-app/model"
	"sns-app/repository"

	"github.com/gorilla/mux"
)

// 投稿の作成・更新で受け取る本文
type postRequest struct {
	Content string `json:"content"`
}

func decodeContent(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req postRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "リクエストの形式が不正です", http.StatusBadRequest)
		return "", false
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		http.Error(w, "投稿の内容を入力してください", http.StatusBadRequest)
		return "", false
	}
	return content, true
}

// 投稿者本人かを確かめる。投稿がなければ 404、本人でなければ 403 を書いて false を返す
func authorizeOwner(w http.ResponseWriter, postID int, user *model.User) bool {
	ownerID, err := repository.FindPostOwner(postID)
	if errors.Is(err, repository.ErrNotFound) {
		http.Error(w, "投稿が見つかりません", http.StatusNotFound)
		return false
	}
	if err != nil {
		http.Error(w, "投稿の取得に失敗しました", http.StatusInternalServerError)
		return false
	}
	if ownerID != user.ID {
		http.Error(w, "この投稿を変更する権限がありません", http.StatusForbidden)
		return false
	}
	return true
}

// Createハンドラ関数
func CreateHandler(w http.ResponseWriter, r *http.Request) {
	user := currentUser(w, r)
	if user == nil {
		return
	}

	content, ok := decodeContent(w, r)
	if !ok {
		return
	}

	// 投稿者はリクエストの本文ではなく、トークンから決める
	id, err := repository.CreatePost(content, user.ID)
	if err != nil {
		http.Error(w, "投稿データの登録に失敗しました", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "登録が成功しました",
		"id":      id,
	})
}

// Indexハンドラ関数
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	user := currentUser(w, r)
	if user == nil {
		return
	}

	posts, err := repository.SearchPostAll(user.ID)
	if err != nil {
		http.Error(w, "投稿データの検索に失敗しました", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, posts)
}

// Showハンドラ関数
func ShowHandler(w http.ResponseWriter, r *http.Request) {
	user := currentUser(w, r)
	if user == nil {
		return
	}

	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	post, err := repository.SearchPost(id, user.ID)
	if errors.Is(err, repository.ErrNotFound) {
		http.Error(w, "投稿が見つかりません", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "投稿データの検索に失敗しました", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, post)
}

// Updateハンドラ関数（投稿者本人だけ）
func UpdateHandler(w http.ResponseWriter, r *http.Request) {
	user := currentUser(w, r)
	if user == nil {
		return
	}

	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	content, ok := decodeContent(w, r)
	if !ok {
		return
	}
	if !authorizeOwner(w, id, user) {
		return
	}

	if err := repository.UpdatePost(id, content); err != nil {
		http.Error(w, "更新処理に失敗しました", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "更新が成功しました",
	})
}

// Deleteハンドラ関数（投稿者本人だけ）
func DeleteHandler(w http.ResponseWriter, r *http.Request) {
	user := currentUser(w, r)
	if user == nil {
		return
	}

	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	if !authorizeOwner(w, id, user) {
		return
	}

	if err := repository.DeletePost(id); err != nil {
		http.Error(w, "削除処理に失敗しました", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "削除が成功しました",
	})
}
