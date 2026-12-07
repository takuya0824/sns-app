package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

// MySQL に接続する（Ping まで行うので、MySQL が起動していなければエラーになる）
func Open(user, password, host, port, dbname string) (*sql.DB, error) {
	// MySQL（compose.yaml の TZ=Asia/Tokyo）は日時を日本時間で保存するので、
	// loc で読み込むときのタイムゾーンを合わせる（指定しないと UTC とみなされ 9 時間ずれる）
	dataSourceName := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Asia%%2FTokyo", user, password, host, port, dbname)

	db, err := sql.Open("mysql", dataSourceName)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// users・posts テーブルへの SQL
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}
