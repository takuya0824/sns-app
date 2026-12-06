-- users にログアウトした日時の列を足す（これ以前に発行されたトークンは API が拒否する）
-- 実行方法は README の「DB の変更を反映する」を参照

ALTER TABLE users
  ADD COLUMN signed_out_at DATETIME NULL DEFAULT NULL AFTER display_name;
