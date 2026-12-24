package repository

import (
	"fmt"
	"log"
)

// フォローする。すでにフォローしていれば何もしない
// INSERT IGNORE は、重複だけでなく外部キー・CHECK の違反も警告にして通してしまうので、重複だけを無視する ON DUPLICATE KEY UPDATE を使う
func (r *Repository) Follow(followerID, followeeID int) error {
	query := "INSERT INTO follows (follower_id, followee_id) VALUES (?, ?) ON DUPLICATE KEY UPDATE follower_id = follower_id"

	if _, err := r.db.Exec(query, followerID, followeeID); err != nil {
		log.Printf("フォローに失敗しました: %v", err)
		return fmt.Errorf("フォローに失敗しました: %w", err)
	}
	return nil
}

// フォローを外す。フォローしていなければ何もしない
func (r *Repository) Unfollow(followerID, followeeID int) error {
	query := "DELETE FROM follows WHERE follower_id = ? AND followee_id = ?"

	if _, err := r.db.Exec(query, followerID, followeeID); err != nil {
		log.Printf("フォローの解除に失敗しました: %v", err)
		return fmt.Errorf("フォローの解除に失敗しました: %w", err)
	}
	return nil
}
