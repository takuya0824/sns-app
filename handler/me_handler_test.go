package handler

import (
	"net/http"
	"strings"
	"testing"
	"time"

	auth "sns-app/util"
)

// currentUser の動きは、ログインが必要な API の代表として GET /me で確かめる

func TestCurrentUser_ExistingUser(t *testing.T) {
	s := newTestServer(t)
	u, token := s.login("sub-1", "a@example.com", "たろう")

	rec := s.do(http.MethodGet, "/me", "", withCookie(token))

	assertStatus(t, rec, http.StatusOK)
	var got map[string]any
	decodeJSON(t, rec, &got)
	want := map[string]any{"id": float64(u.ID), "email": "a@example.com", "display_name": "たろう", "bio": "", "avatar_key": "", "cover_key": "", "avatar_url": "", "cover_url": ""}
	if len(got) != len(want) {
		// cognito_sub や signed_out_at を外に出していないこと
		t.Errorf("JSON の項目 = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
	if s.auth.profileCalls != 0 {
		t.Error("登録済みのユーザーなのに Cognito の GetUser を呼んだ")
	}
}

func TestCurrentUser_Unauthenticated(t *testing.T) {
	tests := []struct {
		name  string
		token string
	}{
		{"Cookie なし", ""},
		{"知らないトークン", "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			opts := []reqOption{}
			if tt.token != "" {
				opts = append(opts, withCookie(tt.token))
			}
			rec := s.do(http.MethodGet, "/me", "", opts...)
			assertStatus(t, rec, http.StatusUnauthorized)
			assertBody(t, rec, "認証エラー")
		})
	}
}

func TestCurrentUser_AuthError(t *testing.T) {
	s := newTestServer(t)
	_, token := s.login("sub-1", "a@example.com", "A")
	s.auth.authErr = errFake // JWKS が取れないなど

	rec := s.do(http.MethodGet, "/me", "", withCookie(token))
	assertStatus(t, rec, http.StatusInternalServerError)
}

func TestCurrentUser_SignedOut(t *testing.T) {
	signedOutAt := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		issuedAt time.Time
		want     int
	}{
		{"ログアウトより前のトークン", signedOutAt.Add(-time.Second), http.StatusUnauthorized},
		{"ログアウトと同じ秒のトークン", signedOutAt, http.StatusUnauthorized},
		{"ログアウトより後のトークン", signedOutAt.Add(time.Second), http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			u, token := s.login("sub-1", "a@example.com", "A")
			// DB からは日本時間で読まれるので、タイムゾーンが違っても同じ時刻として比べること
			at := signedOutAt.In(time.FixedZone("Asia/Tokyo", 9*60*60))
			u.SignedOutAt = &at
			s.auth.tokens[token].IssuedAt = tt.issuedAt

			rec := s.do(http.MethodGet, "/me", "", withCookie(token))
			assertStatus(t, rec, tt.want)
		})
	}
}

func TestCurrentUser_FirstAccess(t *testing.T) {
	tests := []struct {
		name        string
		cognitoName string
		wantName    string
	}{
		{"表示名を写す（前後の空白を除く）", "  たろう ", "たろう"},
		{"表示名がない（表示名の機能より前の登録）", "", ""},
		{"表示名が長すぎる", strings.Repeat("あ", 31), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			s.auth.tokens["t"] = &auth.TokenUser{Sub: "new-sub", AccessToken: "t", IssuedAt: time.Now()}
			s.auth.profileEmail, s.auth.profileName = "new@example.com", tt.cognitoName

			rec := s.do(http.MethodGet, "/me", "", withCookie("t"))

			assertStatus(t, rec, http.StatusOK)
			u, ok := s.store.users["new-sub"]
			if !ok {
				t.Fatal("users に登録されていない")
			}
			if u.Email != "new@example.com" || u.DisplayName != tt.wantName {
				t.Errorf("登録したユーザー = %+v, want email=new@example.com display_name=%q", u, tt.wantName)
			}
		})
	}
}

func TestCurrentUser_Errors(t *testing.T) {
	tests := []struct {
		name  string
		setup func(s *testServer)
		want  int
	}{
		{"ユーザーの検索に失敗", func(s *testServer) { s.store.fail["FindUserBySub"] = errFake }, http.StatusInternalServerError},
		{"Cognito からの取得に失敗", func(s *testServer) { s.auth.profileErr = errFake }, http.StatusInternalServerError},
		{"ユーザーの登録に失敗", func(s *testServer) { s.store.fail["CreateUser"] = errFake }, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			s.auth.tokens["t"] = &auth.TokenUser{Sub: "new-sub", AccessToken: "t", IssuedAt: time.Now()}
			tt.setup(s)

			rec := s.do(http.MethodGet, "/me", "", withCookie("t"))
			assertStatus(t, rec, tt.want)
		})
	}
}

func TestUpdateMe(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		want     int
		wantName string // 変更後の表示名（変わらないなら "元の名前"）
		wantBio  string // 変更後の自己紹介（変わらないなら "元の自己紹介"）
	}{
		{"前後の空白を除いて変更する", `{"display_name":"  じろう  ","bio":"  よろしく  "}`, http.StatusOK, "じろう", "よろしく"},
		{"bio を省くと空になる", `{"display_name":"じろう"}`, http.StatusOK, "じろう", ""},
		{"30文字ちょうど", `{"display_name":"` + strings.Repeat("あ", 30) + `"}`, http.StatusOK, strings.Repeat("あ", 30), ""},
		{"31文字", `{"display_name":"` + strings.Repeat("あ", 31) + `"}`, http.StatusBadRequest, "元の名前", "元の自己紹介"},
		{"空白だけ", `{"display_name":"   "}`, http.StatusBadRequest, "元の名前", "元の自己紹介"},
		{"自己紹介が160文字ちょうど", `{"display_name":"A","bio":"` + strings.Repeat("あ", 160) + `"}`, http.StatusOK, "A", strings.Repeat("あ", 160)},
		{"自己紹介が161文字", `{"display_name":"A","bio":"` + strings.Repeat("あ", 161) + `"}`, http.StatusBadRequest, "元の名前", "元の自己紹介"},
		{"項目がない", `{}`, http.StatusBadRequest, "元の名前", "元の自己紹介"},
		{"JSON でない", `display_name=x`, http.StatusBadRequest, "元の名前", "元の自己紹介"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			u, token := s.login("sub-1", "a@example.com", "元の名前")
			u.Bio = "元の自己紹介"

			rec := s.do(http.MethodPut, "/me", tt.body, withCookie(token))

			assertStatus(t, rec, tt.want)
			if got := s.store.users["sub-1"]; got.DisplayName != tt.wantName || got.Bio != tt.wantBio {
				t.Errorf("(display_name, bio) = (%q, %q), want (%q, %q)", got.DisplayName, got.Bio, tt.wantName, tt.wantBio)
			}
			if tt.want == http.StatusOK {
				var got map[string]any
				decodeJSON(t, rec, &got)
				if got["display_name"] != tt.wantName || got["bio"] != tt.wantBio || got["id"] != float64(u.ID) {
					t.Errorf("レスポンス = %v", got)
				}
			}
		})
	}
}

func TestUpdateMe_StoreError(t *testing.T) {
	s := newTestServer(t)
	_, token := s.login("sub-1", "a@example.com", "A")
	s.store.fail["UpdateProfile"] = errFake

	rec := s.do(http.MethodPut, "/me", `{"display_name":"B"}`, withCookie(token))
	assertStatus(t, rec, http.StatusInternalServerError)
}
