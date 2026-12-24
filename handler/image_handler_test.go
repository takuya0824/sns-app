package handler

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"sns-app/model"
)

func TestCreateUpload(t *testing.T) {
	tests := []struct {
		kind, contentType, ext string
	}{
		{"avatar", "image/png", "png"},
		{"cover", "image/jpeg", "jpg"},
		{"post", "image/png", "png"},
	}
	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			s := newTestServer(t)
			u, token := s.login("sub-1", "a@example.com", "A")

			rec := s.do(http.MethodPost, "/uploads", `{"kind":"`+tt.kind+`","content_type":"`+tt.contentType+`"}`, withCookie(token))

			assertStatus(t, rec, http.StatusOK)
			var got struct {
				URL    string            `json:"url"`
				Fields map[string]string `json:"fields"`
				Key    string            `json:"key"`
			}
			decodeJSON(t, rec, &got)
			// キーは自分のフォルダの下で、名前はサーバーが決める
			pattern := `^users/` + strconv.Itoa(u.ID) + `/` + tt.kind + `/[a-z2-7]{26}\.` + tt.ext + `$`
			if !regexp.MustCompile(pattern).MatchString(got.Key) {
				t.Errorf("key = %q, want %s", got.Key, pattern)
			}
			if got.URL == "" || got.Fields["key"] != got.Key {
				t.Errorf("レスポンス = %+v", got)
			}
			if len(s.storage.uploads) != 1 || s.storage.uploads[0] != [2]string{got.Key, tt.contentType} {
				t.Errorf("PresignUpload に渡した値 = %v", s.storage.uploads)
			}
		})
	}

	t.Run("キーは毎回ちがう", func(t *testing.T) {
		s := newTestServer(t)
		_, token := s.login("sub-1", "a@example.com", "A")
		body := `{"kind":"avatar","content_type":"image/png"}`
		s.do(http.MethodPost, "/uploads", body, withCookie(token))
		s.do(http.MethodPost, "/uploads", body, withCookie(token))
		if s.storage.uploads[0][0] == s.storage.uploads[1][0] {
			t.Error("同じキーが 2 回発行された")
		}
	})
}

func TestCreateUpload_Errors(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		login bool
		opts  []reqOption
		fail  string
		want  int
	}{
		{"kind が不正", `{"kind":"banner","content_type":"image/png"}`, true, nil, "", http.StatusBadRequest},
		{"画像の種類が不正", `{"kind":"avatar","content_type":"image/gif"}`, true, nil, "", http.StatusBadRequest},
		{"JSON でない", `kind=avatar`, true, nil, "", http.StatusBadRequest},
		{"ログインしていない", `{"kind":"avatar","content_type":"image/png"}`, false, nil, "", http.StatusUnauthorized},
		{"ほかのオリジン", `{"kind":"avatar","content_type":"image/png"}`, true, []reqOption{withOrigin("http://evil.example")}, "", http.StatusForbidden},
		{"署名に失敗", `{"kind":"avatar","content_type":"image/png"}`, true, nil, "PresignUpload", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			_, token := s.login("sub-1", "a@example.com", "A")
			if tt.fail != "" {
				s.storage.fail[tt.fail] = errFake
			}
			opts := tt.opts
			if tt.login {
				opts = append(opts, withCookie(token))
			}
			assertStatus(t, s.do(http.MethodPost, "/uploads", tt.body, opts...), tt.want)
		})
	}
}

// PUT /me の本文（表示名は A のまま、画像のキーだけを変える）
func imageBody(avatarKey, coverKey string) string {
	return `{"display_name":"A","avatar_key":"` + avatarKey + `","cover_key":"` + coverKey + `"}`
}

