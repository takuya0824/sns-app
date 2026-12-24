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

  // 自分の表示名・自己紹介を変えたら、プロフィールにも映す
  const shown = isMe && profile && me ? { ...profile, display_name: me.display_name, bio: me.bio } : profile;
  const name = shown?.display_name || UNNAMED_USER;

  // プロフィールのボタンと、投稿のカードのボタンの両方の状態を合わせる
  const setFollowing = (id: number, following: boolean) => {
    if (id === userId) setProfile((p) => (p ? { ...p, is_following: following } : p));
    list.setFollowing(id, following);
  };

  const toggleFollow = async () => {
    if (!shown) return;
    const following = !shown.is_following;
    setFollowBusy(true);
    try {
      await (following ? followUser(userId) : unfollowUser(userId));
      setFollowing(userId, following);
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
        <div className={styles.banner} />
        <div className={styles.body}>
          <div className={styles.top}>
            <Avatar seed={userId} label={name} size={88} ring />
            {shown &&
              (isMe ? (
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
              ))}
          </div>
          {shown ? (
            <>
              <h2 className={styles.name}>{name}</h2>
              {shown.bio ? <p className={styles.bio}>{shown.bio}</p> : <p className={styles.noBio}>自己紹介はまだありません</p>}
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
        onFollowChange={setFollowing}
        empty={<EmptyText title="まだ投稿がありません" text={isMe ? 'タイムラインから投稿してみましょう。' : '投稿されたらここに出ます。'} />}
      />
    </>
  );
}
