package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"sns-app/model"
)

// テスト専用のデータベース。開発用の DB_NAME とは別にし、テストのたびに作り直す
const testDBName = "sns_app_test"

var testRepo *Repository

// DB_HOST などの接続情報があるときだけ、本物の MySQL でテストする（CI では必ず設定する）
func TestMain(m *testing.M) {
	if os.Getenv("DB_HOST") == "" {
		if os.Getenv("CI") != "" {
			log.Fatal("CI では DB_HOST を設定して repository のテストを実行する")
		}
		log.Println("DB_HOST が設定されていないので、repository のテストをスキップします")
		os.Exit(m.Run())
	}
	db, err := setupTestDB()
	if err != nil {
		log.Fatalf("テスト用の DB を準備できません: %v", err)
	}
	testRepo = New(db)
	code := m.Run()
	db.Close()
	os.Exit(code)
}

// テスト用のデータベースを作り、db/init のスキーマでテーブルを作り直す
func setupTestDB() (*sql.DB, error) {
	user, password, host, port := os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_HOST"), os.Getenv("DB_PORT")
	schema, err := os.ReadFile("../db/init/01_schema.sql")
	if err != nil {
		return nil, err
	}
	// スキーマのファイルは複数の文なので、multiStatements を付けた接続で流す
	admin, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/?multiStatements=true", user, password, host, port))
	if err != nil {
		return nil, err
	}
	defer admin.Close()
	if _, err := admin.Exec(fmt.Sprintf(
		"DROP DATABASE IF EXISTS %[1]s; CREATE DATABASE %[1]s CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci; USE %[1]s; %s",
		testDBName, schema)); err != nil {
		return nil, err
	}
	// アプリと同じ接続の設定（loc=Asia/Tokyo など）で開く
	return Open(user, password, host, port, testDBName)
}

// テストごとに空のテーブルから始める
func setup(t *testing.T) *Repository {
	t.Helper()
	if testRepo == nil {
		t.Skip("DB_HOST が設定されていない")
	}
	for _, table := range []string{"posts", "users"} {
		if _, err := testRepo.db.Exec("DELETE FROM " + table); err != nil {
			t.Fatal(err)
		}
	}
	return testRepo
}

