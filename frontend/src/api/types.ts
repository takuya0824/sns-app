// Go の model.Post に対応する
export type Post = {
  id: number;
  content: string;
  user_id: number;
  // 投稿者の表示名（未設定なら空文字）
  author_name: string;
  // ログインしているユーザー自身の投稿か
  is_mine: boolean;
  // ログインしているユーザーが投稿者をフォローしているか
  is_following: boolean;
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
};

// Go の model.Profile に対応する（GET /users/{id}）。メールアドレスは含まない
export type Profile = {
  id: number;
  display_name: string;
  bio: string;
  // ログインしているユーザーがフォローしているか
  is_following: boolean;
};

export type LoginResponse = {
  // アクセストークンの有効期限（RFC 3339 の UTC）
  expires_at: string;
};
