-- 初期データ（Homebrew MySQL にあった既存の投稿）
SET NAMES utf8mb4;
INSERT INTO posts (id, content, user_id, created_at, updated_at) VALUES
  (1, 'AWSはじめました',       1, '2026-02-22 14:07:15', '2026-02-22 14:07:15'),
  (4, 'ネットワーク始めました', 0, '2026-02-22 21:50:10', '2026-02-22 21:50:10');
