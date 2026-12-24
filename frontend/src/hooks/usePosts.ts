import { useCallback, useEffect, useRef, useState } from 'react';
import { ApiError } from '../api/client';
import type { Post } from '../api/types';

type Status = 'loading' | 'ready' | 'error';

type Options = {
  // フォローを外したら、その人の投稿を一覧から消す（フォロー中の一覧）
  removeOnUnfollow?: boolean;
};

// usePosts が返すもの（PostList の部品に渡す）
export type PostList = ReturnType<typeof usePosts>;

// 投稿の一覧を fetchPosts で取得して持つ。fetchPosts が変わったとき（useCallback で作る）と、
// 画面に戻ってきたとき（タブのフォーカス）にも取り直す

export function usePosts(fetchPosts: (signal: AbortSignal) => Promise<Post[]>, { removeOnUnfollow = false }: Options = {}) {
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
        const data = await fetchPosts(ac.signal);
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
    [fetchPosts],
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

  // フォローの状態が変わったら、同じ投稿者の投稿をまとめて書き換える
  const setFollowing = useCallback(
    (userId: number, following: boolean) => {
      setPosts((list) =>
        removeOnUnfollow && !following
          ? list.filter((p) => p.user_id !== userId)
          : list.map((p) => (p.user_id === userId ? { ...p, is_following: following } : p)),
      );
    },
    [removeOnUnfollow],
  );

  return { posts, status, error, refreshing, reload: load, replace, remove, setFollowing };
}
