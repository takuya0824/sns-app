package model

import "time"

// 投稿（posts テーブル + 投稿者の表示名）
type Post struct {
	ID              int       `json:"id"`                // ID
	Content         string    `json:"content"`           // 投稿内容（画像があれば空でもよい）
	ImageKey        string    `json:"-"`                 // 投稿の画像の S3 のキー（画像がなければ空）
	ImageURL        string    `json:"image_url"`         // 表示用の URL（handler がキーから作る。画像がなければ空）
	UserID          int       `json:"user_id"`           // 投稿者（users.id）
	AuthorName      string    `json:"author_name"`       // 投稿者の表示名（未設定なら空）
	IsMine          bool      `json:"is_mine"`           // リクエストしたユーザー自身の投稿か
	AuthorAvatarKey string    `json:"-"`                 // 投稿者のプロフィール画像の S3 のキー
	AuthorAvatarURL string    `json:"author_avatar_url"` // 表示用の URL（handler がキーから作る。画像がなければ空）
	CreatedAt       time.Time `json:"created_at"`        // 作成日
	UpdatedAt       time.Time `json:"updated_at"`        // 更新日
}
