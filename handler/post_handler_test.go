package handler

import (
	"net/http"
	"strconv"
	"testing"

	"sns-app/model"
)

func TestIndexPosts(t *testing.T) {
	s := newTestServer(t)
	me, token := s.login("sub-1", "a@example.com", "A")
	other := s.store.addUser("sub-2", "b@example.com", "B")
	s.store.addPost(me.ID, "自分の投稿")
	s.store.addPost(other.ID, "ほかの人の投稿")

	rec := s.do(http.MethodGet, "/posts", "", withCookie(token))

	assertStatus(t, rec, http.StatusOK)
	var got []model.Post
	decodeJSON(t, rec, &got)
	if len(got) != 2 || got[0].Content != "ほかの人の投稿" || got[1].Content != "自分の投稿" {
		t.Fatalf("一覧 = %+v", got)
	}
	if got[0].IsMine || !got[1].IsMine {
		t.Errorf("is_mine = %v, %v, want false, true", got[0].IsMine, got[1].IsMine)
	}
	if s.store.lastViewer != me.ID {
		t.Errorf("viewerID = %d, want %d（リクエストしたユーザー）", s.store.lastViewer, me.ID)
	}
}

func TestIndexPosts_Empty(t *testing.T) {
	s := newTestServer(t)
	_, token := s.login("sub-1", "a@example.com", "A")

	rec := s.do(http.MethodGet, "/posts", "", withCookie(token))

	assertStatus(t, rec, http.StatusOK)
	assertBody(t, rec, "[]") // null ではなく []
}

func TestIndexPosts_Errors(t *testing.T) {
	s := newTestServer(t)
	assertStatus(t, s.do(http.MethodGet, "/posts", ""), http.StatusUnauthorized)

	_, token := s.login("sub-1", "a@example.com", "A")
	s.store.fail["SearchPostAll"] = errFake
	assertStatus(t, s.do(http.MethodGet, "/posts", "", withCookie(token)), http.StatusInternalServerError)
}

func TestShowPost(t *testing.T) {
	s := newTestServer(t)
	me, token := s.login("sub-1", "a@example.com", "A")
	p := s.store.addPost(me.ID, "本文")

	t.Run("ある", func(t *testing.T) {
		rec := s.do(http.MethodGet, "/posts/1", "", withCookie(token))
		assertStatus(t, rec, http.StatusOK)
		var got model.Post
		decodeJSON(t, rec, &got)
		if got.ID != p.ID || got.Content != "本文" || !got.IsMine {
			t.Errorf("投稿 = %+v", got)
		}
	})
	t.Run("ない", func(t *testing.T) {
		rec := s.do(http.MethodGet, "/posts/999", "", withCookie(token))
		assertStatus(t, rec, http.StatusNotFound)
		assertBody(t, rec, "投稿が見つかりません")
	})
	t.Run("ログインしていない", func(t *testing.T) {
		assertStatus(t, s.do(http.MethodGet, "/posts/1", ""), http.StatusUnauthorized)
	})
	t.Run("検索に失敗", func(t *testing.T) {
		s.store.fail["SearchPost"] = errFake
		defer delete(s.store.fail, "SearchPost")
		assertStatus(t, s.do(http.MethodGet, "/posts/1", "", withCookie(token)), http.StatusInternalServerError)
	})
}

func TestCreatePost(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		want        int
		wantContent string // 保存された本文（保存されないなら空）
	}{
		{"作成する（前後の空白を除く）", `{"content":"  こんにちは\n"}`, http.StatusCreated, "こんにちは"},
		{"本文で投稿者を指定しても無視する", `{"content":"x","user_id":999}`, http.StatusCreated, "x"},
		{"空白だけ", `{"content":"  \n "}`, http.StatusBadRequest, ""},
		{"本文がない", `{}`, http.StatusBadRequest, ""},
		{"JSON でない", `content=x`, http.StatusBadRequest, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			me, token := s.login("sub-1", "a@example.com", "A")

			rec := s.do(http.MethodPost, "/posts", tt.body, withCookie(token))

			assertStatus(t, rec, tt.want)
			if tt.wantContent == "" {
				if len(s.store.posts) != 0 {
					t.Error("投稿が作られた")
				}
				return
			}
			var got struct {
				ID      int    `json:"id"`
				Message string `json:"message"`
			}
			decodeJSON(t, rec, &got)
			p, ok := s.store.posts[got.ID]
			if !ok {
				t.Fatalf("レスポンスの id = %d の投稿がない", got.ID)
			}
			// 投稿者はリクエストの本文ではなく、トークンのユーザー
			if p.UserID != me.ID || p.Content != tt.wantContent {
				t.Errorf("保存した投稿 = %+v, want user_id=%d content=%q", p, me.ID, tt.wantContent)
			}
		})
	}
}

