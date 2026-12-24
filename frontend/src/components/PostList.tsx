import { useState, type ReactNode } from 'react';
import { deletePost } from '../api/endpoints';
import type { Post } from '../api/types';
import type { PostList as PostListState } from '../hooks/usePosts';
import { Button, IconButton } from './Button';
import { ConfirmDialog } from './ConfirmDialog';
import { AlertIcon, ChatIcon, RefreshIcon } from './Icons';
import { PostCard, PostCardSkeleton } from './PostCard';
import { useToast } from './Toast';
import styles from './PostList.module.css';

type Props = {
  title: string;
  list: PostListState;
  now: number;
  // 投稿がないときに出すもの（アイコンの下）
  empty: ReactNode;
  highlightId?: number | null;
  // 省くと list.setFollowing だけを呼ぶ
  onFollowChange?: (userId: number, following: boolean) => void;
};

// 投稿の一覧（見出し・読み込み中・エラー・空・カード）と、削除の確認ダイアログ
export function PostList({ title, list, now, empty, highlightId = null, onFollowChange }: Props) {
  const toast = useToast();
  const { posts, status, error, refreshing, reload, replace, remove, setFollowing } = list;
  const [deleting, setDeleting] = useState<Post | null>(null);
  const [deleteBusy, setDeleteBusy] = useState(false);

  const confirmDelete = async () => {
    if (!deleting) return;
    setDeleteBusy(true);
    try {
      await deletePost(deleting.id);
      remove(deleting.id);
      toast.success('投稿を削除しました');
      setDeleting(null);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : '削除できませんでした');
    } finally {
      setDeleteBusy(false);
    }
  };

  return (
    <section className={styles.feed} aria-labelledby="feed-heading" aria-busy={status === 'loading'}>
      <div className={styles.feedHeader}>
        <h1 id="feed-heading" className={styles.feedTitle}>
          {title}
        </h1>
        <IconButton
          label="最新の投稿を読み込む"
          onClick={() => reload({ silent: true })}
          disabled={status === 'loading' || refreshing}
          className={refreshing ? styles.spinning : undefined}
        >
          <RefreshIcon />
        </IconButton>
      </div>

      <div className={styles.list}>
        {status === 'loading' && (
          <>
            <PostCardSkeleton />
            <PostCardSkeleton />
            <PostCardSkeleton />
          </>
        )}

        {status === 'error' && (
          <div className={styles.state} role="alert">
            <span className={`${styles.stateIcon} ${styles.stateError}`}>
              <AlertIcon size={22} />
            </span>
            <p className={styles.stateTitle}>投稿を読み込めませんでした</p>
            <p className={styles.stateText}>{error}</p>
            <Button variant="secondary" onClick={() => reload()}>
              もう一度読み込む
            </Button>
          </div>
        )}

        {status === 'ready' && posts.length === 0 && (
          <div className={styles.state}>
            <span className={styles.stateIcon}>
              <ChatIcon size={22} />
            </span>
            {empty}
          </div>
        )}

        {status === 'ready' &&
          posts.map((post) => (
            <PostCard
              key={post.id}
              post={post}
              now={now}
              highlighted={post.id === highlightId}
              onUpdated={replace}
              onRequestDelete={setDeleting}
              onFollowChange={onFollowChange ?? setFollowing}
            />
          ))}
      </div>

      <ConfirmDialog
        open={deleting !== null}
        title="この投稿を削除しますか？"
        description="削除した投稿は元に戻せません。"
        confirmLabel="削除する"
        danger
        loading={deleteBusy}
        onConfirm={confirmDelete}
        onCancel={() => setDeleting(null)}
      />
    </section>
  );
}

// 空のときの見出しと説明（PostList の empty に渡す）
export function EmptyText({ title, text, children }: { title: string; text: string; children?: ReactNode }) {
  return (
    <>
      <p className={styles.stateTitle}>{title}</p>
      <p className={styles.stateText}>{text}</p>
      {children}
    </>
  );
}
