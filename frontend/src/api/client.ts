// Go の API を呼ぶための共通処理

// vite.config.ts のプロキシが /api を Go の API へ転送する。
// 認証は HttpOnly の Cookie で行い、API は CORS を許可しないので、必ず同じオリジンから呼ぶ
const BASE_URL = '/api';

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

type RequestOptions = {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  body?: unknown;
  signal?: AbortSignal;
};

// API が 401 を返したときに呼ぶ処理（AuthProvider が登録する）
let onUnauthorized: (() => void) | null = null;

export function setUnauthorizedHandler(handler: (() => void) | null) {
  onUnauthorized = handler;
}

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { method = 'GET', body, signal } = options;
  const headers: Record<string, string> = {};
  if (body !== undefined) headers['Content-Type'] = 'application/json';

  let res: Response;
  try {
    res = await fetch(BASE_URL + path, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
      signal,
    });
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') throw err;
    throw new ApiError(0, 'サーバーに接続できませんでした。API が起動しているか確認してください。');
  }

  // API はエラーを text/plain で返すので、いったんテキストで読む
  const text = await res.text();

  if (!res.ok) {
    if (res.status === 401) onUnauthorized?.();
    throw new ApiError(res.status, text.trim() || `エラーが発生しました（HTTP ${res.status}）`);
  }

  if (!text) return null as T;
  try {
    return JSON.parse(text) as T;
  } catch {
    throw new ApiError(res.status, 'サーバーから想定外の応答がありました。');
  }
}
