package util

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/golang-jwt/jwt/v5"
)

const (
	testClientID     = "test-client-id"
	testClientSecret = "dummy-client-secret"
	testKID          = "test-kid"
)

// テスト用の JWKS サーバーと、その鍵で署名したトークンを作る道具
type tokenFixture struct {
	key    *rsa.PrivateKey
	issuer string
	client *Client
}

func newTokenFixture(t *testing.T) *tokenFixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks, _ := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "kid": testKID, "alg": "RS256", "use": "sig",
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}}})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pool/.well-known/jwks.json" {
			http.NotFound(w, r)
			return
		}
		w.Write(jwks)
	}))
	t.Cleanup(srv.Close)

	client, err := New(testClientID, testClientSecret, srv.URL+"/pool/.well-known/jwks.json")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(client.jwks.EndBackground)
	return &tokenFixture{key: key, issuer: srv.URL + "/pool", client: client}
}

// Cognito のアクセストークンと同じ形のクレーム
func (f *tokenFixture) validClaims() jwt.MapClaims {
	now := time.Now()
	return jwt.MapClaims{
		"sub":       "user-sub",
		"iss":       f.issuer,
		"client_id": testClientID,
		"token_use": "access",
		"iat":       now.Add(-time.Minute).Unix(),
		"exp":       now.Add(time.Hour).Unix(),
	}
}

func (f *tokenFixture) sign(t *testing.T, claims jwt.MapClaims, key *rsa.PrivateKey) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = testKID
	s, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func requestWithToken(token string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/me", nil)
	if token != "" {
		r.AddCookie(&http.Cookie{Name: AccessTokenCookie, Value: token})
	}
	return r
}

func TestAuthenticate_Valid(t *testing.T) {
	f := newTokenFixture(t)
	claims := f.validClaims()
	token := f.sign(t, claims, f.key)

	got, err := f.client.Authenticate(requestWithToken(token))

	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	wantIat := time.Unix(claims["iat"].(int64), 0)
	if got.Sub != "user-sub" || got.AccessToken != token || !got.IssuedAt.Equal(wantIat) {
		t.Errorf("TokenUser = %+v, want sub=user-sub iat=%v", got, wantIat)
	}
}

func TestAuthenticate_Rejects(t *testing.T) {
	f := newTokenFixture(t)
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signWith := func(change func(jwt.MapClaims)) string {
		c := f.validClaims()
		change(c)
		return f.sign(t, c, f.key)
	}

	tests := []struct {
		name  string
		token string
	}{
		{"Cookie なし", ""},
		{"JWT でない", "not-a-jwt"},
		{"ほかの鍵で署名", f.sign(t, f.validClaims(), otherKey)},
		{"期限切れ", signWith(func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Minute).Unix() })},
		{"有効期限がない", signWith(func(c jwt.MapClaims) { delete(c, "exp") })},
		{"ほかのユーザープールが発行", signWith(func(c jwt.MapClaims) { c["iss"] = "https://cognito-idp.example.com/other-pool" })},
		{"ID トークン", signWith(func(c jwt.MapClaims) { c["token_use"] = "id" })},
		{"ほかのアプリクライアント", signWith(func(c jwt.MapClaims) { c["client_id"] = "other-client" })},
		{"sub がない", signWith(func(c jwt.MapClaims) { delete(c, "sub") })},
		{"iat がない", signWith(func(c jwt.MapClaims) { delete(c, "iat") })},
		{"HS256（公開鍵を共通鍵として使わせる攻撃）", func() string {
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, f.validClaims())
			token.Header["kid"] = testKID
			s, _ := token.SignedString(f.key.N.Bytes())
			return s
		}()},
		{"alg=none", func() string {
			s, _ := jwt.NewWithClaims(jwt.SigningMethodNone, f.validClaims()).SignedString(jwt.UnsafeAllowNoneSignatureType)
			return s
		}()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := f.client.Authenticate(requestWithToken(tt.token))
			if !errors.Is(err, ErrUnauthorized) {
				t.Errorf("Authenticate = %+v, %v, want ErrUnauthorized", got, err)
			}
		})
	}
}

