package model

import (
	"strings"
	"time"
	"unicode/utf8"
)

// ユーザー（users テーブル）。Cognito のユーザーと 1 対 1
type User struct {
	ID          int        `json:"id"`
	CognitoSub  string     `json:"-"` // Cognito のユーザー ID。外には出さない
	Email       string     `json:"email"`
	DisplayName string     `json:"display_name"` // 未設定なら空
	SignedOutAt *time.Time `json:"-"`            // 最後にログアウトした日時。これ以前に発行されたトークンは使えない
}

// 表示名の最大文字数（users.display_name の VARCHAR(30) と合わせる）
const MaxDisplayNameLength = 30

// 表示名の前後の空白を取り除き、長さを確かめる
func NormalizeDisplayName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	return name, n >= 1 && n <= MaxDisplayNameLength
}
