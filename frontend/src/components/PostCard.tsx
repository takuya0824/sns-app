import { useEffect, useRef, useState, type KeyboardEvent } from 'react';
import { Link } from 'react-router';
import { followUser, unfollowUser, updatePost } from '../api/endpoints';
import type { Post } from '../api/types';
import { useAutosize } from '../hooks/useAutosize';
import { countChars, MAX_POST_LENGTH, UNNAMED_USER } from '../lib/limits';
import { absoluteTime, relativeTime } from '../lib/time';
import { Avatar } from './Avatar';
import { Button, IconButton } from './Button';
import { CharCount } from './CharCount';
import { EditIcon, MoreIcon, TrashIcon } from './Icons';
import { useToast } from './Toast';
import styles from './PostCard.module.css';

type Props = {
  post: Post;
  now: number;
  highlighted?: boolean;
  onUpdated: (post: Post) => void;
  onRequestDelete: (post: Post) => void;
  onFollowChange: (userId: number, following: boolean) => void;
};

export function PostCard({ post, now, highlighted, onUpdated, onRequestDelete, onFollowChange }: Props) {
  const toast = useToast();
  const [menuOpen, setMenuOpen] = useState(false);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(post.content);
  const [saving, setSaving] = useState(false);
  const [followBusy, setFollowBusy] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  useAutosize(textareaRef, draft);

  const userName = post.author_name || UNNAMED_USER;
  const profilePath = `/profile/${post.user_id}`;
  const edited = post.updated_at !== post.created_at;
  const draftCount = countChars(draft);
  const canSave = draft.trim().length > 0 && draftCount <= MAX_POST_LENGTH && draft.trim() !== post.content && !saving;

  // メニューの外をクリック、または Esc で閉じる
  useEffect(() => {
    if (!menuOpen) return;
    const onPointer = (e: PointerEvent) => {
      if (!menuRef.current?.contains(e.target as Node)) setMenuOpen(false);
    };
    const onKey = (e: globalThis.KeyboardEvent) => {
      if (e.key === 'Escape') setMenuOpen(false);
    };
    document.addEventListener('pointerdown', onPointer);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('pointerdown', onPointer);
      document.removeEventListener('keydown', onKey);
    };
  }, [menuOpen]);

  useEffect(() => {
    if (editing) {
      const el = textareaRef.current;
      el?.focus();
      el?.setSelectionRange(el.value.length, el.value.length);
    }
  }, [editing]);

  const startEdit = () => {
    setMenuOpen(false);
    setDraft(post.content);
    setEditing(true);
  };

  const cancelEdit = () => {
    setEditing(false);
    setDraft(post.content);
  };

  const save = async () => {
    if (!canSave) return;
    setSaving(true);
    try {
      const content = draft.trim();
      await updatePost(post.id, content);
      // 更新日時は次に一覧を取り直したときに正しい値になる
      onUpdated({ ...post, content, updated_at: new Date().toISOString() });
      setEditing(false);
      toast.success('投稿を更新しました');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : '更新できませんでした');
    } finally {
      setSaving(false);
    }
  };

  const toggleFollow = async () => {
    const following = !post.is_following;
    setFollowBusy(true);
    try {
      await (following ? followUser(post.user_id) : unfollowUser(post.user_id));
      onFollowChange(post.user_id, following);
      toast.success(following ? `${userName} さんをフォローしました` : `${userName} さんのフォローを外しました`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'フォローを変更できませんでした');
    } finally {
      setFollowBusy(false);
    }
  };

  const onKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Escape') {
      e.preventDefault();
      cancelEdit();
    } else if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
      e.preventDefault();
      save();
    }
  };

  return (
    <article className={`${styles.card} ${highlighted ? styles.highlight : ''}`} aria-label={`${userName} の投稿`}>
      {/* アバターと名前を押すと、投稿者のプロフィールへ移る（アバターは名前と同じリンクなので、読み上げとタブ移動からは外す） */}
      <Link to={profilePath} className={styles.avatarLink} tabIndex={-1} aria-hidden="true">
        <Avatar seed={post.user_id} label={userName} />
      </Link>
      <div className={styles.body}>
        <header className={styles.header}>
          <Link to={profilePath} className={styles.name}>
            {userName}
          </Link>
          {post.is_mine && <span className={styles.you}>あなた</span>}
          <span className={styles.meta}>
            <time dateTime={post.created_at} title={absoluteTime(post.created_at)}>
              {relativeTime(post.created_at, now)}
            </time>
            {edited && (
              <span title={`編集: ${absoluteTime(post.updated_at)}`}>
                <span aria-hidden="true"> · </span>編集済み
              </span>
            )}
          </span>

          {/* フォローできるのは他人の投稿だけ */}
          {!post.is_mine && (
            <Button
              size="sm"
              variant={post.is_following ? 'secondary' : 'primary'}
              aria-pressed={post.is_following}
              onClick={toggleFollow}
              loading={followBusy}
              className={styles.follow}
            >
              {post.is_following ? 'フォロー中' : 'フォロー'}
            </Button>
          )}

          {/* 編集・削除できるのは自分の投稿だけ */}
          {post.is_mine && !editing && (
            <div className={styles.menu} ref={menuRef}>
              <IconButton
                label="投稿のメニュー"
                aria-haspopup="menu"
                aria-expanded={menuOpen}
                onClick={() => setMenuOpen((v) => !v)}
              >
                <MoreIcon />
              </IconButton>
              {menuOpen && (
                <div className={styles.dropdown} role="menu">
                  <button type="button" role="menuitem" className={styles.item} onClick={startEdit} autoFocus>
                    <EditIcon size={16} /> 編集
                  </button>
                  <button
                    type="button"
                    role="menuitem"
                    className={`${styles.item} ${styles.danger}`}
                    onClick={() => {
                      setMenuOpen(false);
                      onRequestDelete(post);
                    }}
                  >
                    <TrashIcon size={16} /> 削除
                  </button>
                </div>
              )}
            </div>
          )}
        </header>

        {editing ? (
          <div className={styles.editor}>
            <label htmlFor={`edit-${post.id}`} className="visually-hidden">
              投稿を編集
            </label>
            <textarea
              id={`edit-${post.id}`}
              ref={textareaRef}
              className={styles.textarea}
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              onKeyDown={onKeyDown}
              disabled={saving}
            />
            <div className={styles.editorFooter}>
              <CharCount count={draftCount} />
              <div className={styles.editorActions}>
                <Button variant="ghost" size="sm" onClick={cancelEdit} disabled={saving}>
                  キャンセル
                </Button>
                <Button size="sm" onClick={save} disabled={!canSave} loading={saving}>
                  保存
                </Button>
              </div>
            </div>
          </div>
        ) : (
          <p className={styles.content}>{post.content}</p>
        )}
      </div>
    </article>
  );
}

// 読み込み中に出す骨組み
export function PostCardSkeleton() {
  return (
    <div className={styles.card} aria-hidden="true">
      <span className={`${styles.skeleton} ${styles.skeletonAvatar}`} />
      <div className={styles.body}>
        <span className={`${styles.skeleton} ${styles.skeletonLine}`} style={{ width: '32%' }} />
        <span className={`${styles.skeleton} ${styles.skeletonLine}`} style={{ width: '92%', marginTop: 14 }} />
        <span className={`${styles.skeleton} ${styles.skeletonLine}`} style={{ width: '64%', marginTop: 8 }} />
      </div>
    </div>
  );
}