func TestAuthenticate_IgnoresAuthorizationHeader(t *testing.T) {
	f := newTokenFixture(t)
	r := httptest.NewRequest(http.MethodGet, "/me", nil)
	r.Header.Set("Authorization", "Bearer "+f.sign(t, f.validClaims(), f.key))

	if _, err := f.client.Authenticate(r); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("err = %v, want ErrUnauthorized（Authorization ヘッダーは読まない）", err)
	}
}

func TestNew_Errors(t *testing.T) {
	tests := []struct {
		name              string
		clientID, jwksURL string
	}{
		{"クライアント ID がない", "", "http://127.0.0.1:1/.well-known/jwks.json"},
		{"JWKS の URL がない", testClientID, ""},
		{"JWKS を取得できない", testClientID, "http://127.0.0.1:1/.well-known/jwks.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(tt.clientID, testClientSecret, tt.jwksURL); err == nil {
				t.Error("エラーにならない")
			}
		})
	}
}

// Cognito の API の偽物。呼ばれたときの入力を記録する
type fakeCognito struct {
	err error

	signUp        *cognitoidentityprovider.SignUpInput
	confirm       *cognitoidentityprovider.ConfirmSignUpInput
	initiateAuth  *cognitoidentityprovider.InitiateAuthInput
	authResult    *types.AuthenticationResultType
	getUser       *cognitoidentityprovider.GetUserInput
	attributes    []types.AttributeType
	globalSignOut *cognitoidentityprovider.GlobalSignOutInput
}

func (f *fakeCognito) SignUp(_ context.Context, in *cognitoidentityprovider.SignUpInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.SignUpOutput, error) {
	f.signUp = in
	return &cognitoidentityprovider.SignUpOutput{}, f.err
}

func (f *fakeCognito) ConfirmSignUp(_ context.Context, in *cognitoidentityprovider.ConfirmSignUpInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
	f.confirm = in
	return &cognitoidentityprovider.ConfirmSignUpOutput{}, f.err
}

func (f *fakeCognito) InitiateAuth(_ context.Context, in *cognitoidentityprovider.InitiateAuthInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.InitiateAuthOutput, error) {
	f.initiateAuth = in
	if f.err != nil {
		return nil, f.err
	}
	return &cognitoidentityprovider.InitiateAuthOutput{AuthenticationResult: f.authResult}, nil
}

func (f *fakeCognito) GetUser(_ context.Context, in *cognitoidentityprovider.GetUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.GetUserOutput, error) {
	f.getUser = in
	if f.err != nil {
		return nil, f.err
	}
	return &cognitoidentityprovider.GetUserOutput{UserAttributes: f.attributes}, nil
}

func (f *fakeCognito) GlobalSignOut(_ context.Context, in *cognitoidentityprovider.GlobalSignOutInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.GlobalSignOutOutput, error) {
	f.globalSignOut = in
	return &cognitoidentityprovider.GlobalSignOutOutput{}, f.err
}

func newCognitoClient(f *fakeCognito) *Client {
	return &Client{cognito: f, clientID: testClientID, clientSecret: testClientSecret}
}

