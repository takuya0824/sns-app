import { useCallback, useEffect, useState } from 'react';
import { Link, useParams } from 'react-router';
import { ApiError } from '../api/client';
import { followUser, getUser, listUserPosts, unfollowUser } from '../api/endpoints';
import type { Profile } from '../api/types';
import { Avatar } from '../components/Avatar';
import { Button } from '../components/Button';
import { ArrowLeftIcon, EditIcon } from '../components/Icons';
import { EmptyText, PostList } from '../components/PostList';
import { useToast } from '../components/Toast';
import { useNow } from '../hooks/useNow';
import { usePosts } from '../hooks/usePosts';
import { UNNAMED_USER } from '../lib/limits';
import { useLayout } from './AppLayout';
import styles from './ProfilePage.module.css';

// /profile/:userId — ユーザーのプロフィールと投稿。自分なら編集、他人ならフォローのボタンを出す
export function ProfilePage() {
  const userId = Number(useParams().userId);
  const { me } = useLayout();
  const toast = useToast();
  const [profile, setProfile] = useState<Profile | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [followBusy, setFollowBusy] = useState(false);
  const [now] = useNow();
  const fetchPosts = useCallback((signal: AbortSignal) => listUserPosts(userId, signal), [userId]);
  const list = usePosts(fetchPosts);
  const isMe = me !== null && me.id === userId;

  useEffect(() => {
    const ac = new AbortController();
    setProfile(null);
    setError(null);
    getUser(userId, ac.signal).then(setProfile, (err) => {
      if (ac.signal.aborted) return;
      // 401 は AuthProvider がログアウトさせる
      if (err instanceof ApiError && err.status === 401) return;
      setError(err instanceof Error ? err.message : 'プロフィールを読み込めませんでした');
    });
    return () => ac.abort();
  }, [userId]);

  // 自分のプロフィールを変えたら、すぐに映す
  const shown =
    isMe && profile && me
      ? { ...profile, display_name: me.display_name, bio: me.bio, avatar_url: me.avatar_url, cover_url: me.cover_url }
      : profile;
  const name = shown?.display_name || UNNAMED_USER;

  const toggleFollow = async () => {
    if (!shown) return;
    const following = !shown.is_following;
    setFollowBusy(true);
    try {
      await (following ? followUser(userId) : unfollowUser(userId));
      setProfile((p) => (p ? { ...p, is_following: following } : p));
      toast.success(following ? `${name} さんをフォローしました` : `${name} さんのフォローを外しました`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'フォローを変更できませんでした');
    } finally {
      setFollowBusy(false);
    }
  };

  if (error) {
    return (
      <div className={styles.card} role="alert">
        <div className={styles.body}>
          <p className={styles.name}>{error}</p>
          <Link to="/" className={styles.back}>
            <ArrowLeftIcon size={16} />
            タイムラインに戻る
          </Link>
        </div>
      </div>
    );
  }

  return (
    <>
      <section className={styles.card} aria-label="プロフィール" aria-busy={!shown}>
        {/* 読み込むまでは無地にする（グラデーションが一瞬出てから画像に変わらないように） */}
        {!shown ? (
          <div className={styles.banner} />
        ) : shown.cover_url ? (
          <img className={styles.banner} src={shown.cover_url} alt="" />
        ) : (
          <div className={`${styles.banner} ${styles.defaultBanner}`} />
        )}
        <div className={styles.body}>
          <div className={styles.avatar}>
            <Avatar seed={userId} label={name} src={shown?.avatar_url} size={112} loading={!shown} />
          </div>
          {shown ? (
            <>
              <h2 className={styles.name}>{name}</h2>
              {shown.bio ? <p className={styles.bio}>{shown.bio}</p> : <p className={styles.noBio}>自己紹介はまだありません</p>}
              <div className={styles.actions}>
                {isMe ? (
                  <Link to="/edit-profile" className={styles.editLink}>
                    <EditIcon size={16} />
                    プロフィールを編集
                  </Link>
                ) : (
                  <Button
                    variant={shown.is_following ? 'secondary' : 'primary'}
                    aria-pressed={shown.is_following}
                    onClick={toggleFollow}
                    loading={followBusy}
                  >
                    {shown.is_following ? 'フォロー中' : 'フォロー'}
                  </Button>
                )}
              </div>
            </>
          ) : (
            <span className={styles.skeleton} />
          )}
        </div>
      </section>

      <PostList
        title="投稿"
        list={list}
        now={now}
        empty={<EmptyText title="まだ投稿がありません" text={isMe ? 'タイムラインから投稿してみましょう。' : '投稿されたらここに出ます。'} />}
      />
    </>
  );
}
