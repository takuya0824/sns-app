package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sns-app/model"
)

// 投稿と投稿者の表示名、リクエストしたユーザー（1 つ目の ? に渡す）が投稿者をフォローしているかを取得する SELECT
// LEFT JOIN なので、フォローしていなければ f の列は NULL になる
const selectPost = `
SELECT p.id, p.content, p.user_id, u.display_name, f.follower_id IS NOT NULL, p.created_at, p.updated_at
FROM posts p
JOIN users u ON u.id = p.user_id
LEFT JOIN follows f ON f.follower_id = ? AND f.followee_id = p.user_id`

// 1 行を Post に読み込む（*sql.Row と *sql.Rows のどちらでも使う）
func scanPost(row interface{ Scan(...any) error }, viewerID int) (model.Post, error) {
	var post model.Post
	err := row.Scan(&post.ID, &post.Content, &post.UserID, &post.AuthorName, &post.IsFollowing, &post.CreatedAt, &post.UpdatedAt)
	post.IsMine = post.UserID == viewerID
	return post, err
}

// 投稿の新規登録
func (r *Repository) CreatePost(content string, userID int) (int, error) {
	query := "INSERT INTO posts (content, user_id) VALUES (?, ?)"

	result, err := r.db.Exec(query, content, userID)
	if err != nil {
		log.Printf("投稿の新規登録に失敗しました: %v", err)
		return 0, fmt.Errorf("投稿の新規登録に失敗しました: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("新規登録IDの取得に失敗しました: %v", err)
		return 0, fmt.Errorf("新規登録IDの取得に失敗しました: %w", err)
	}

	return int(id), nil
}

// 投稿の一覧検索（新しい順）。viewerID は、自分の投稿か（IsMine）・投稿者をフォローしているか（IsFollowing）を決めるために使う
// followingOnly なら、フォローしている人の投稿だけにする（自分の投稿は入らない）
func (r *Repository) SearchPostAll(viewerID int, followingOnly bool) ([]model.Post, error) {
	query := selectPost
	if followingOnly {
		query += " WHERE f.follower_id IS NOT NULL"
	}
	return r.searchPosts(query+" ORDER BY p.id DESC", viewerID)
}

// あるユーザーの投稿の一覧（新しい順）
func (r *Repository) SearchUserPosts(userID, viewerID int) ([]model.Post, error) {
	return r.searchPosts(selectPost+" WHERE p.user_id = ? ORDER BY p.id DESC", viewerID, userID)
}

// 一覧の SELECT を実行して読み込む。viewerID は selectPost の 1 つ目の ? に、args はその後ろの ? に渡す
func (r *Repository) searchPosts(query string, viewerID int, args ...any) ([]model.Post, error) {
	rows, err := r.db.Query(query, append([]any{viewerID}, args...)...)
	if err != nil {
		log.Printf("投稿の一覧検索に失敗しました: %v", err)
		return nil, fmt.Errorf("投稿の一覧検索に失敗しました: %w", err)
	}
	defer rows.Close()

	// 0 件のときも JSON で null ではなく [] を返すように、空のスライスで始める
	posts := make([]model.Post, 0)
	for rows.Next() {
		post, err := scanPost(rows, viewerID)
		if err != nil {
			log.Printf("投稿データの読み取りに失敗しました: %v", err)
			return nil, fmt.Errorf("投稿データの読み取りに失敗しました: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		log.Printf("投稿データの読み取りに失敗しました: %v", err)
		return nil, fmt.Errorf("投稿データの読み取りに失敗しました: %w", err)
	}

	return posts, nil
}

// 投稿の詳細検索。見つからなければ ErrNotFound
func (r *Repository) SearchPost(id int, viewerID int) (model.Post, error) {
	post, err := scanPost(r.db.QueryRow(selectPost+" WHERE p.id = ?", viewerID, id), viewerID)
	if errors.Is(err, sql.ErrNoRows) {
		return post, ErrNotFound
	}
	if err != nil {
		log.Printf("投稿の詳細検索に失敗しました: %v", err)
		return post, fmt.Errorf("投稿の詳細検索に失敗しました: %w", err)
	}
	return post, nil
}

// 投稿者の ID を取得する。投稿がなければ ErrNotFound
func (r *Repository) FindPostOwner(id int) (int, error) {
	var userID int
	err := r.db.QueryRow("SELECT user_id FROM posts WHERE id = ?", id).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		log.Printf("投稿者の取得に失敗しました: %v", err)
		return 0, fmt.Errorf("投稿者の取得に失敗しました: %w", err)
	}
	return userID, nil
}

// 投稿の更新（投稿者の確認は呼び出し側で行う）
func (r *Repository) UpdatePost(id int, content string) error {
	query := "UPDATE posts SET content = ? WHERE id = ?"

	if _, err := r.db.Exec(query, content, id); err != nil {
		log.Printf("投稿の更新に失敗しました: %v", err)
		return fmt.Errorf("投稿の更新に失敗しました: %w", err)
	}
	return nil
}

// 投稿の削除（投稿者の確認は呼び出し側で行う）
func (r *Repository) DeletePost(id int) error {
	query := "DELETE FROM posts WHERE id = ?"

	if _, err := r.db.Exec(query, id); err != nil {
		log.Printf("投稿の削除に失敗しました: %v", err)
		return fmt.Errorf("投稿の削除に失敗しました: %w", err)
	}
	return nil
}
