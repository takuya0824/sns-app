// ログイン状態の保存と読み出し
// アクセストークンは API が HttpOnly の Cookie に入れるので、ここには持たない（JavaScript からは読めない）

export type Session = {
  email: string;
  // アクセストークンの有効期限（ミリ秒）。/login が返す expires_at から求める
  expiresAt: number;
};

const STORAGE_KEY = 'sns-app.session';

export function createSession(email: string, expiresAt: string): Session {
  const time = Date.parse(expiresAt);
  // 読めなければ 1 時間（Cognito の既定）とみなす
  return { email, expiresAt: Number.isNaN(time) ? Date.now() + 60 * 60 * 1000 : time };
}

export function loadSession(): Session | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    const session = JSON.parse(raw) as Partial<Session> | null;
    // 書き換えられた値や壊れた値は捨てる（期限のない値が残り続けないように）
    if (
      typeof session?.email !== 'string' ||
      typeof session.expiresAt !== 'number' ||
      !(session.expiresAt > Date.now())
    ) {
      localStorage.removeItem(STORAGE_KEY);
      return null;
    }
    return { email: session.email, expiresAt: session.expiresAt };
  } catch {
    localStorage.removeItem(STORAGE_KEY);
    return null;
  }
}

export function saveSession(session: Session) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(session));
}

export function clearSession() {
  localStorage.removeItem(STORAGE_KEY);
}
