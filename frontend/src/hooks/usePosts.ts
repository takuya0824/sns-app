import { useCallback, useEffect, useRef, useState } from 'react';
import { ApiError } from '../api/client';
import { listPosts } from '../api/endpoints';
import type { Post } from '../api/types';

type Status = 'loading' | 'ready' | 'error';

// 投稿の一覧を取得して持つ。画面に戻ってきたとき（タブのフォーカス）にも取り直す
export function usePosts() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [status, setStatus] = useState<Status>('loading');
  const [error, setError] = useState<string | null>(null);
  const [refreshing, setRefreshing] = useState(false);
  const controller = useRef<AbortController | null>(null);

  const load = useCallback(
    async ({ silent = false } = {}) => {
      controller.current?.abort();
      const ac = new AbortController();
      controller.current = ac;
      if (silent) setRefreshing(true);
      else setStatus('loading');

      try {
        const data = await listPosts(ac.signal);
        // 新しい順
        setPosts([...data].sort((a, b) => b.id - a.id));
        setStatus('ready');
        setError(null);
      } catch (err) {
        if (ac.signal.aborted) return;
        // 401 は AuthProvider がログアウトさせるので、ここでは何もしない
        if (err instanceof ApiError && err.status === 401) return;
        setError(err instanceof Error ? err.message : '投稿を読み込めませんでした。');
        if (!silent) setStatus('error');
      } finally {
        if (controller.current === ac) setRefreshing(false);
      }
    },
    [],
  );

  useEffect(() => {
    load();
    return () => controller.current?.abort();
  }, [load]);

  useEffect(() => {
    const onFocus = () => {
      if (document.visibilityState === 'visible') load({ silent: true });
    };
    document.addEventListener('visibilitychange', onFocus);
    return () => document.removeEventListener('visibilitychange', onFocus);
  }, [load]);

  const replace = useCallback((post: Post) => {
    setPosts((list) => list.map((p) => (p.id === post.id ? post : p)));
  }, []);

  const remove = useCallback((id: number) => {
    setPosts((list) => list.filter((p) => p.id !== id));
  }, []);

  return { posts, status, error, refreshing, reload: load, replace, remove };
}