func TestUpdateMe_Images(t *testing.T) {
	s := newTestServer(t)
	u, token := s.login("sub-1", "a@example.com", "A")
	avatar1 := imagePrefix(u.ID, "avatar") + "one.png"
	avatar2 := imagePrefix(u.ID, "avatar") + "two.png"
	cover := imagePrefix(u.ID, "cover") + "c.jpg"
	s.storage.objects[avatar1] = true
	s.storage.objects[avatar2] = true
	s.storage.objects[cover] = true

	// 画像を付ける
	rec := s.do(http.MethodPut, "/me", imageBody(avatar1, cover), withCookie(token))
	assertStatus(t, rec, http.StatusOK)
	var got model.User
	decodeJSON(t, rec, &got)
	if got.AvatarKey != avatar1 || got.AvatarURL != "https://img.test/"+avatar1 || got.CoverURL != "https://img.test/"+cover {
		t.Errorf("レスポンス = %+v", got)
	}
	if stored := s.store.users["sub-1"]; stored.AvatarKey != avatar1 || stored.CoverKey != cover {
		t.Errorf("保存した値 = %+v", stored)
	}
	if len(s.storage.deleted) != 0 {
		t.Errorf("消した画像 = %v, want なし", s.storage.deleted)
	}

	// 同じキーのままなら、S3 に問い合わせず、何も消さない
	s.storage.fail["Exists"] = errFake
	assertStatus(t, s.do(http.MethodPut, "/me", imageBody(avatar1, cover), withCookie(token)), http.StatusOK)
	delete(s.storage.fail, "Exists")
	if len(s.storage.deleted) != 0 {
		t.Errorf("消した画像 = %v, want なし", s.storage.deleted)
	}

	// 替えると、前の画像を消す
	assertStatus(t, s.do(http.MethodPut, "/me", imageBody(avatar2, cover), withCookie(token)), http.StatusOK)
	if len(s.storage.deleted) != 1 || s.storage.deleted[0] != avatar1 {
		t.Errorf("消した画像 = %v, want [%s]", s.storage.deleted, avatar1)
	}

	// 外すと（空のキー）、その画像を消す
	assertStatus(t, s.do(http.MethodPut, "/me", imageBody(avatar2, ""), withCookie(token)), http.StatusOK)
	if s.store.users["sub-1"].CoverKey != "" || s.storage.deleted[len(s.storage.deleted)-1] != cover {
		t.Errorf("カバー画像が外れていない: key = %q, 消した画像 = %v", s.store.users["sub-1"].CoverKey, s.storage.deleted)
	}

	// 画像の削除に失敗しても、プロフィールの変更は成功する（ログに残すだけ）
	s.storage.fail["Delete"] = errFake
	assertStatus(t, s.do(http.MethodPut, "/me", imageBody("", ""), withCookie(token)), http.StatusOK)
	if s.store.users["sub-1"].AvatarKey != "" {
		t.Error("プロフィール画像が外れていない")
	}
}

func TestUpdateMe_ImageErrors(t *testing.T) {
	tests := []struct {
		name   string
		avatar string // {me}・{other} はユーザー ID
		cover  string
		fail   string
		want   int
	}{
		{"他人のフォルダの画像", "users/{other}/avatar/x.png", "", "", http.StatusBadRequest},
		{"用途のちがうフォルダの画像", "users/{me}/cover/x.png", "", "", http.StatusBadRequest},
		{"フォルダの外のキー", "x.png", "", "", http.StatusBadRequest},
		{"アップロードされていない", "users/{me}/avatar/missing.png", "", "", http.StatusBadRequest},
		{"カバー画像がアップロードされていない", "", "users/{me}/cover/missing.png", "", http.StatusBadRequest},
		{"S3 の確認に失敗", "users/{me}/avatar/x.png", "", "Exists", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			u, token := s.login("sub-1", "a@example.com", "A")
			other := s.store.addUser("sub-2", "b@example.com", "B")
			// どのキーも S3 にはある（フォルダの確認で止まること）。missing だけはない
			ids := strings.NewReplacer("{me}", strconv.Itoa(u.ID), "{other}", strconv.Itoa(other.ID))
			avatar, cover := ids.Replace(tt.avatar), ids.Replace(tt.cover)
			for _, k := range []string{avatar, cover} {
				if k != "" && !strings.Contains(k, "missing") {
					s.storage.objects[k] = true
				}
			}
			if tt.fail != "" {
				s.storage.fail[tt.fail] = errFake
			}

			assertStatus(t, s.do(http.MethodPut, "/me", imageBody(avatar, cover), withCookie(token)), tt.want)
			if stored := s.store.users["sub-1"]; stored.AvatarKey != "" || stored.CoverKey != "" {
				t.Errorf("保存された: %+v", stored)
			}
		})
	}
}

func TestImageURLs(t *testing.T) {
	s := newTestServer(t)
	me, token := s.login("sub-1", "a@example.com", "A")
	other := s.store.addUser("sub-2", "b@example.com", "B")
	other.AvatarKey = "users/2/avatar/a.png"
	other.CoverKey = "users/2/cover/c.jpg"
	me.AvatarKey = "users/1/avatar/me.png"
	s.store.users["sub-1"].AvatarKey = me.AvatarKey
	post := s.store.addPost(other.ID, "こんにちは")

	var gotMe model.User
	decodeJSON(t, s.do(http.MethodGet, "/me", "", withCookie(token)), &gotMe)
	if gotMe.AvatarURL != "https://img.test/users/1/avatar/me.png" || gotMe.CoverURL != "" {
		t.Errorf("GET /me = %+v", gotMe)
	}

	var profile map[string]any
	decodeJSON(t, s.do(http.MethodGet, "/users/"+strconv.Itoa(other.ID), "", withCookie(token)), &profile)
	if profile["avatar_url"] != "https://img.test/users/2/avatar/a.png" || profile["cover_url"] != "https://img.test/users/2/cover/c.jpg" {
		t.Errorf("GET /users/{id} = %v", profile)
	}
	if _, ok := profile["avatar_key"]; ok {
		t.Error("他人にキーを出している")
	}

	wantURL := "https://img.test/users/2/avatar/a.png"
	for _, path := range []string{"/posts", "/users/" + strconv.Itoa(other.ID) + "/posts"} {
		var posts []map[string]any
		decodeJSON(t, s.do(http.MethodGet, path, "", withCookie(token)), &posts)
		if len(posts) != 1 || posts[0]["author_avatar_url"] != wantURL {
			t.Errorf("GET %s = %v", path, posts)
		}
		if _, ok := posts[0]["author_avatar_key"]; ok {
			t.Errorf("GET %s: キーを出している", path)
		}
	}
	var detail model.Post
	decodeJSON(t, s.do(http.MethodGet, "/posts/"+strconv.Itoa(post.ID), "", withCookie(token)), &detail)
	if detail.AuthorAvatarURL != wantURL {
		t.Errorf("GET /posts/{id} = %+v", detail)
	}
}

