package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	auth "sns-app/util"
)

// レスポンスの Set-Cookie からアクセストークンの Cookie を取り出す
func tokenCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.AccessTokenCookie {
			return c
		}
	}
	t.Fatalf("Cookie %s が返されていない（Set-Cookie: %v）", auth.AccessTokenCookie, rec.Header().Values("Set-Cookie"))
	return nil
}

// トークンの Cookie は、JavaScript から読めず、HTTPS（と localhost）だけで、同じサイトからだけ送られること
func assertSecureCookie(t *testing.T, c *http.Cookie) {
	t.Helper()
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Domain != "" {
		t.Errorf("Cookie の属性 = HttpOnly:%v Secure:%v SameSite:%v Path:%q Domain:%q, want HttpOnly Secure SameSite=Strict Path=/ Domain なし",
			c.HttpOnly, c.Secure, c.SameSite, c.Path, c.Domain)
	}
}

func TestSignup(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		want       int
		wantSignup [3]string // Cognito に渡す email・password・表示名（呼ばないなら空）
	}{
		{"登録する（表示名の前後の空白を除く）", `{"email":"a@example.com","password":"Passw0rd","name":" たろう "}`, http.StatusCreated, [3]string{"a@example.com", "Passw0rd", "たろう"}},
		{"表示名が空", `{"email":"a@example.com","password":"Passw0rd","name":"  "}`, http.StatusBadRequest, [3]string{}},
		{"表示名が31文字", `{"email":"a@example.com","password":"Passw0rd","name":"` + strings.Repeat("あ", 31) + `"}`, http.StatusBadRequest, [3]string{}},
		{"JSON でない", `email=a`, http.StatusBadRequest, [3]string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)

			rec := s.do(http.MethodPost, "/signup", tt.body)

			assertStatus(t, rec, tt.want)
			if tt.wantSignup == ([3]string{}) {
				if len(s.auth.signups) != 0 {
					t.Error("400 なのに Cognito に登録した")
				}
				return
			}
			if len(s.auth.signups) != 1 || s.auth.signups[0] != tt.wantSignup {
				t.Errorf("Cognito に渡した値 = %v, want %v", s.auth.signups, tt.wantSignup)
			}
			var got map[string]string
			decodeJSON(t, rec, &got)
			if len(got) != 1 || got["message"] == "" {
				t.Errorf("レスポンス = %v, want message だけ", got)
			}
		})
	}
}

func TestSignup_CognitoError(t *testing.T) {
	s := newTestServer(t)
	s.auth.signupErr = errFake

	rec := s.do(http.MethodPost, "/signup", `{"email":"a@example.com","password":"x","name":"A"}`)
	assertStatus(t, rec, http.StatusInternalServerError)
	assertBody(t, rec, "サインアップに失敗しました")
}

func TestConfirmSignup(t *testing.T) {
	s := newTestServer(t)

	rec := s.do(http.MethodPost, "/confirmcode", `{"email":"a@example.com","confirmation_code":"123456"}`)

	assertStatus(t, rec, http.StatusOK)
	if len(s.auth.confirms) != 1 || s.auth.confirms[0] != [2]string{"a@example.com", "123456"} {
		t.Errorf("Cognito に渡した値 = %v", s.auth.confirms)
	}
	var got map[string]string
	decodeJSON(t, rec, &got)
	if got["message"] == "" {
		t.Errorf("レスポンス = %v", got)
	}
}

func TestConfirmSignup_Errors(t *testing.T) {
	s := newTestServer(t)
	assertStatus(t, s.do(http.MethodPost, "/confirmcode", `x`), http.StatusBadRequest)

	s.auth.confirmErr = errFake // コードが違う・期限切れなど
	rec := s.do(http.MethodPost, "/confirmcode", `{"email":"a@example.com","confirmation_code":"000000"}`)
	assertStatus(t, rec, http.StatusBadRequest)
	assertBody(t, rec, "確認コードの検証に失敗しました")
}

