package handler

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"sns-app/model"
)

func TestShowUser(t *testing.T) {
	s := newTestServer(t)
	me, token := s.login("sub-1", "a@example.com", "A")
	other := s.store.addUser("sub-2", "b@example.com", "B")
	other.Bio = "よろしく"
	path := "/users/" + strconv.Itoa(other.ID)

	rec := s.do(http.MethodGet, path, "", withCookie(token))
	assertStatus(t, rec, http.StatusOK)
	var got map[string]any
	decodeJSON(t, rec, &got)
	want := map[string]any{"id": float64(other.ID), "display_name": "B", "bio": "よろしく", "is_following": false}
	if len(got) != len(want) {
		// メールアドレスなどを出していないこと
		t.Errorf("JSON の項目 = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}

	// フォローすると is_following が true になる
	s.store.follows[[2]int{me.ID, other.ID}] = true
	var profile model.Profile
	decodeJSON(t, s.do(http.MethodGet, path, "", withCookie(token)), &profile)
	if !profile.IsFollowing {
		t.Error("フォローしているのに is_following が false")
	}
}

func TestIndexUserPosts(t *testing.T) {
	s := newTestServer(t)
	me, token := s.login("sub-1", "a@example.com", "A")
	other := s.store.addUser("sub-2", "b@example.com", "B")
	s.store.addPost(other.ID, "1 つ目")
	s.store.addPost(me.ID, "自分の投稿")
	s.store.addPost(other.ID, "2 つ目")
	s.store.follows[[2]int{me.ID, other.ID}] = true

	rec := s.do(http.MethodGet, "/users/"+strconv.Itoa(other.ID)+"/posts", "", withCookie(token))
	assertStatus(t, rec, http.StatusOK)
	var posts []model.Post
	decodeJSON(t, rec, &posts)
	if len(posts) != 2 || posts[0].Content != "2 つ目" || posts[1].Content != "1 つ目" {
		t.Fatalf("投稿 = %+v, want その人の投稿だけを新しい順に", posts)
	}
	if posts[0].IsMine || !posts[0].IsFollowing {
		t.Errorf("is_mine = %v, is_following = %v, want false, true", posts[0].IsMine, posts[0].IsFollowing)
	}

	// 投稿のないユーザーは [] になる（null ではない）
	empty := s.store.addUser("sub-3", "c@example.com", "C")
	rec = s.do(http.MethodGet, "/users/"+strconv.Itoa(empty.ID)+"/posts", "", withCookie(token))
	assertStatus(t, rec, http.StatusOK)
	if body := rec.Body.String(); body != "[]" {
		t.Errorf("本文 = %s, want []", body)
	}
}

func TestUser_Errors(t *testing.T) {
	tests := []struct {
		name  string
		path  string // {other} は相手の ID
		login bool
		fail  string
		want  int
	}{
		{"プロフィール: いないユーザー", "/users/999", true, "", http.StatusNotFound},
		{"プロフィール: 数字でない ID は認証より先に 404", "/users/abc", false, "", http.StatusNotFound},
		{"プロフィール: ログインしていない", "/users/{other}", false, "", http.StatusUnauthorized},
		{"プロフィール: DB のエラー", "/users/{other}", true, "FindProfile", http.StatusInternalServerError},
		{"投稿: いないユーザー", "/users/999/posts", true, "", http.StatusNotFound},
		{"投稿: 数字でない ID は認証より先に 404", "/users/abc/posts", false, "", http.StatusNotFound},
		{"投稿: ログインしていない", "/users/{other}/posts", false, "", http.StatusUnauthorized},
		{"投稿: ユーザーの確認のエラー", "/users/{other}/posts", true, "UserExists", http.StatusInternalServerError},
		{"投稿: DB のエラー", "/users/{other}/posts", true, "SearchUserPosts", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			_, token := s.login("sub-1", "a@example.com", "A")
			other := s.store.addUser("sub-2", "b@example.com", "B")
			if tt.fail != "" {
				s.store.fail[tt.fail] = errFake
			}
			var opts []reqOption
			if tt.login {
				opts = append(opts, withCookie(token))
			}
			path := strings.ReplaceAll(tt.path, "{other}", strconv.Itoa(other.ID))

			assertStatus(t, s.do(http.MethodGet, path, "", opts...), tt.want)
		})
	}
}
