import { request } from './client';
import type { LoginResponse, Me, Post } from './types';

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

export function updateMe(displayName: string) {
  return request<Me>('/me', {
    method: 'PUT',
    body: { display_name: displayName },
  });
}

// ---- 投稿（ログイン必須）----

export async function listPosts(signal?: AbortSignal) {
  // 古い API は 0 件のときに null を返すので、念のため [] にする
  const posts = await request<Post[] | null>('/posts', { signal });
  return posts ?? [];
}

// 投稿者は API がログインしているユーザーに決める
export function createPost(content: string) {
  return request<{ id: number }>('/posts', {
    method: 'POST',
    body: { content },
  });
}

// 編集・削除は投稿者本人だけ（本人でなければ API が 403 を返す）
export function updatePost(id: number, content: string) {
  return request<{ message: string }>(`/posts/${id}`, {
    method: 'PUT',
    body: { content },
  });
}

export function deletePost(id: number) {
  return request<{ message: string }>(`/posts/${id}`, {
    method: 'DELETE',
  });
}