// Cognito の仕様どおりの SECRET_HASH: Base64(HMAC-SHA256(クライアントシークレット, ユーザー名 + クライアント ID))
func wantSecretHash(username string) string {
	mac := hmac.New(sha256.New, []byte(testClientSecret))
	mac.Write([]byte(username + testClientID))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestSignup(t *testing.T) {
	f := &fakeCognito{}
	if err := newCognitoClient(f).Signup("a@example.com", "Passw0rd", "たろう"); err != nil {
		t.Fatal(err)
	}

	in := f.signUp
	if aws.ToString(in.ClientId) != testClientID || aws.ToString(in.Username) != "a@example.com" ||
		aws.ToString(in.Password) != "Passw0rd" || aws.ToString(in.SecretHash) != wantSecretHash("a@example.com") {
		t.Errorf("SignUpInput = %v", in)
	}
	attrs := map[string]string{}
	for _, a := range in.UserAttributes {
		attrs[aws.ToString(a.Name)] = aws.ToString(a.Value)
	}
	if len(attrs) != 2 || attrs["email"] != "a@example.com" || attrs["name"] != "たろう" {
		t.Errorf("UserAttributes = %v, want email と name", attrs)
	}
}

func TestConfirmCode(t *testing.T) {
	f := &fakeCognito{}
	if err := newCognitoClient(f).ConfirmCode("a@example.com", "123456"); err != nil {
		t.Fatal(err)
	}

	in := f.confirm
	if aws.ToString(in.ClientId) != testClientID || aws.ToString(in.Username) != "a@example.com" ||
		aws.ToString(in.ConfirmationCode) != "123456" || aws.ToString(in.SecretHash) != wantSecretHash("a@example.com") {
		t.Errorf("ConfirmSignUpInput = %v", in)
	}
}

func TestLogin(t *testing.T) {
	f := &fakeCognito{authResult: &types.AuthenticationResultType{
		AccessToken: aws.String("access"), IdToken: aws.String("id"), RefreshToken: aws.String("refresh"), ExpiresIn: 3600,
	}}

	token, expiresIn, err := newCognitoClient(f).Login("a@example.com", "Passw0rd")

	if err != nil || token != "access" || expiresIn != 3600 {
		t.Errorf("Login = %q, %d, %v, want access, 3600", token, expiresIn, err)
	}
	in := f.initiateAuth
	params := in.AuthParameters
	if in.AuthFlow != types.AuthFlowTypeUserPasswordAuth || aws.ToString(in.ClientId) != testClientID ||
		params["USERNAME"] != "a@example.com" || params["PASSWORD"] != "Passw0rd" || params["SECRET_HASH"] != wantSecretHash("a@example.com") {
		t.Errorf("InitiateAuthInput = %v", in)
	}
}

func TestLogin_NoToken(t *testing.T) {
	// MFA やパスワードの変更などの追加の確認（チャレンジ）を求められたとき
	f := &fakeCognito{authResult: nil}
	if _, _, err := newCognitoClient(f).Login("a@example.com", "Passw0rd"); err == nil {
		t.Error("トークンがないのにエラーにならない")
	}
}

func TestGetUserProfile(t *testing.T) {
	f := &fakeCognito{attributes: []types.AttributeType{
		{Name: aws.String("sub"), Value: aws.String("user-sub")},
		{Name: aws.String("email"), Value: aws.String("a@example.com")},
		{Name: aws.String("email_verified"), Value: aws.String("true")},
		{Name: aws.String("name"), Value: aws.String("たろう")},
	}}

	email, name, err := newCognitoClient(f).GetUserProfile("access")

	if err != nil || email != "a@example.com" || name != "たろう" {
		t.Errorf("GetUserProfile = %q, %q, %v", email, name, err)
	}
	if aws.ToString(f.getUser.AccessToken) != "access" {
		t.Errorf("AccessToken = %q", aws.ToString(f.getUser.AccessToken))
	}
}

func TestGlobalSignOut(t *testing.T) {
	f := &fakeCognito{}
	if err := newCognitoClient(f).GlobalSignOut("access"); err != nil {
		t.Fatal(err)
	}
	if aws.ToString(f.globalSignOut.AccessToken) != "access" {
		t.Errorf("AccessToken = %q", aws.ToString(f.globalSignOut.AccessToken))
	}
}

func TestCognitoErrors(t *testing.T) {
	errCognito := errors.New("cognito error")
	c := newCognitoClient(&fakeCognito{err: errCognito})

	calls := map[string]error{
		"Signup":        c.Signup("a@example.com", "x", "A"),
		"ConfirmCode":   c.ConfirmCode("a@example.com", "000000"),
		"GlobalSignOut": c.GlobalSignOut("access"),
	}
	_, _, calls["Login"] = c.Login("a@example.com", "x")
	_, _, calls["GetUserProfile"] = c.GetUserProfile("access")

	for name, err := range calls {
		if !errors.Is(err, errCognito) {
			t.Errorf("%s: err = %v, want Cognito のエラー", name, err)
		}
	}
}
