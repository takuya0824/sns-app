package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func assertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d (body: %q)", rec.Code, want, rec.Body.String())
	}
}

func assertBody(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	if got := rec.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatalf("JSON を読めません: %v (body: %q)", err, rec.Body.String())
	}
}

func TestSecure_OriginCheck(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		origin string
		want   int
	}{
		// GET・HEAD 以外は、許可したオリジンでなければ（ログインしていても）認証より先に 403
		{"POST・Origin なし", http.MethodPost, "/posts", "", http.StatusForbidden},
		{"POST・ほかのオリジン", http.MethodPost, "/posts", "http://evil.example", http.StatusForbidden},
		{"POST・ポートだけ違う", http.MethodPost, "/posts", "http://localhost:8080", http.StatusForbidden},
		{"PUT・ほかのオリジン", http.MethodPut, "/posts/1", "http://evil.example", http.StatusForbidden},
		{"DELETE・ほかのオリジン", http.MethodDelete, "/posts/1", "http://evil.example", http.StatusForbidden},
		{"PUT /me・ほかのオリジン", http.MethodPut, "/me", "http://evil.example", http.StatusForbidden},
		{"login・ほかのオリジン", http.MethodPost, "/login", "http://evil.example", http.StatusForbidden},
		{"logout・ほかのオリジン", http.MethodPost, "/logout", "http://evil.example", http.StatusForbidden},
		{"signup・Origin なし", http.MethodPost, "/signup", "", http.StatusForbidden},
		{"存在しないパスでも POST は確かめる", http.MethodPost, "/nope", "http://evil.example", http.StatusForbidden},
		// 許可したオリジンなら通る
		{"POST・許可したオリジン", http.MethodPost, "/posts", testOrigin, http.StatusCreated},
		// GET は Origin を確かめない
		{"GET・Origin なし", http.MethodGet, "/posts", "", http.StatusOK},
		{"GET・ほかのオリジン", http.MethodGet, "/me", "http://evil.example", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			_, token := s.login("sub-1", "a@example.com", "A")

			rec := s.do(tt.method, tt.path, `{"content":"x"}`, withOrigin(tt.origin), withCookie(token))

			assertStatus(t, rec, tt.want)
			if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
			}
			if tt.want == http.StatusForbidden {
				assertBody(t, rec, "許可されていないオリジンです")
				if len(s.store.posts) != 0 || len(s.store.signedOut) != 0 {
					t.Error("403 なのにハンドラーが動いた")
				}
			}
		})
	}
}

func TestHealth(t *testing.T) {
	s := newTestServer(t)
	// ロードバランサーは Cookie も Origin も付けない
	rec := s.do(http.MethodGet, "/health", "", withOrigin(""))
	assertStatus(t, rec, http.StatusOK)
	if rec.Body.String() != "ok" {
		t.Errorf("body = %q, want ok", rec.Body.String())
	}
}

func TestRouter_NotFoundAndMethodNotAllowed(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{"存在しないパス", http.MethodGet, "/nope", http.StatusNotFound},
		{"末尾の / はリダイレクトしない", http.MethodGet, "/posts/", http.StatusNotFound},
		{"違うメソッド", http.MethodPatch, "/posts", http.StatusMethodNotAllowed},
		{"logout は POST だけ", http.MethodGet, "/logout", http.StatusMethodNotAllowed},
		{"OPTIONS（CORS のプリフライト）は受け付けない", http.MethodOptions, "/posts", http.StatusMethodNotAllowed},
		{"数字でない投稿 ID は認証より先に 404", http.MethodGet, "/posts/abc", http.StatusNotFound},
		{"数字でない投稿 ID（PUT）", http.MethodPut, "/posts/abc", http.StatusNotFound},
		{"数字でない投稿 ID（DELETE）", http.MethodDelete, "/posts/abc", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			rec := s.do(tt.method, tt.path, "")
			assertStatus(t, rec, tt.want)
			if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
			}
		})
	}
}
