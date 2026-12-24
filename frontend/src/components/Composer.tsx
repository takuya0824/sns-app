import { useRef, useState, type FormEvent, type KeyboardEvent } from 'react';
import { createPost } from '../api/endpoints';
import { useAutosize } from '../hooks/useAutosize';
import { countChars, MAX_POST_LENGTH, MOD_KEY_LABEL } from '../lib/limits';
import { Avatar } from './Avatar';
import { Button } from './Button';
import { CharCount } from './CharCount';
import { useToast } from './Toast';
import styles from './Composer.module.css';

type Props = {
  // アバターに使う（自分のユーザー ID と表示名）
  userId: number;
  name: string;
  avatarUrl?: string;
  // 自分の情報（/me）を読み込み中か
  loading: boolean;
  onPosted: (id: number) => void;
};

export function Composer({ userId, name, avatarUrl, loading, onPosted }: Props) {
  const toast = useToast();
  const [content, setContent] = useState('');
  const [busy, setBusy] = useState(false);
  const ref = useRef<HTMLTextAreaElement>(null);
  useAutosize(ref, content);

  const count = countChars(content.trim());
  const canSubmit = count > 0 && countChars(content) <= MAX_POST_LENGTH && !busy;

  const submit = async (e?: FormEvent) => {
    e?.preventDefault();
    if (!canSubmit) return;
    setBusy(true);
    try {
      const res = await createPost(content.trim());
      setContent('');
      toast.success('投稿しました');
      onPosted(res.id);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : '投稿できませんでした');
    } finally {
      setBusy(false);
      ref.current?.focus();
    }
  };

  const onKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
      e.preventDefault();
      submit();
    }
  };

  return (
    <form className={styles.composer} onSubmit={submit}>
      {/* 投稿カードと同じ色になるよう、ユーザー ID をもとにする */}
      <Avatar seed={userId} label={name} src={avatarUrl} size={42} ring loading={loading} />
      <div className={styles.body}>
        <label htmlFor="composer" className="visually-hidden">
          投稿の内容
        </label>
        <textarea
          id="composer"
          ref={ref}
          className={styles.textarea}
          placeholder="いまどうしてる？"
          rows={2}
          value={content}
          onChange={(e) => setContent(e.target.value)}
          onKeyDown={onKeyDown}
          disabled={busy}
        />
        <div className={styles.footer}>
          <span className={styles.hint}>{MOD_KEY_LABEL} + Enter で投稿</span>
          <div className={styles.actions}>
            {content.length > 0 && <CharCount count={countChars(content)} />}
            <Button type="submit" disabled={!canSubmit} loading={busy}>
              投稿する
            </Button>
          </div>
        </div>
      </div>
    </form>
  );
}
