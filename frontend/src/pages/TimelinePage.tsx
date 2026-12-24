import { useEffect, useState } from 'react';
import { deletePost, logout } from '../api/endpoints';
import type { Me, Post, Scope } from '../api/types';
import { useAuth } from '../auth/AuthContext';
import type { Session } from '../auth/session';
import { Avatar } from '../components/Avatar';
import { Button, IconButton } from '../components/Button';
import { Composer } from '../components/Composer';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { AlertIcon, ChatIcon, LogoMark, LogoutIcon, RefreshIcon } from '../components/Icons';
import { PostCard, PostCardSkeleton } from '../components/PostCard';
import { useToast } from '../components/Toast';
import { DisplayNameDialog } from '../components/DisplayNameDialog';
import { useMe } from '../hooks/useMe';
import { usePosts } from '../hooks/usePosts';
import { UNNAMED_USER } from '../lib/limits';
import styles from './TimelinePage.module.css';

const TABS: { scope: Scope; label: string }[] = [
  { scope: 'all', label: 'すべて' },
  { scope: 'following', label: 'フォロー中' },
];

export function TimelinePage({ session }: { session: Session }) {
  const { signOut } = useAuth();
  const toast = useToast();
  const [scope, setScope] = useState<Scope>('all');
  const { posts, status, error, refreshing, reload, replace, remove, setFollowing } = usePosts(scope);
  const [highlightId, setHighlightId] = useState<number | null>(null);
  const [deleting, setDeleting] = useState<Post | null>(null);
  const [deleteBusy, setDeleteBusy] = useState(false);
  const [now, setNow] = useState(() => Date.now());
  const { me, setMe } = useMe();
  const [editingName, setEditingName] = useState(false);
  // 表示名が未設定（表示名の機能より前に登録したユーザー）なら、設定するまで閉じられないダイアログを出す
  const nameRequired = me !== null && me.display_name === '';
  const myName = me?.display_name || (me ? UNNAMED_USER : session.email);

  const handleNameSaved = async (updated: Me) => {
    setMe(updated);
    setEditingName(false);
    // 自分の投稿の表示名も変わるので取り直す
    await reload({ silent: true });
  };

  // 相対時刻（「3分前」など）を 1 分ごとに更新する
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 60 * 1000);
    return () => window.clearInterval(timer);
  }, []);

  const handlePosted = async (id: number) => {
    setHighlightId(id);
    setNow(Date.now());
    // 自分の投稿はフォロー中の一覧に入らないので、すべての一覧に切り替えて見せる（切り替えると取り直す）
    if (scope === 'following') {
      setScope('all');
      return;
    }
    await reload({ silent: true });
  };

  // API でセッションを取り消してから、画面をログアウトの状態にする。
  // 失敗したら Cookie が残っている可能性があるので、ログインしたままにする（Cookie は JavaScript から消せない）
  const handleLogout = async () => {
    try {
      await logout();
      signOut();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'ログアウトできませんでした');
    }
  };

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
    <div className={styles.page}>
      <header className={styles.header}>
        <div className={styles.headerInner}>
          <div className={styles.brand}>
            <LogoMark size={28} />
            <span>SNS App</span>
          </div>
          <div className={styles.user}>
            <button
              type="button"
              className={styles.profile}
              onClick={() => setEditingName(true)}
              disabled={!me}
              title={`${session.email}（クリックで表示名を変更）`}
            >
              <Avatar seed={me?.id ?? session.email} label={myName} size={30} />
              <span className={styles.email}>{myName}</span>
            </button>
            <IconButton label="ログアウト" onClick={handleLogout}>
              <LogoutIcon />
            </IconButton>
          </div>
        </div>
      </header>

      <main className={styles.main}>
        <Composer userId={me?.id ?? 0} name={myName} onPosted={handlePosted} />

        <section className={styles.feed} aria-labelledby="timeline-heading" aria-busy={status === 'loading'}>
          <div className={styles.feedHeader}>
            <h1 id="timeline-heading" className="visually-hidden">
              タイムライン
            </h1>
            <div className={styles.tabs} role="tablist" aria-label="表示する投稿">
              {TABS.map((tab) => (
                <button
                  key={tab.scope}
                  type="button"
                  role="tab"
                  aria-selected={scope === tab.scope}
                  className={styles.tab}
                  onClick={() => setScope(tab.scope)}
                >
                  {tab.label}
                  {scope === tab.scope && status === 'ready' && posts.length > 0 && (
                    <span className={styles.count}>{posts.length}</span>
                  )}
                </button>
              ))}
            </div>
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
                {scope === 'following' ? (
                  <>
                    <p className={styles.stateTitle}>フォロー中の人の投稿はまだありません</p>
                    <p className={styles.stateText}>「すべて」から、気になる人をフォローしてみましょう。</p>
                    <Button variant="secondary" onClick={() => setScope('all')}>
                      すべての投稿を見る
                    </Button>
                  </>
                ) : (
                  <>
                    <p className={styles.stateTitle}>まだ投稿がありません</p>
                    <p className={styles.stateText}>最初の投稿をしてみましょう。</p>
                  </>
                )}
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
                  onFollowChange={setFollowing}
                />
              ))}
          </div>
        </section>
      </main>

      {me && (
        <DisplayNameDialog
          open={nameRequired || editingName}
          me={me}
          required={nameRequired}
          onSaved={handleNameSaved}
          onClose={() => setEditingName(false)}
        />
      )}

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
    </div>
  );
}
