package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"sns-app/model"
	"sns-app/repository"
	auth "sns-app/util"

	"github.com/gin-gonic/gin"
)

const testOrigin = "http://localhost:5174"

var errFake = errors.New("fake error")

// UserStore と PostStore のメモリ上の偽物。fail にメソッド名を入れると、そのメソッドがエラーを返す
type fakeStore struct {
	users      map[string]*model.User // cognito_sub → ユーザー
	nextUserID int
	posts      map[int]model.Post
	nextPostID int
	follows    map[[2]int]bool // {follower_id, followee_id}
	fail       map[string]error

	signedOut  []string // RecordSignOut に渡された sub
	lastViewer int      // SearchPostAll・SearchPost に渡された viewerID
}

func newFakeStore() *fakeStore {
	return &fakeStore{users: map[string]*model.User{}, posts: map[int]model.Post{}, follows: map[[2]int]bool{}, fail: map[string]error{}}
}

func (f *fakeStore) addUser(sub, email, displayName string) *model.User {
	f.nextUserID++
	u := &model.User{ID: f.nextUserID, CognitoSub: sub, Email: email, DisplayName: displayName}
	f.users[sub] = u
	return u
}

func (f *fakeStore) addPost(userID int, content string) model.Post {
	f.nextPostID++
	p := model.Post{ID: f.nextPostID, UserID: userID, Content: content}
	f.posts[p.ID] = p
	return p
}

func (f *fakeStore) userByID(id int) *model.User {
	for _, u := range f.users {
		if u.ID == id {
			return u
		}
	}
	return nil
}

func (f *fakeStore) avatarKey(userID int) string {
	if u := f.userByID(userID); u != nil {
		return u.AvatarKey
	}
	return ""
}