func mustCreateUser(t *testing.T, r *Repository, sub, displayName string) *model.User {
	t.Helper()
	u, err := r.CreateUser(sub, sub+"@example.com", displayName)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func mustCreatePost(t *testing.T, r *Repository, userID int, content string) int {
	t.Helper()
	id, err := r.CreatePost(content, userID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// DB の日時が、日本時間で保存・読み込みされて今の時刻と合うこと（loc がずれると 9 時間ずれる）
func assertNow(t *testing.T, name string, got time.Time) {
	t.Helper()
	if d := time.Since(got); d < -2*time.Second || d > 10*time.Second {
		t.Errorf("%s = %v, want 今の時刻（差 %v）", name, got, d)
	}
}

func TestCreateUserAndFind(t *testing.T) {
	r := setup(t)

	u, err := r.CreateUser("sub-1", "a@example.com", "たろう")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID == 0 || u.CognitoSub != "sub-1" || u.Email != "a@example.com" || u.DisplayName != "たろう" || u.SignedOutAt != nil {
		t.Errorf("CreateUser = %+v", u)
	}

	got, err := r.FindUserBySub("sub-1")
	if err != nil || *got != *u {
		t.Errorf("FindUserBySub = %+v, %v, want %+v", got, err, u)
	}
}

func TestCreateUser_Duplicate(t *testing.T) {
	r := setup(t)
	first := mustCreateUser(t, r, "sub-1", "最初の名前")

	// 同じユーザーの初回アクセスが同時に来ても、エラーにせず最初のユーザーを返す
	second, err := r.CreateUser("sub-1", "other@example.com", "あとの名前")

	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || second.DisplayName != "最初の名前" || second.Email != first.Email {
		t.Errorf("CreateUser（2 回目） = %+v, want %+v", second, first)
	}
}

func TestFindUserBySub_NotFound(t *testing.T) {
	r := setup(t)
	if _, err := r.FindUserBySub("unknown"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdateDisplayName(t *testing.T) {
	r := setup(t)
	u := mustCreateUser(t, r, "sub-1", "")
	other := mustCreateUser(t, r, "sub-2", "B")

	if err := r.UpdateDisplayName(u.ID, "じろう"); err != nil {
		t.Fatal(err)
	}

	if got, _ := r.FindUserBySub("sub-1"); got.DisplayName != "じろう" {
		t.Errorf("display_name = %q, want じろう", got.DisplayName)
	}
	if got, _ := r.FindUserBySub("sub-2"); got.DisplayName != other.DisplayName {
		t.Error("ほかのユーザーの表示名が変わった")
	}
}

func TestRecordSignOut(t *testing.T) {
	r := setup(t)
	mustCreateUser(t, r, "sub-1", "A")
	mustCreateUser(t, r, "sub-2", "B")

	if err := r.RecordSignOut("sub-1"); err != nil {
		t.Fatal(err)
	}

	got, _ := r.FindUserBySub("sub-1")
	if got.SignedOutAt == nil {
		t.Fatal("signed_out_at が記録されていない")
	}
	// トークンの iat（UTC の Unix 時刻）と比べるので、タイムゾーンがずれていないこと
	assertNow(t, "signed_out_at", *got.SignedOutAt)
	if other, _ := r.FindUserBySub("sub-2"); other.SignedOutAt != nil {
		t.Error("ほかのユーザーの signed_out_at が変わった")
	}
	if err := r.RecordSignOut("unknown"); err != nil {
		t.Errorf("いないユーザー: err = %v, want nil", err)
	}
}

func TestCreatePostAndSearch(t *testing.T) {
	r := setup(t)
	me := mustCreateUser(t, r, "sub-1", "たろう")
	other := mustCreateUser(t, r, "sub-2", "はなこ")
	first := mustCreatePost(t, r, me.ID, "最初の投稿")
	second := mustCreatePost(t, r, other.ID, "次の投稿")

	posts, err := r.SearchPostAll(me.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Fatalf("件数 = %d, want 2", len(posts))
	}
	// 新しい順で、投稿者の表示名と、リクエストしたユーザーの投稿かどうかが付く
	want := []struct {
		id         int
		content    string
		userID     int
		authorName string
		isMine     bool
	}{
		{second, "次の投稿", other.ID, "はなこ", false},
		{first, "最初の投稿", me.ID, "たろう", true},
	}
	for i, w := range want {
		p := posts[i]
		if p.ID != w.id || p.Content != w.content || p.UserID != w.userID || p.AuthorName != w.authorName || p.IsMine != w.isMine {
			t.Errorf("posts[%d] = %+v, want %+v", i, p, w)
		}
		assertNow(t, "created_at", p.CreatedAt)
		assertNow(t, "updated_at", p.UpdatedAt)
	}

	got, err := r.SearchPost(second, other.ID)
	if err != nil || got.Content != "次の投稿" || got.AuthorName != "はなこ" || !got.IsMine {
		t.Errorf("SearchPost = %+v, %v", got, err)
	}
}

func TestSearchPostAll_Empty(t *testing.T) {
	r := setup(t)
	posts, err := r.SearchPostAll(1)
	// JSON で null ではなく [] になるよう、nil ではない空のスライス
	if err != nil || posts == nil || len(posts) != 0 {
		t.Errorf("SearchPostAll = %#v, %v, want 空のスライス", posts, err)
	}
}

func TestSearchPost_NotFound(t *testing.T) {
	r := setup(t)
	if _, err := r.SearchPost(999, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestCreatePost_UnknownUser(t *testing.T) {
	r := setup(t)
	// posts.user_id には users への外部キーがある
	if _, err := r.CreatePost("x", 999); err == nil {
		t.Error("いないユーザーの投稿を作れた")
	}
}

func TestFindPostOwner(t *testing.T) {
	r := setup(t)
	u := mustCreateUser(t, r, "sub-1", "A")
	id := mustCreatePost(t, r, u.ID, "x")

	if owner, err := r.FindPostOwner(id); err != nil || owner != u.ID {
		t.Errorf("FindPostOwner = %d, %v, want %d", owner, err, u.ID)
	}
	if _, err := r.FindPostOwner(id + 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("ない投稿: err = %v, want ErrNotFound", err)
	}
}

func TestUpdatePost(t *testing.T) {
	r := setup(t)
	u := mustCreateUser(t, r, "sub-1", "A")
	id := mustCreatePost(t, r, u.ID, "元の本文")
	otherID := mustCreatePost(t, r, u.ID, "ほかの投稿")

	if err := r.UpdatePost(id, "新しい本文"); err != nil {
		t.Fatal(err)
	}

	if got, _ := r.SearchPost(id, u.ID); got.Content != "新しい本文" {
		t.Errorf("本文 = %q, want 新しい本文", got.Content)
	}
	if got, _ := r.SearchPost(otherID, u.ID); got.Content != "ほかの投稿" {
		t.Error("ほかの投稿が変わった")
	}
}

func TestDeletePost(t *testing.T) {
	r := setup(t)
	u := mustCreateUser(t, r, "sub-1", "A")
	id := mustCreatePost(t, r, u.ID, "消す投稿")
	otherID := mustCreatePost(t, r, u.ID, "残す投稿")

	if err := r.DeletePost(id); err != nil {
		t.Fatal(err)
	}

	if _, err := r.SearchPost(id, u.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("削除した投稿: err = %v, want ErrNotFound", err)
	}
	if _, err := r.SearchPost(otherID, u.ID); err != nil {
		t.Errorf("ほかの投稿まで消えた: %v", err)
	}
}

func TestUnicodeRoundTrip(t *testing.T) {
	r := setup(t)
	// 絵文字（4 バイトの UTF-8）も utf8mb4 でそのまま保存できること
	u := mustCreateUser(t, r, "sub-1", "😀たろう")
	id := mustCreatePost(t, r, u.ID, "こんにちは🍣\n2行目")

	got, err := r.SearchPost(id, u.ID)
	if err != nil || got.Content != "こんにちは🍣\n2行目" || got.AuthorName != "😀たろう" {
		t.Errorf("SearchPost = %+v, %v", got, err)
	}
}
