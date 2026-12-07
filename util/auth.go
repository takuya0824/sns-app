package util

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v2"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go/service/cognitoidentityprovider/cognitoidentityprovideriface"
	"github.com/golang-jwt/jwt/v5"
)

const region = "ap-northeast-1"

// アクセストークンを入れる Cookie の名前
// localhost の Cookie はポートで分かれないので、ほかのプロジェクトとぶつからない名前にする
const AccessTokenCookie = "sns_app_access_token"

// トークンがない・不正・期限切れのときに返すエラー
var ErrUnauthorized = errors.New("unauthorized")

// Cognito の呼び出しと、アクセストークンの検証
type Client struct {
	cognito      cognitoidentityprovideriface.CognitoIdentityProviderAPI
	clientID     string
	clientSecret string
	jwks         *keyfunc.JWKS // トークンの検証に使う公開鍵。keyfunc が裏で更新する
	issuer       string        // JWKS の URL から /.well-known/jwks.json を除いたもの
}

// Cognito のアプリクライアントと JWKS の URL から Client を作る。JWKS はここで取得する
func New(clientID, clientSecret, jwksURL string) (*Client, error) {
	if clientID == "" || jwksURL == "" {
		return nil, errors.New("COGNITO_CLIENT_ID または JWKS_URL が設定されていません")
	}
	jwks, err := keyfunc.Get(jwksURL, keyfunc.Options{
		RefreshInterval:   time.Hour,
		RefreshUnknownKID: true,
		RefreshErrorHandler: func(err error) {
			log.Printf("JWKS の更新に失敗しました: %v", err)
		},
	})
	if err != nil {
		return nil, err
	}
	sess := session.Must(session.NewSession(&aws.Config{Region: aws.String(region)}))
	return &Client{
		cognito:      cognitoidentityprovider.New(sess),
		clientID:     clientID,
		clientSecret: clientSecret,
		jwks:         jwks,
		issuer:       strings.TrimSuffix(jwksURL, "/.well-known/jwks.json"),
	}, nil
}

// SECRET_HASH（クライアントシークレットありのアプリクライアントで必要）
func (c *Client) secretHash(username string) string {
	mac := hmac.New(sha256.New, []byte(c.clientSecret))
	mac.Write([]byte(username + c.clientID))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// Cognitoに新規ユーザーを登録する
// 表示名は Cognito の標準属性 name に入れておき、初めて API を使うときに users テーブルへ写す
func (c *Client) Signup(email, password, displayName string) error {
	_, err := c.cognito.SignUp(&cognitoidentityprovider.SignUpInput{
		ClientId:   aws.String(c.clientID),
		Username:   aws.String(email),
		Password:   aws.String(password),
		SecretHash: aws.String(c.secretHash(email)),
		UserAttributes: []*cognitoidentityprovider.AttributeType{
			{Name: aws.String("email"), Value: aws.String(email)},
			{Name: aws.String("name"), Value: aws.String(displayName)},
		},
	})
	return err
}

// メールに送信された確認コードを使って、Cognitoでユーザーを有効化する
func (c *Client) ConfirmCode(email, confirmationCode string) error {
	_, err := c.cognito.ConfirmSignUp(&cognitoidentityprovider.ConfirmSignUpInput{
		ClientId:         aws.String(c.clientID),
		Username:         aws.String(email),
		ConfirmationCode: aws.String(confirmationCode),
		SecretHash:       aws.String(c.secretHash(email)),
	})
	return err
}

// メールアドレスとパスワードでログインし、アクセストークンとその有効期間（秒）を返す
func (c *Client) Login(email, password string) (accessToken string, expiresIn int64, err error) {
	resp, err := c.cognito.InitiateAuth(&cognitoidentityprovider.InitiateAuthInput{
		AuthFlow: aws.String("USER_PASSWORD_AUTH"),
		ClientId: aws.String(c.clientID),
		AuthParameters: map[string]*string{
			"USERNAME":    aws.String(email),
			"PASSWORD":    aws.String(password),
			"SECRET_HASH": aws.String(c.secretHash(email)),
		},
	})
	if err != nil {
		return "", 0, err
	}
	// MFA などの追加の確認（チャレンジ）を求められた場合はトークンが返らない
	if resp.AuthenticationResult == nil || aws.StringValue(resp.AuthenticationResult.AccessToken) == "" {
		return "", 0, errors.New("アクセストークンが返されませんでした")
	}
	return aws.StringValue(resp.AuthenticationResult.AccessToken), aws.Int64Value(resp.AuthenticationResult.ExpiresIn), nil
}

// アクセストークンを使って、Cognito からそのユーザーのメールアドレスと表示名（name 属性）を取得する
// アクセストークンに aws.cognito.signin.user.admin のスコープがあるので呼べる
func (c *Client) GetUserProfile(accessToken string) (email string, name string, err error) {
	out, err := c.cognito.GetUser(&cognitoidentityprovider.GetUserInput{
		AccessToken: aws.String(accessToken),
	})
	if err != nil {
		return "", "", err
	}

	for _, attr := range out.UserAttributes {
		switch aws.StringValue(attr.Name) {
		case "email":
			email = aws.StringValue(attr.Value)
		case "name":
			name = aws.StringValue(attr.Value)
		}
	}
	return email, name, nil
}

// アクセストークンで、そのユーザーのすべてのセッション（トークン）を Cognito 側で取り消す
func (c *Client) GlobalSignOut(accessToken string) error {
	_, err := c.cognito.GlobalSignOut(&cognitoidentityprovider.GlobalSignOutInput{
		AccessToken: aws.String(accessToken),
	})
	return err
}

// 認証したユーザー
type TokenUser struct {
	Sub         string // Cognito のユーザー ID
	AccessToken string
	IssuedAt    time.Time // トークンの発行日時（iat）。ログアウトより前のトークンを拒否するのに使う
}

// Cookie のアクセストークンを検証する。不正なトークンは ErrUnauthorized
// 署名・有効期限に加えて、発行元（ユーザープール）・クライアント ID・トークンの種類（アクセストークン）を確かめる
func (c *Client) Authenticate(r *http.Request) (*TokenUser, error) {
	cookie, err := r.Cookie(AccessTokenCookie)
	if err != nil || cookie.Value == "" {
		return nil, ErrUnauthorized
	}
	accessToken := cookie.Value

	token, err := jwt.Parse(accessToken, c.jwks.Keyfunc,
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(c.issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		log.Printf("JWT検証エラー: %v", err)
		return nil, ErrUnauthorized
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrUnauthorized
	}
	if claims["token_use"] != "access" || claims["client_id"] != c.clientID {
		log.Printf("JWT検証エラー: token_use=%v client_id が一致しない", claims["token_use"])
		return nil, ErrUnauthorized
	}

	sub, _ := claims["sub"].(string)
	iat, err := claims.GetIssuedAt()
	if sub == "" || err != nil || iat == nil {
		return nil, ErrUnauthorized
	}
	return &TokenUser{Sub: sub, AccessToken: accessToken, IssuedAt: iat.Time}, nil
}
