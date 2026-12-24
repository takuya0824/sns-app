package handler

import (
	"context"
	"net/http"

	"sns-app/model"
	auth "sns-app/util"

	"github.com/gin-gonic/gin"
)

// users テーブルへの操作（repository.Repository が満たす）
type UserStore interface {
	FindUserBySub(sub string) (*model.User, error)
	CreateUser(sub, email, displayName string) (*model.User, error)
	UpdateProfile(userID int, p model.ProfileFields) error
	FindProfile(id, viewerID int) (*model.Profile, error)
	RecordSignOut(sub string) error
	UserExists(id int) (bool, error)
	Follow(followerID, followeeID int) error
	Unfollow(followerID, followeeID int) error
}

// posts テーブルへの操作（repository.Repository が満たす）
type PostStore interface {
	CreatePost(content, imageKey string, userID int) (int, error)
	SearchPostAll(viewerID int, followingOnly bool) ([]model.Post, error)
	SearchUserPosts(userID, viewerID int) ([]model.Post, error)
	SearchPost(id int, viewerID int) (model.Post, error)
	FindPostOwner(id int) (userID int, imageKey string, err error)
	UpdatePost(id int, content string) error
	DeletePost(id int) error
}

// Cognito の呼び出しとトークンの検証（auth.Client が満たす）
type Auth interface {
	Authenticate(r *http.Request) (*auth.TokenUser, error)
	GetUserProfile(accessToken string) (email string, name string, err error)
	Signup(email, password, displayName string) error
	ConfirmCode(email, confirmationCode string) error
	Login(email, password string) (accessToken string, expiresIn int64, err error)
	GlobalSignOut(accessToken string) error
}

// 画像の保存先（auth.Storage が満たす）
type Storage interface {
	PresignUpload(ctx context.Context, key, contentType string) (url string, fields map[string]string, err error)
	ImageURL(key string) string
	Exists(ctx context.Context, key string) (bool, error)
	Delete(ctx context.Context, key string) error
}

// API のハンドラー。DB・Cognito・S3 はインターフェースで受け取るので、テストでは偽物に差し替えられる
type Handler struct {
	users   UserStore
	posts   PostStore
	auth    Auth
	storage Storage
}

func New(users UserStore, posts PostStore, auth Auth, storage Storage) *Handler {
	return &Handler{users: users, posts: posts, auth: auth, storage: storage}
}

// ルーティング。allowedOrigin は GET・HEAD 以外で受け付けるフロントのオリジン
func (h *Handler) Router(allowedOrigin string) *gin.Engine {
	r := gin.New()
	// 末尾の / をリダイレクトしない（リダイレクトはミドルウェアを通らずに返るため）。メソッドが違うときは 405 にする
	r.RedirectTrailingSlash = false
	r.HandleMethodNotAllowed = true
	r.Use(secure(allowedOrigin))
	r.GET("/health", health)
	r.POST("/posts", h.CreatePost)
	r.GET("/posts", h.IndexPosts)
	r.GET("/posts/:id", h.ShowPost)
	r.PUT("/posts/:id", h.UpdatePost)
	r.DELETE("/posts/:id", h.DeletePost)
	r.POST("/signup", h.Signup)
	r.POST("/confirmcode", h.ConfirmSignup)
	r.POST("/login", h.Login)
	r.POST("/logout", h.Logout)
	r.GET("/users/:id", h.ShowUser)
	r.GET("/users/:id/posts", h.IndexUserPosts)
	r.PUT("/users/:id/follow", h.Follow)
	r.DELETE("/users/:id/follow", h.Unfollow)
	r.GET("/me", h.GetMe)
	r.PUT("/me", h.UpdateMe)
	r.POST("/uploads", h.CreateUpload)
	return r
}

// GET /health — ロードバランサーのヘルスチェック。認証なしで 200 を返す（DB などには問い合わせない）
func health(c *gin.Context) {
	c.String(http.StatusOK, "ok")
}

// 全リクエストに共通のセキュリティの処理
// フロントは同じオリジンから（開発中は Vite のプロキシ経由で）呼ぶので、CORS は許可しない
func secure(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// ブラウザに Content-Type を推測させない（JSON やエラーの text/plain を HTML として扱わせない）
		c.Header("X-Content-Type-Options", "nosniff")

		// CSRF 対策: GET・HEAD 以外は、許可したオリジンのページからのリクエストだけを受け付ける
		method := c.Request.Method
		if method != http.MethodGet && method != http.MethodHead && c.GetHeader("Origin") != allowedOrigin {
			c.String(http.StatusForbidden, "許可されていないオリジンです")
			c.Abort()
		}
	}
}
