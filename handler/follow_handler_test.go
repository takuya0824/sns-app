package handler

import (
	"net/http"
	"strconv"
	"testing"

	"sns-app/model"
)

func TestFollowAndUnfollow(t *testing.T) {
	s := newTestServer(t)
	me, token := s.login("sub-1", "a@example.com", "A")
	other := s.store.addUser("sub-2", "b@example.com", "B")
	path := "/users/" + strconv.Itoa(other.ID) + "/follow"
	key := [2]int{me.ID, other.ID}

	// 何度送っても同じ結果になる
	for i := 0; i < 2; i++ {
		assertStatus(t, s.do(http.MethodPut, path, "", withCookie(token)), http.StatusNoContent)
		if !s.store.follows[key] {
			t.Fatalf("PUT %d 回目: フォローされていない", i+1)
		}
	}
	for i := 0; i < 2; i++ {
		assertStatus(t, s.do(http.MethodDelete, path, "", withCookie(token)), http.StatusNoContent)
		if s.store.follows[key] {
			t.Fatalf("DELETE %d 回目: フォローが外れていない", i+1)
		}
	}
}

func TestFollow_Errors(t *testing.T) {
	tests := []struct {
		name   string
		method string
		target string // "me"・"other"・"none"（いないユーザー）・"abc"（数字でない）
		login  bool
		fail   string
		want   int
	}{
		{"自分自身はフォローできない", http.MethodPut, "me", true, "", http.StatusBadRequest},
		{"いないユーザー", http.MethodPut, "none", true, "", http.StatusNotFound},
		{"いないユーザー（解除）", http.MethodDelete, "none", true, "", http.StatusNotFound},
		{"数字でない ID は認証より先に 404", http.MethodPut, "abc", false, "", http.StatusNotFound},
		{"ログインしていない", http.MethodPut, "other", false, "", http.StatusUnauthorized},
		{"ログインしていない（解除）", http.MethodDelete, "other", false, "", http.StatusUnauthorized},
		{"ユーザーの確認に失敗", http.MethodPut, "other", true, "UserExists", http.StatusInternalServerError},
		{"フォローに失敗", http.MethodPut, "other", true, "Follow", http.StatusInternalServerError},
		{"解除に失敗", http.MethodDelete, "other", true, "Unfollow", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			me, token := s.login("sub-1", "a@example.com", "A")
			other := s.store.addUser("sub-2", "b@example.com", "B")
			target := map[string]string{"me": strconv.Itoa(me.ID), "other": strconv.Itoa(other.ID), "none": "999", "abc": "abc"}[tt.target]
			opts := []reqOption{}
			if tt.login {
				opts = append(opts, withCookie(token))
			}
			if tt.fail != "" {
				s.store.fail[tt.fail] = errFake
			}

			rec := s.do(tt.method, "/users/"+target+"/follow", "", opts...)

			assertStatus(t, rec, tt.want)
			if tt.method == http.MethodPut && len(s.store.follows) != 0 {
				t.Errorf("失敗したのにフォローされた: %v", s.store.follows)
			}
		})
	}
}

func TestFollow_OtherOrigin(t *testing.T) {
	s := newTestServer(t)
	_, token := s.login("sub-1", "a@example.com", "A")
	other := s.store.addUser("sub-2", "b@example.com", "B")

	rec := s.do(http.MethodPut, "/users/"+strconv.Itoa(other.ID)+"/follow", "", withCookie(token), withOrigin("http://evil.example"))

	assertStatus(t, rec, http.StatusForbidden)
	if len(s.store.follows) != 0 {
		t.Error("ほかのオリジンからのリクエストでフォローされた")
	}
}

func TestIndexPosts_Scope(t *testing.T) {
	s := newTestServer(t)
	me, token := s.login("sub-1", "a@example.com", "A")
	followee := s.store.addUser("sub-2", "b@example.com", "B")
	stranger := s.store.addUser("sub-3", "c@example.com", "C")
	s.store.addPost(me.ID, "自分の投稿")
	s.store.addPost(followee.ID, "フォロー中の人の投稿")
	s.store.addPost(stranger.ID, "フォローしていない人の投稿")
	followPath := "/users/" + strconv.Itoa(followee.ID) + "/follow"
	assertStatus(t, s.do(http.MethodPut, followPath, "", withCookie(token)), http.StatusNoContent)

	list := func(path string) []model.Post {
		t.Helper()
		rec := s.do(http.MethodGet, path, "", withCookie(token))
		assertStatus(t, rec, http.StatusOK)
		var got []model.Post
		decodeJSON(t, rec, &got)
		return got
	}

	all := list("/posts")
	if len(all) != 3 {
		t.Fatalf("すべて: 件数 = %d, want 3", len(all))
	}
	for _, p := range all {
		if want := p.UserID == followee.ID; p.IsFollowing != want {
			t.Errorf("すべて: 投稿 %q の is_following = %v, want %v", p.Content, p.IsFollowing, want)
		}
	}

	following := list("/posts?scope=following")
	if len(following) != 1 || following[0].Content != "フォロー中の人の投稿" {
		t.Fatalf("フォロー中 = %+v, want フォロー中の人の投稿だけ", following)
	}

	// フォローを外すと、フォロー中のタイムラインから消える
	assertStatus(t, s.do(http.MethodDelete, followPath, "", withCookie(token)), http.StatusNoContent)
	if got := list("/posts?scope=following"); len(got) != 0 {
		t.Errorf("フォローを外した後 = %+v, want 空", got)
	}
}

func TestIndexPosts_InvalidScope(t *testing.T) {
	s := newTestServer(t)
	_, token := s.login("sub-1", "a@example.com", "A")

	rec := s.do(http.MethodGet, "/posts?scope=everyone", "", withCookie(token))

	assertStatus(t, rec, http.StatusBadRequest)
	assertBody(t, rec, "scope は following だけを指定できます")
}
