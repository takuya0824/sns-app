-- users にプロフィール画像とカバー画像の S3 のキーを足す（空なら画像なし）
-- 実行方法は README の「DB の変更を反映する」を参照

ALTER TABLE users
  ADD COLUMN avatar_key VARCHAR(255) NOT NULL DEFAULT '' AFTER bio,
  ADD COLUMN cover_key  VARCHAR(255) NOT NULL DEFAULT '' AFTER avatar_key;
