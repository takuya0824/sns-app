import { request } from './client';
import type { ImageKind, LoginResponse, Me, Post, Profile, ProfileFields, Scope, Upload } from './types';

// ---- 認証（ログイン不要）----

export function signup(email: string, password: string, displayName: string) {
  return request<{ message: string }>('/signup', {
    method: 'POST',
    body: { email, password, name: displayName },
  });
}

export function confirmSignup(email: string, code: string) {
  return request<{ message: string }>('/confirmcode', {
    method: 'POST',
    body: { email, confirmation_code: code },
  });
}

// アクセストークンは API が HttpOnly の Cookie に入れる。本文で返るのは有効期限だけ
export function login(email: string, password: string) {
  return request<LoginResponse>('/login', {
    method: 'POST',
    body: { email, password },
  });
}

// API が Cognito のセッションを取り消し、Cookie を消す
export function logout() {
  return request<null>('/logout', { method: 'POST' });
}

// ---- ログインしているユーザー（ログイン必須）----

export function getMe(signal?: AbortSignal) {
  return request<Me>('/me', { signal });
}

// すべての項目を置き換える。画像のキーは、uploadImage で上げたものか今のもの
export function updateMe(fields: ProfileFields) {
  return request<Me>('/me', { method: 'PUT', body: fields });
}

// 今のプロフィールのうち、PUT /me で送る項目
export function pickProfileFields(me: Me): ProfileFields {
  return { display_name: me.display_name, bio: me.bio, avatar_key: me.avatar_key, cover_key: me.cover_key };
}

// ---- 画像（ログイン必須）----

// 画像をブラウザから S3 に直接上げて、キーを返す。
// API は S3 に上げるための署名付きのフォームを返すだけで、画像そのものは API を通らない
export async function uploadImage(kind: ImageKind, file: File) {
  const upload = await request<Upload>('/uploads', {
    method: 'POST',
    body: { kind, content_type: file.type },
  });

  const form = new FormData();
  for (const [name, value] of Object.entries(upload.fields)) form.append(name, value);
  // S3 は file より後ろのフィールドを無視するので、最後に入れる
  form.append('file', file);

  let res: Response;
  try {
    res = await fetch(upload.url, { method: 'POST', body: form });
  } catch {
    throw new Error('画像をアップロードできませんでした');
  }
  // 大きさ・種類が署名の条件に合わないと、S3 が 403 などを返す
  if (!res.ok) throw new Error('画像をアップロードできませんでした');
  return upload.key;
}

// ---- 投稿（ログイン必須）----

// following はフォローしている人の投稿だけ（自分の投稿は入らない）
export function listPosts(scope: Scope, signal?: AbortSignal) {
  return request<Post[]>(scope === 'following' ? '/posts?scope=following' : '/posts', { signal });
}

// 投稿者は API がログインしているユーザーに決める。画像（uploadImage で上げたキー）があれば、本文は空でもよい
export function createPost(content: string, imageKey: string) {
  return request<{ id: number }>('/posts', {
    method: 'POST',
    body: { content, image_key: imageKey },
  });
}

// 編集・削除は投稿者本人だけ（本人でなければ API が 403 を返す）。変えるのは本文だけ（画像はそのまま）
export function updatePost(id: number, content: string) {
  return request<{ message: string }>(`/posts/${id}`, {
    method: 'PUT',
    body: { content },
  });
}

// ---- ユーザー（ログイン必須）----

export function getUser(userId: number, signal?: AbortSignal) {
  return request<Profile>(`/users/${userId}`, { signal });
}

export function listUserPosts(userId: number, signal?: AbortSignal) {
  return request<Post[]>(`/users/${userId}/posts`, { signal });
}

// ---- フォロー（ログイン必須）----

// 何度送っても同じ結果になる（すでにフォローしていても、していなくても成功）
export function followUser(userId: number) {
  return request<null>(`/users/${userId}/follow`, { method: 'PUT' });
}

export function unfollowUser(userId: number) {
  return request<null>(`/users/${userId}/follow`, { method: 'DELETE' });
}

export function deletePost(id: number) {
  return request<{ message: string }>(`/posts/${id}`, {
    method: 'DELETE',
  });
}
