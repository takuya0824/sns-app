import { useEffect, useState } from 'react';
import { getMe } from '../api/endpoints';
import type { Me } from '../api/types';

// ログインしているユーザーの情報（表示名など）
export function useMe() {
  const [me, setMe] = useState<Me | null>(null);

  useEffect(() => {
    const ac = new AbortController();
    // 失敗しても画面は session.email で表示を続ける（401 は AuthProvider がログアウトさせる）
    getMe(ac.signal).then(setMe, () => {});
    return () => ac.abort();
  }, []);

  return { me, setMe };
}