func TestCreatePost_Errors(t *testing.T) {
	s := newTestServer(t)
	assertStatus(t, s.do(http.MethodPost, "/posts", `{"content":"x"}`), http.StatusUnauthorized)
	if len(s.store.posts) != 0 {
		t.Error("ログインしていないのに投稿が作られた")
	}

	_, token := s.login("sub-1", "a@example.com", "A")
	s.store.fail["CreatePost"] = errFake
	assertStatus(t, s.do(http.MethodPost, "/posts", `{"content":"x"}`, withCookie(token)), http.StatusInternalServerError)
}

func TestUpdateAndDeletePost(t *testing.T) {
	tests := []struct {
		name    string
		postOf  string // 対象の投稿の投稿者（"me"・"other"・"none" は投稿なし）
		body    string
		fail    string // エラーにする store のメソッド
		want    int
		changed bool // 投稿が変わる（更新・削除される）か
	}{
		{"自分の投稿", "me", `{"content":" 新しい本文 "}`, "", http.StatusOK, true},
		{"ほかの人の投稿", "other", `{"content":"x"}`, "", http.StatusForbidden, false},
		{"投稿がない", "none", `{"content":"x"}`, "", http.StatusNotFound, false},
		{"投稿者の取得に失敗", "me", `{"content":"x"}`, "FindPostOwner", http.StatusInternalServerError, false},
	}
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		for _, tt := range tests {
			t.Run(method+" "+tt.name, func(t *testing.T) {
				s := newTestServer(t)
				me, token := s.login("sub-1", "a@example.com", "A")
				other := s.store.addUser("sub-2", "b@example.com", "B")
				id := 999
				switch tt.postOf {
				case "me":
					id = s.store.addPost(me.ID, "元の本文").ID
				case "other":
					id = s.store.addPost(other.ID, "元の本文").ID
				}
				if tt.fail != "" {
					s.store.fail[tt.fail] = errFake
				}

				rec := s.do(method, "/posts/"+strconv.Itoa(id), tt.body, withCookie(token))

				assertStatus(t, rec, tt.want)
				p, exists := s.store.posts[id]
				switch {
				case tt.postOf == "none":
				case method == http.MethodPut && tt.changed:
					if p.Content != "新しい本文" {
						t.Errorf("本文 = %q, want 新しい本文", p.Content)
					}
				case method == http.MethodDelete && tt.changed:
					if exists {
						t.Error("削除されていない")
					}
				default:
					if !exists || p.Content != "元の本文" {
						t.Errorf("変わってはいけない投稿が変わった: %+v (exists=%v)", p, exists)
					}
				}
			})
		}
	}
}

func TestUpdatePost_InvalidBody(t *testing.T) {
	for _, body := range []string{`{"content":"   "}`, `{}`, `x`} {
		t.Run(body, func(t *testing.T) {
			s := newTestServer(t)
			me, token := s.login("sub-1", "a@example.com", "A")
			p := s.store.addPost(me.ID, "元の本文")

			rec := s.do(http.MethodPut, "/posts/"+strconv.Itoa(p.ID), body, withCookie(token))

			assertStatus(t, rec, http.StatusBadRequest)
			if s.store.posts[p.ID].Content != "元の本文" {
				t.Error("本文が変わった")
			}
		})
	}
}

func TestUpdateAndDeletePost_StoreError(t *testing.T) {
	for method, fail := range map[string]string{http.MethodPut: "UpdatePost", http.MethodDelete: "DeletePost"} {
		t.Run(method, func(t *testing.T) {
			s := newTestServer(t)
			me, token := s.login("sub-1", "a@example.com", "A")
			p := s.store.addPost(me.ID, "元の本文")
			s.store.fail[fail] = errFake

			rec := s.do(method, "/posts/"+strconv.Itoa(p.ID), `{"content":"x"}`, withCookie(token))
			assertStatus(t, rec, http.StatusInternalServerError)
		})
	}
}

func TestUpdateAndDeletePost_Unauthenticated(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			s := newTestServer(t)
			p := s.store.addPost(1, "元の本文")

			rec := s.do(method, "/posts/"+strconv.Itoa(p.ID), `{"content":"x"}`)

			assertStatus(t, rec, http.StatusUnauthorized)
			if got, ok := s.store.posts[p.ID]; !ok || got.Content != "元の本文" {
				t.Error("ログインしていないのに投稿が変わった")
			}
		})
	}
}
