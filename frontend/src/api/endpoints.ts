import { request } from './client';
import type { LoginResponse, Me, Post, Profile, Scope } from './types';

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

// 表示名と自己紹介の両方を置き換える
export function updateMe(displayName: string, bio: string) {
  return request<Me>('/me', {
    method: 'PUT',
    body: { display_name: displayName, bio },
  });
}

// ---- 投稿（ログイン必須）----

// following はフォローしている人の投稿だけ（自分の投稿は入らない）
export function listPosts(scope: Scope, signal?: AbortSignal) {
  return request<Post[]>(scope === 'following' ? '/posts?scope=following' : '/posts', { signal });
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
