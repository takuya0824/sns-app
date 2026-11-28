package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"sns-app/model"
	"sns-app/repository"
)

// GET /me — ログインしているユーザーの情報
func GetMeHandler(w http.ResponseWriter, r *http.Request) {
	user := currentUser(w, r)
	if user == nil {
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// PUT /me — 表示名の変更
func UpdateMeHandler(w http.ResponseWriter, r *http.Request) {
	user := currentUser(w, r)
	if user == nil {
		return
	}

	var req struct {
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "リクエストの形式が不正です", http.StatusBadRequest)
		return
	}

	displayName, ok := model.NormalizeDisplayName(req.DisplayName)
	if !ok {
		http.Error(w, fmt.Sprintf("表示名は1〜%d文字で入力してください", model.MaxDisplayNameLength), http.StatusBadRequest)
		return
	}

	if err := repository.UpdateDisplayName(user.ID, displayName); err != nil {
		http.Error(w, "表示名の変更に失敗しました", http.StatusInternalServerError)
		return
	}

	user.DisplayName = displayName
	writeJSON(w, http.StatusOK, user)
}