func TestPostImage(t *testing.T) {
	s := newTestServer(t)
	me, token := s.login("sub-1", "a@example.com", "A")
	key := imagePrefix(me.ID, "post") + "p.png"
	s.storage.objects[key] = true

	// 画像だけの投稿（本文は空）
	rec := s.do(http.MethodPost, "/posts", `{"content":" ","image_key":"`+key+`"}`, withCookie(token))
	assertStatus(t, rec, http.StatusCreated)
	var created struct {
		ID int `json:"id"`
	}
	decodeJSON(t, rec, &created)
	if p := s.store.posts[created.ID]; p.ImageKey != key || p.Content != "" {
		t.Errorf("保存した投稿 = %+v", p)
	}

	// 一覧・詳細に画像の URL が付く（キーは出さない）
	wantURL := "https://img.test/" + key
	var posts []map[string]any
	decodeJSON(t, s.do(http.MethodGet, "/posts", "", withCookie(token)), &posts)
	if len(posts) != 1 || posts[0]["image_url"] != wantURL {
		t.Errorf("GET /posts = %v", posts)
	}
	if _, ok := posts[0]["image_key"]; ok {
		t.Error("キーを出している")
	}
	var detail model.Post
	decodeJSON(t, s.do(http.MethodGet, "/posts/"+strconv.Itoa(created.ID), "", withCookie(token)), &detail)
	if detail.ImageURL != wantURL {
		t.Errorf("GET /posts/{id} の image_url = %q, want %q", detail.ImageURL, wantURL)
	}

	// 画像のある投稿は、本文を空にして更新できる（画像はそのまま）
	assertStatus(t, s.do(http.MethodPut, "/posts/"+strconv.Itoa(created.ID), `{"content":""}`, withCookie(token)), http.StatusOK)
	if p := s.store.posts[created.ID]; p.ImageKey != key {
		t.Errorf("更新で画像が変わった: %+v", p)
	}

	// 削除すると、画像も S3 から消す
	assertStatus(t, s.do(http.MethodDelete, "/posts/"+strconv.Itoa(created.ID), "", withCookie(token)), http.StatusOK)
	if len(s.storage.deleted) != 1 || s.storage.deleted[0] != key {
		t.Errorf("消した画像 = %v, want [%s]", s.storage.deleted, key)
	}
}

func TestPostImage_DeleteFails(t *testing.T) {
	s := newTestServer(t)
	me, token := s.login("sub-1", "a@example.com", "A")
	p := s.store.addPost(me.ID, "x")
	p.ImageKey = imagePrefix(me.ID, "post") + "p.png"
	s.store.posts[p.ID] = p
	s.storage.fail["Delete"] = errFake

	// 画像の削除に失敗しても、投稿の削除は成功する（ログに残すだけ）
	assertStatus(t, s.do(http.MethodDelete, "/posts/"+strconv.Itoa(p.ID), "", withCookie(token)), http.StatusOK)
	if _, ok := s.store.posts[p.ID]; ok {
		t.Error("投稿が消えていない")
	}
}

func TestCreatePost_ImageErrors(t *testing.T) {
	tests := []struct {
		name string
		key  string // {me}・{other} はユーザー ID
		want int
	}{
		{"本文も画像もない", "", http.StatusBadRequest},
		{"他人のフォルダの画像", "users/{other}/post/x.png", http.StatusBadRequest},
		{"用途のちがうフォルダの画像", "users/{me}/avatar/x.png", http.StatusBadRequest},
		{"アップロードされていない", "users/{me}/post/missing.png", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			me, token := s.login("sub-1", "a@example.com", "A")
			other := s.store.addUser("sub-2", "b@example.com", "B")
			key := strings.NewReplacer("{me}", strconv.Itoa(me.ID), "{other}", strconv.Itoa(other.ID)).Replace(tt.key)
			if key != "" && !strings.Contains(key, "missing") {
				s.storage.objects[key] = true
			}

			assertStatus(t, s.do(http.MethodPost, "/posts", `{"content":"","image_key":"`+key+`"}`, withCookie(token)), tt.want)
			if len(s.store.posts) != 0 {
				t.Error("投稿が作られた")
			}
		})
	}
}
