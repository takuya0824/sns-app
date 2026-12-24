-- users に自己紹介の列を足す
-- 実行方法は README の「DB の変更を反映する」を参照

ALTER TABLE users
  ADD COLUMN bio VARCHAR(160) NOT NULL DEFAULT '' AFTER display_name;
