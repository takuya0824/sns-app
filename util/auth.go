package util

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc/v2"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/cognitoidentityprovider"
	"github.com/golang-jwt/jwt/v5"
)

const region = "ap-northeast-1"

// アクセストークンを入れる Cookie の名前
// localhost の Cookie はポートで分かれないので、ほかのプロジェクトとぶつからない名前にする
const AccessTokenCookie = "sns_app_access_token"

// トークンがない・不正・期限切れのときに返すエラー
var ErrUnauthorized = errors.New("unauthorized")

// SECRET_HASH を計算する関数
func calculateSecretHash(clientSecret, username, clientID string) string {
	mac := hmac.New(sha256.New, []byte(clientSecret))
	mac.Write([]byte(username + clientID))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func newCognitoClient() *cognitoidentityprovider.CognitoIdentityProvider {
	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String(region),
	}))
	return cognitoidentityprovider.New(sess)
}

// Cognitoに新規ユーザーを登録する関数
// 表示名は Cognito の標準属性 name に入れておき、初めて API を使うときに users テーブルへ写す
func Signup(
	clientID string,
	clientSecret string,
	email string,
	password string,
	displayName string,
) (*cognitoidentityprovider.SignUpOutput, error) {
	svc := newCognitoClient()

	// クライアントシークレットを用いてSecretHashを計算
	secretHash := calculateSecretHash(clientSecret, email, clientID)

	// サインアップ用のリクエストを作成
	input := &cognitoidentityprovider.SignUpInput{
		ClientId:   aws.String(clientID),
		Username:   aws.String(email),
		Password:   aws.String(password),
		SecretHash: aws.String(secretHash),
		UserAttributes: []*cognitoidentityprovider.AttributeType{
			{
				Name:  aws.String("email"),
				Value: aws.String(email),
			},
			{
				Name:  aws.String("name"),
				Value: aws.String(displayName),
			},
		},
	}

	// Cognitoにサインアップリクエストを送信
	return svc.SignUp(input)
}

// メールに送信された確認コードを使って、Cognitoでユーザーを有効化する関数
func ConfirmCode(
	clientID string,
	clientSecret string,
	email string,
	confirmationCode string,
) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
	svc := newCognitoClient()

	// シークレットハッシュを計算
	secretHash := calculateSecretHash(clientSecret, email, clientID)

	// 確認コードとユーザー情報を設定
	input := &cognitoidentityprovider.ConfirmSignUpInput{
		ClientId:         aws.String(clientID),
		Username:         aws.String(email),
		ConfirmationCode: aws.String(confirmationCode),
		SecretHash:       aws.String(secretHash),
	}

	// サインアップ確認を実行
	return svc.ConfirmSignUp(input)
}

func Login(clientID string, clientSecret string, email string, password string) (*cognitoidentityprovider.AuthenticationResultType, error) {
	svc := newCognitoClient()

	secretHash := calculateSecretHash(clientSecret, email, clientID)

	input := &cognitoidentityprovider.InitiateAuthInput{
		AuthFlow: aws.String("USER_PASSWORD_AUTH"),
		ClientId: aws.String(clientID),
		AuthParameters: map[string]*string{
			"USERNAME":    aws.String(email),
			"PASSWORD":    aws.String(password),
			"SECRET_HASH": aws.String(secretHash),
		},
	}

	resp, err := svc.InitiateAuth(input)
	if err != nil {
		return nil, err
	}

	return resp.AuthenticationResult, nil
}

// アクセストークンを使って、Cognito からそのユーザーのメールアドレスと表示名（name 属性）を取得する
// アクセストークンに aws.cognito.signin.user.admin のスコープがあるので呼べる
func GetUserProfile(accessToken string) (email string, name string, err error) {
	svc := newCognitoClient()

	out, err := svc.GetUser(&cognitoidentityprovider.GetUserInput{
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
func GlobalSignOut(accessToken string) error {
	_, err := newCognitoClient().GlobalSignOut(&cognitoidentityprovider.GlobalSignOutInput{
		AccessToken: aws.String(accessToken),
	})
	return err
}

// JWKS（トークンの検証に使う公開鍵）は最初の 1 回だけ取得し、あとは keyfunc が裏で更新する
var (
	jwksMu sync.Mutex
	jwks   *keyfunc.JWKS
)

func getJWKS(jwksURL string) (*keyfunc.JWKS, error) {
	jwksMu.Lock()
	defer jwksMu.Unlock()

	if jwks != nil {
		return jwks, nil
	}
	k, err := keyfunc.Get(jwksURL, keyfunc.Options{
		RefreshInterval:   time.Hour,
		RefreshUnknownKID: true,
		RefreshErrorHandler: func(err error) {
			log.Printf("JWKS の更新に失敗しました: %v", err)
		},
	})
	if err != nil {
		return nil, err
	}
	jwks = k
	return jwks, nil
}

// 認証したユーザー
type TokenUser struct {
	Sub         string // Cognito のユーザー ID
	AccessToken string
	IssuedAt    time.Time // トークンの発行日時（iat）。ログアウトより前のトークンを拒否するのに使う
}

// Cookie のアクセストークンを検証する
// 署名・有効期限に加えて、発行元（ユーザープール）・クライアント ID・トークンの種類（アクセストークン）を確かめる
func Authenticate(r *http.Request) (*TokenUser, error) {
	cookie, err := r.Cookie(AccessTokenCookie)
	if err != nil || cookie.Value == "" {
		return nil, ErrUnauthorized
	}
	accessToken := cookie.Value

	jwksURL := os.Getenv("JWKS_URL")
	clientID := os.Getenv("COGNITO_CLIENT_ID")
	if jwksURL == "" || clientID == "" {
		return nil, errors.New("JWKS_URL または COGNITO_CLIENT_ID が設定されていません")
	}

	keys, err := getJWKS(jwksURL)
	if err != nil {
		return nil, err
	}

	// JWKS の URL から /.well-known/jwks.json を除いたものが発行元（iss）
	issuer := strings.TrimSuffix(jwksURL, "/.well-known/jwks.json")

	token, err := jwt.Parse(accessToken, keys.Keyfunc,
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(issuer),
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
	if claims["token_use"] != "access" || claims["client_id"] != clientID {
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