func (f *fakeStore) FindUserBySub(sub string) (*model.User, error) {
	if err := f.fail["FindUserBySub"]; err != nil {
		return nil, err
	}
	u, ok := f.users[sub]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (f *fakeStore) CreateUser(sub, email, displayName string) (*model.User, error) {
	if err := f.fail["CreateUser"]; err != nil {
		return nil, err
	}
	if _, ok := f.users[sub]; !ok {
		f.addUser(sub, email, displayName)
	}
	return f.FindUserBySub(sub)
}

func (f *fakeStore) UpdateProfile(userID int, p model.ProfileFields) error {
	if err := f.fail["UpdateProfile"]; err != nil {
		return err
	}
	if u := f.userByID(userID); u != nil {
		u.DisplayName, u.Bio, u.AvatarKey, u.CoverKey = p.DisplayName, p.Bio, p.AvatarKey, p.CoverKey
	}
	return nil
}

func (f *fakeStore) FindProfile(id, viewerID int) (*model.Profile, error) {
	if err := f.fail["FindProfile"]; err != nil {
		return nil, err
	}
	u := f.userByID(id)
	if u == nil {
		return nil, repository.ErrNotFound
	}
	return &model.Profile{ID: u.ID, DisplayName: u.DisplayName, Bio: u.Bio, AvatarKey: u.AvatarKey, CoverKey: u.CoverKey, IsFollowing: f.follows[[2]int{viewerID, id}]}, nil
}

func (f *fakeStore) RecordSignOut(sub string) error {
	f.signedOut = append(f.signedOut, sub)
	if err := f.fail["RecordSignOut"]; err != nil {
		return err
	}
	if u, ok := f.users[sub]; ok {
		now := time.Now().Truncate(time.Second)
		u.SignedOutAt = &now
	}
	return nil
}

func (f *fakeStore) UserExists(id int) (bool, error) {
	if err := f.fail["UserExists"]; err != nil {
		return false, err
	}
	return f.userByID(id) != nil, nil
}

func (f *fakeStore) Follow(followerID, followeeID int) error {
	if err := f.fail["Follow"]; err != nil {
		return err
	}
	f.follows[[2]int{followerID, followeeID}] = true
	return nil
}

func (f *fakeStore) Unfollow(followerID, followeeID int) error {
	if err := f.fail["Unfollow"]; err != nil {
		return err
	}
	delete(f.follows, [2]int{followerID, followeeID})
	return nil
}

func (f *fakeStore) CreatePost(content, imageKey string, userID int) (int, error) {
	if err := f.fail["CreatePost"]; err != nil {
		return 0, err
	}
	p := f.addPost(userID, content)
	p.ImageKey = imageKey
	f.posts[p.ID] = p
	return p.ID, nil
}

func (f *fakeStore) SearchPostAll(viewerID int, followingOnly bool) ([]model.Post, error) {
	f.lastViewer = viewerID
	if err := f.fail["SearchPostAll"]; err != nil {
		return nil, err
	}
	posts := make([]model.Post, 0, len(f.posts))
	for _, p := range f.posts {
		p.IsMine = p.UserID == viewerID
		p.AuthorAvatarKey = f.avatarKey(p.UserID)
		if followingOnly && !f.follows[[2]int{viewerID, p.UserID}] {
			continue
		}
		posts = append(posts, p)
	}
	sort.Slice(posts, func(i, j int) bool { return posts[i].ID > posts[j].ID })
	return posts, nil
}

func (f *fakeStore) SearchUserPosts(userID, viewerID int) ([]model.Post, error) {
	if err := f.fail["SearchUserPosts"]; err != nil {
		return nil, err
	}
	all, err := f.SearchPostAll(viewerID, false)
	if err != nil {
		return nil, err
	}
	posts := make([]model.Post, 0, len(all))
	for _, p := range all {
		if p.UserID == userID {
			posts = append(posts, p)
		}
	}
	return posts, nil
}

func (f *fakeStore) SearchPost(id int, viewerID int) (model.Post, error) {
	f.lastViewer = viewerID
	if err := f.fail["SearchPost"]; err != nil {
		return model.Post{}, err
	}
	p, ok := f.posts[id]
	if !ok {
		return model.Post{}, repository.ErrNotFound
	}
	p.IsMine = p.UserID == viewerID
	p.AuthorAvatarKey = f.avatarKey(p.UserID)
	return p, nil
}

func (f *fakeStore) FindPostOwner(id int) (int, string, error) {
	if err := f.fail["FindPostOwner"]; err != nil {
		return 0, "", err
	}
	p, ok := f.posts[id]
	if !ok {
		return 0, "", repository.ErrNotFound
	}
	return p.UserID, p.ImageKey, nil
}

func (f *fakeStore) UpdatePost(id int, content string) error {
	if err := f.fail["UpdatePost"]; err != nil {
		return err
	}
	p := f.posts[id]
	p.Content = content
	f.posts[id] = p
	return nil
}

func (f *fakeStore) DeletePost(id int) error {
	if err := f.fail["DeletePost"]; err != nil {
		return err
	}
	delete(f.posts, id)
	return nil
}

// Storage の偽物。objects にあるキーをアップロード済みとみなす。fail にメソッド名を入れると、そのメソッドがエラーを返す
type fakeStorage struct {
	objects map[string]bool
	uploads [][2]string // PresignUpload に渡された key・Content-Type
	deleted []string
	fail    map[string]error
}

func (f *fakeStorage) PresignUpload(_ context.Context, key, contentType string) (string, map[string]string, error) {
	f.uploads = append(f.uploads, [2]string{key, contentType})
	if err := f.fail["PresignUpload"]; err != nil {
		return "", nil, err
	}
	return "https://s3.test/bucket", map[string]string{"key": key, "Content-Type": contentType}, nil
}

func (f *fakeStorage) ImageURL(key string) string {
	return "https://img.test/" + key
}

func (f *fakeStorage) Exists(_ context.Context, key string) (bool, error) {
	if err := f.fail["Exists"]; err != nil {
		return false, err
	}
	return f.objects[key], nil
}

func (f *fakeStorage) Delete(_ context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	delete(f.objects, key)
	return f.fail["Delete"]
}

// Auth の偽物。Cookie の値が tokens にあれば、そのユーザーとして認証する
type fakeAuth struct {
	tokens  map[string]*auth.TokenUser
	authErr error // Authenticate が ErrUnauthorized 以外の失敗をするとき

	profileEmail, profileName string
	profileErr                error
	profileCalls              int

	signupErr  error
	signups    [][3]string // email・password・表示名
	confirmErr error
	confirms   [][2]string // email・確認コード

	loginToken     string
	loginExpiresIn int64
	loginErr       error
	logins         [][2]string // email・password

	signOutErr error
	signOuts   []string // GlobalSignOut に渡されたアクセストークン
}

func (f *fakeAuth) Authenticate(r *http.Request) (*auth.TokenUser, error) {
	if f.authErr != nil {
		return nil, f.authErr
	}
	c, err := r.Cookie(auth.AccessTokenCookie)
	if err != nil {
		return nil, auth.ErrUnauthorized
	}
	u, ok := f.tokens[c.Value]
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	return u, nil
}

func (f *fakeAuth) GetUserProfile(accessToken string) (string, string, error) {
	f.profileCalls++
	return f.profileEmail, f.profileName, f.profileErr
}

func (f *fakeAuth) Signup(email, password, displayName string) error {
	f.signups = append(f.signups, [3]string{email, password, displayName})
	return f.signupErr
}

func (f *fakeAuth) ConfirmCode(email, confirmationCode string) error {
	f.confirms = append(f.confirms, [2]string{email, confirmationCode})
	return f.confirmErr
}

func (f *fakeAuth) Login(email, password string) (string, int64, error) {
	f.logins = append(f.logins, [2]string{email, password})
	return f.loginToken, f.loginExpiresIn, f.loginErr
}

func (f *fakeAuth) GlobalSignOut(accessToken string) error {
	f.signOuts = append(f.signOuts, accessToken)
	return f.signOutErr
}

// テスト用のサーバー。偽物の DB と Cognito でルーター全体を動かす
type testServer struct {
	t       *testing.T
	router  *gin.Engine
	store   *fakeStore
	auth    *fakeAuth
	storage *fakeStorage
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	store := newFakeStore()
	fa := &fakeAuth{tokens: map[string]*auth.TokenUser{}}
	fs := &fakeStorage{objects: map[string]bool{}, fail: map[string]error{}}
	return &testServer{t: t, router: New(store, store, fa, fs).Router(testOrigin), store: store, auth: fa, storage: fs}
}

// ログインしているユーザーを作り、その Cookie の値（トークン）を返す
func (s *testServer) login(sub, email, displayName string) (*model.User, string) {
	u := s.store.addUser(sub, email, displayName)
	token := "token-" + sub
	s.auth.tokens[token] = &auth.TokenUser{Sub: sub, AccessToken: token, IssuedAt: time.Now().Add(-time.Minute)}
	return u, token
}

type reqOption func(*http.Request)

func withCookie(token string) reqOption {
	return func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: auth.AccessTokenCookie, Value: token})
	}
}

func withOrigin(origin string) reqOption {
	return func(r *http.Request) {
		if origin == "" {
			r.Header.Del("Origin")
		} else {
			r.Header.Set("Origin", origin)
		}
	}
}

// リクエストを送る。Origin は、指定しなければ許可したオリジンになる
func (s *testServer) do(method, path, body string, opts ...reqOption) *httptest.ResponseRecorder {
	s.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", testOrigin)
	for _, opt := range opts {
		opt(req)
	}
	rec := httptest.NewRecorder()
	s.router.ServeHTTP(rec, req)
	return rec
}
