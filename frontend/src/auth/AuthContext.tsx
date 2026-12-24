import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { setUnauthorizedHandler } from '../api/client';
import { clearSession, createSession, loadSession, saveSession, type Session } from './session';

type AuthContextValue = {
  session: Session | null;
  // ログアウトした理由（ログイン画面に表示する）
  notice: string | null;
  signIn: (email: string, expiresAt: string) => void;
  signOut: (notice?: string) => void;
  clearNotice: () => void;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(() => loadSession());
  const [notice, setNotice] = useState<string | null>(null);

  const signIn = useCallback((email: string, expiresAt: string) => {
    const next = createSession(email, expiresAt);
    saveSession(next);
    setSession(next);
    setNotice(null);
  }, []);

  const signOut = useCallback((reason?: string) => {
    clearSession();
    setSession(null);
    setNotice(reason ?? null);
  }, []);

  // API が 401 を返したら（Cookie の期限切れ・ほかの端末でのログアウトなど）ログアウトする
  // ログインに失敗したときの 401 は、ログインしていないので何もしない
  useEffect(() => {
    setUnauthorizedHandler(() => {
      if (loadSession()) signOut('ログインの有効期限が切れました。もう一度ログインしてください。');
    });
    return () => setUnauthorizedHandler(null);
  }, [signOut]);

  // 有効期限になったら自動でログアウトする
  useEffect(() => {
    if (!session) return;
    const ms = session.expiresAt - Date.now();
    const timer = window.setTimeout(
      () => signOut('ログインの有効期限が切れました。もう一度ログインしてください。'),
      Math.max(ms, 0),
    );
    return () => window.clearTimeout(timer);
  }, [session, signOut]);

  // 別のタブでのログイン・ログアウトに追従する
  useEffect(() => {
    const onStorage = () => setSession(loadSession());
    window.addEventListener('storage', onStorage);
    return () => window.removeEventListener('storage', onStorage);
  }, []);

  const value = useMemo(
    () => ({ session, notice, signIn, signOut, clearNotice: () => setNotice(null) }),
    [session, notice, signIn, signOut],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth は AuthProvider の中で使う');
  return ctx;
}
