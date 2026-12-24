-- MySQL のコンテナの初回起動時（ボリュームが空のとき）だけ実行される

-- ユーザー（Cognito のユーザーと 1 対 1）
-- API が初めてそのユーザーのトークンを受け取ったときに作る
CREATE TABLE IF NOT EXISTS users (
  id           INT          NOT NULL AUTO_INCREMENT,
  cognito_sub  VARCHAR(64)  NOT NULL,
  email        VARCHAR(255) NOT NULL,
  display_name VARCHAR(30)  NOT NULL DEFAULT '',
  bio          VARCHAR(160) NOT NULL DEFAULT '', -- 自己紹介
  -- プロフィール画像・カバー画像の S3 のキー（空なら画像なし）
  avatar_key   VARCHAR(255) NOT NULL DEFAULT '',
  cover_key    VARCHAR(255) NOT NULL DEFAULT '',
  -- 最後にログアウトした日時。これ以前に発行されたトークンは API が拒否する
  signed_out_at DATETIME    NULL DEFAULT NULL,
  created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_users_cognito_sub (cognito_sub)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- 投稿
CREATE TABLE IF NOT EXISTS posts (
  id         INT      NOT NULL AUTO_INCREMENT,
  content    TEXT     NOT NULL,
  image_key  VARCHAR(255) NOT NULL DEFAULT '',
  user_id    INT      NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  CONSTRAINT fk_posts_user FOREIGN KEY (user_id) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- フォロー（follower_id が followee_id をフォローしている）
-- 主キーで同じフォローの重複を防ぎ、CHECK で自分自身のフォローを防ぐ
CREATE TABLE IF NOT EXISTS follows (
  follower_id INT      NOT NULL,
  followee_id INT      NOT NULL,
  created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (follower_id, followee_id),
  -- 主キーは follower_id が先頭なので、フォローされている側から引くための索引
  KEY idx_follows_followee (followee_id),
  CONSTRAINT fk_follows_follower FOREIGN KEY (follower_id) REFERENCES users (id),
  CONSTRAINT fk_follows_followee FOREIGN KEY (followee_id) REFERENCES users (id),
  CONSTRAINT chk_follows_not_self CHECK (follower_id <> followee_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
