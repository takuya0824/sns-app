// Go の model.Post に対応する
export type Post = {
  id: number;
  content: string;
  user_id: number;
  // 投稿者の表示名（未設定なら空文字）
  author_name: string;
  // 投稿者のプロフィール画像の URL（CloudFront。未設定なら空文字）
  author_avatar_url: string;
  // 投稿の画像の URL（CloudFront。画像がなければ空文字）
  image_url: string;
  // ログインしているユーザー自身の投稿か
  is_mine: boolean;
  created_at: string;
  updated_at: string;
};

// 投稿の一覧の範囲（すべて / フォロー中の人だけ）
export type Scope = 'all' | 'following';

// Go の model.User に対応する（GET /me・PUT /me）
export type Me = {
  id: number;
  // 未設定なら空文字
  display_name: string;
  // 自己紹介。未設定なら空文字
  bio: string;
  // S3 のキー。PUT /me で今の画像を送り返すために使う（未設定なら空文字）
  avatar_key: string;
  cover_key: string;
  // 表示用の URL（CloudFront。未設定なら空文字）
  avatar_url: string;
  cover_url: string;
};

// Go の model.Profile に対応する（GET /users/{id}）。メールアドレスは含まない
export type Profile = {
  id: number;
  display_name: string;
  bio: string;
  avatar_url: string;
  cover_url: string;
  // ログインしているユーザーがフォローしているか
  is_following: boolean;
};

// PUT /me の本文。すべてを置き換えるので、変えない項目も今の値を送る（画像を外すなら空文字）
export type ProfileFields = {
  display_name: string;
  bio: string;
  avatar_key: string;
  cover_key: string;
};

// 画像の種類（POST /uploads の kind）
export type ImageKind = 'avatar' | 'cover' | 'post';

// POST /uploads のレスポンス。url に fields と画像を multipart/form-data で POST する
export type Upload = {
  url: string;
  fields: Record<string, string>;
  key: string;
};

export type LoginResponse = {
  // アクセストークンの有効期限（RFC 3339 の UTC）
  expires_at: string;
};
