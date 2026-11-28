-- すでに動いている DB（db/init の旧スキーマで作ったもの）を、users テーブルのある形に変える
-- 実行方法は README の「DB の変更を反映する」を参照
--
-- 注意: posts の既存のデータはすべて削除する
-- （旧スキーマの posts.user_id は実在するユーザーと結びついていないため）

CREATE TABLE IF NOT EXISTS users (
  id           INT          NOT NULL AUTO_INCREMENT,
  cognito_sub  VARCHAR(64)  NOT NULL,
  email        VARCHAR(255) NOT NULL,
  display_name VARCHAR(30)  NOT NULL DEFAULT '',
  created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_users_cognito_sub (cognito_sub)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

DELETE FROM posts;

ALTER TABLE posts
  ADD CONSTRAINT fk_posts_user FOREIGN KEY (user_id) REFERENCES users (id);
