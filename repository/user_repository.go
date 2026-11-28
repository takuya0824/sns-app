package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"sns-app/model"
)

// 見つからなかったときのエラー（ユーザー・投稿で共通）
var ErrNotFound = errors.New("not found")

// Cognito のユーザー ID からユーザーを探す
func FindUserBySub(sub string) (*model.User, error) {
	query := "SELECT id, cognito_sub, email, display_name FROM users WHERE cognito_sub = ?"

	var u model.User
	err := db.QueryRow(query, sub).Scan(&u.ID, &u.CognitoSub, &u.Email, &u.DisplayName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		log.Printf("ユーザーの検索に失敗しました: %v", err)
		return nil, fmt.Errorf("ユーザーの検索に失敗しました: %w", err)
	}
	return &u, nil
}

// ユーザーを登録する。同じ sub のユーザーがすでにいれば（同時に初回アクセスが来た場合など）何もしない
func CreateUser(sub, email, displayName string) (*model.User, error) {
	query := "INSERT IGNORE INTO users (cognito_sub, email, display_name) VALUES (?, ?, ?)"

	if _, err := db.Exec(query, sub, email, displayName); err != nil {
		log.Printf("ユーザーの登録に失敗しました: %v", err)
		return nil, fmt.Errorf("ユーザーの登録に失敗しました: %w", err)
	}
	return FindUserBySub(sub)
}

// 表示名を変更する
func UpdateDisplayName(userID int, displayName string) error {
	query := "UPDATE users SET display_name = ? WHERE id = ?"

	if _, err := db.Exec(query, displayName, userID); err != nil {
		log.Printf("表示名の変更に失敗しました: %v", err)
		return fmt.Errorf("表示名の変更に失敗しました: %w", err)
	}
	return nil
}
