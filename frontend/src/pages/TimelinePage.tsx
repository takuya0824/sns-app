import { useCallback, useState } from 'react';
import { useNavigate } from 'react-router';
import { listPosts } from '../api/endpoints';
import type { Scope } from '../api/types';
import { Button } from '../components/Button';
import { Composer } from '../components/Composer';
import { EmptyText, PostList } from '../components/PostList';
import { useNow } from '../hooks/useNow';
import { usePosts } from '../hooks/usePosts';
import { UNNAMED_USER } from '../lib/limits';
import { useLayout } from './AppLayout';

// タイムライン。/ はすべての投稿、/following はフォローしている人の投稿だけ
export function TimelinePage({ scope }: { scope: Scope }) {
  const { session, me } = useLayout();
  const navigate = useNavigate();
  const fetchPosts = useCallback((signal: AbortSignal) => listPosts(scope, signal), [scope]);
  const list = usePosts(fetchPosts, { removeOnUnfollow: scope === 'following' });
  const [highlightId, setHighlightId] = useState<number | null>(null);
  const [now, setNow] = useNow();
  const myName = me?.display_name || (me ? UNNAMED_USER : session.email);

  const handlePosted = async (id: number) => {
    setHighlightId(id);
    setNow(Date.now());
    // 自分の投稿はフォロー中の一覧に入らないので、すべての一覧に移って見せる（移ると取り直す）
    if (scope === 'following') {
      navigate('/');
      return;
    }
    await list.reload({ silent: true });
  };

  return (
    <>
      <Composer userId={me?.id ?? 0} name={myName} onPosted={handlePosted} />
      <PostList
        title={scope === 'following' ? 'フォロー中の人の投稿' : 'すべての投稿'}
        list={list}
        now={now}
        highlightId={highlightId}
        empty={
          scope === 'following' ? (
            <EmptyText title="フォロー中の人の投稿はまだありません" text="「すべて」から、気になる人をフォローしてみましょう。">
              <Button variant="secondary" onClick={() => navigate('/')}>
                すべての投稿を見る
              </Button>
            </EmptyText>
          ) : (
            <EmptyText title="まだ投稿がありません" text="最初の投稿をしてみましょう。" />
          )
        }
      />
    </>
  );
}
