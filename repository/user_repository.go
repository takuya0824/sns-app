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
func (r *Repository) FindUserBySub(sub string) (*model.User, error) {
	query := "SELECT id, cognito_sub, email, display_name, bio, avatar_key, cover_key, signed_out_at FROM users WHERE cognito_sub = ?"

	var u model.User
	err := r.db.QueryRow(query, sub).Scan(&u.ID, &u.CognitoSub, &u.Email, &u.DisplayName, &u.Bio, &u.AvatarKey, &u.CoverKey, &u.SignedOutAt)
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
func (r *Repository) CreateUser(sub, email, displayName string) (*model.User, error) {
	query := "INSERT IGNORE INTO users (cognito_sub, email, display_name) VALUES (?, ?, ?)"

	if _, err := r.db.Exec(query, sub, email, displayName); err != nil {
		log.Printf("ユーザーの登録に失敗しました: %v", err)
		return nil, fmt.Errorf("ユーザーの登録に失敗しました: %w", err)
	}
	return r.FindUserBySub(sub)
}

// 表示名・自己紹介・プロフィール画像・カバー画像を変更する
func (r *Repository) UpdateProfile(userID int, p model.ProfileFields) error {
	query := "UPDATE users SET display_name = ?, bio = ?, avatar_key = ?, cover_key = ? WHERE id = ?"

	if _, err := r.db.Exec(query, p.DisplayName, p.Bio, p.AvatarKey, p.CoverKey, userID); err != nil {
		log.Printf("プロフィールの変更に失敗しました: %v", err)
		return fmt.Errorf("プロフィールの変更に失敗しました: %w", err)
	}
	return nil
}

// プロフィールを取得する。viewerID は、そのユーザーをフォローしているか（IsFollowing）を決めるために使う。
// 見つからなければ ErrNotFound
func (r *Repository) FindProfile(id, viewerID int) (*model.Profile, error) {
	query := `
SELECT u.id, u.display_name, u.bio, u.avatar_key, u.cover_key, f.follower_id IS NOT NULL
FROM users u
LEFT JOIN follows f ON f.follower_id = ? AND f.followee_id = u.id
WHERE u.id = ?`

	var p model.Profile
	err := r.db.QueryRow(query, viewerID, id).Scan(&p.ID, &p.DisplayName, &p.Bio, &p.AvatarKey, &p.CoverKey, &p.IsFollowing)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		log.Printf("プロフィールの取得に失敗しました: %v", err)
		return nil, fmt.Errorf("プロフィールの取得に失敗しました: %w", err)
	}
	return &p, nil
}

// ログアウトした日時を記録する（これ以前に発行されたトークンは currentUser が拒否する）
func (r *Repository) RecordSignOut(sub string) error {
	query := "UPDATE users SET signed_out_at = NOW() WHERE cognito_sub = ?"

	if _, err := r.db.Exec(query, sub); err != nil {
		log.Printf("ログアウト日時の記録に失敗しました: %v", err)
		return fmt.Errorf("ログアウト日時の記録に失敗しました: %w", err)
	}
	return nil
}

// ユーザーがいるかを確かめる
func (r *Repository) UserExists(id int) (bool, error) {
	var exists bool
	if err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", id).Scan(&exists); err != nil {
		log.Printf("ユーザーの確認に失敗しました: %v", err)
		return false, fmt.Errorf("ユーザーの確認に失敗しました: %w", err)
	}
	return exists, nil
}