func TestLogin(t *testing.T) {
	s := newTestServer(t)
	s.auth.loginToken, s.auth.loginExpiresIn = "access-token", 3600

	before := time.Now()
	rec := s.do(http.MethodPost, "/login", `{"email":"a@example.com","password":"Passw0rd"}`)

	assertStatus(t, rec, http.StatusOK)
	if len(s.auth.logins) != 1 || s.auth.logins[0] != [2]string{"a@example.com", "Passw0rd"} {
		t.Errorf("Cognito に渡した値 = %v", s.auth.logins)
	}

	c := tokenCookie(t, rec)
	if c.Value != "access-token" || c.MaxAge != 3600 {
		t.Errorf("Cookie = %q (Max-Age %d), want access-token (Max-Age 3600)", c.Value, c.MaxAge)
	}
	assertSecureCookie(t, c)
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	// 本文はトークンを含まず、有効期限（RFC 3339 の UTC）だけ
	var got map[string]string
	decodeJSON(t, rec, &got)
	if len(got) != 1 {
		t.Fatalf("レスポンス = %v, want expires_at だけ", got)
	}
	expiresAt, err := time.Parse(time.RFC3339, got["expires_at"])
	if err != nil || !strings.HasSuffix(got["expires_at"], "Z") {
		t.Fatalf("expires_at = %q, want RFC 3339 の UTC", got["expires_at"])
	}
	want := before.Add(3600 * time.Second)
	if d := expiresAt.Sub(want); d < -time.Second || d > 5*time.Second {
		t.Errorf("expires_at = %v, want 約 %v", expiresAt, want)
	}
}

func TestLogin_Errors(t *testing.T) {
	t.Run("JSON でない", func(t *testing.T) {
		s := newTestServer(t)
		assertStatus(t, s.do(http.MethodPost, "/login", `x`), http.StatusBadRequest)
	})
	t.Run("パスワードが違うなど", func(t *testing.T) {
		s := newTestServer(t)
		s.auth.loginErr = errFake

		rec := s.do(http.MethodPost, "/login", `{"email":"a@example.com","password":"wrong"}`)

		assertStatus(t, rec, http.StatusUnauthorized)
		assertBody(t, rec, "ログインに失敗しました")
		if len(rec.Result().Cookies()) != 0 {
			t.Error("失敗したのに Cookie を書いた")
		}
	})
}

func TestLogout(t *testing.T) {
	tests := []struct {
		name          string
		loggedIn      bool
		signOutErr    error
		recordErr     error
		want          int
		wantSignedOut bool // ログアウトの日時を記録したか
	}{
		{"ログイン中", true, nil, nil, http.StatusNoContent, true},
		{"Cognito のログアウトに失敗しても成功にする", true, errFake, nil, http.StatusNoContent, true},
		{"ログアウトの記録に失敗", true, nil, errFake, http.StatusInternalServerError, true},
		{"ログインしていない", false, nil, nil, http.StatusNoContent, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer(t)
			s.auth.signOutErr = tt.signOutErr
			if tt.recordErr != nil {
				s.store.fail["RecordSignOut"] = tt.recordErr
			}
			opts := []reqOption{}
			if tt.loggedIn {
				_, token := s.login("sub-1", "a@example.com", "A")
				opts = append(opts, withCookie(token))
			}

			rec := s.do(http.MethodPost, "/logout", "", opts...)

			assertStatus(t, rec, tt.want)
			// どの場合も Cookie を消す（Max-Age=0。Go では MaxAge が負になる）
			c := tokenCookie(t, rec)
			if c.Value != "" || c.MaxAge >= 0 {
				t.Errorf("Cookie = %q (MaxAge %d), want 空で Max-Age=0", c.Value, c.MaxAge)
			}
			assertSecureCookie(t, c)

			if tt.wantSignedOut {
				if len(s.auth.signOuts) != 1 || s.auth.signOuts[0] != "token-sub-1" {
					t.Errorf("GlobalSignOut に渡したトークン = %v", s.auth.signOuts)
				}
				if len(s.store.signedOut) != 1 || s.store.signedOut[0] != "sub-1" {
					t.Errorf("RecordSignOut に渡した sub = %v", s.store.signedOut)
				}
			} else if len(s.auth.signOuts) != 0 || len(s.store.signedOut) != 0 {
				t.Error("ログインしていないのにログアウトの処理をした")
			}
		})
	}
}

// ログアウトした後は、同じトークンで API を呼べない
func TestLogout_RevokesToken(t *testing.T) {
	s := newTestServer(t)
	_, token := s.login("sub-1", "a@example.com", "A")
	assertStatus(t, s.do(http.MethodGet, "/me", "", withCookie(token)), http.StatusOK)

	assertStatus(t, s.do(http.MethodPost, "/logout", "", withCookie(token)), http.StatusNoContent)

	assertStatus(t, s.do(http.MethodGet, "/me", "", withCookie(token)), http.StatusUnauthorized)
}
