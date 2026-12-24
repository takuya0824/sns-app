import { useRef, useState, type ChangeEvent, type FormEvent, type KeyboardEvent } from 'react';
import { createPost, uploadImage } from '../api/endpoints';
import { useAutosize } from '../hooks/useAutosize';
import { useObjectUrl } from '../hooks/useObjectUrl';
import { countChars, IMAGE_TYPES, imageError, MAX_POST_LENGTH, MOD_KEY_LABEL } from '../lib/limits';
import { Avatar } from './Avatar';
import { Button, IconButton } from './Button';
import { CharCount } from './CharCount';
import { CloseIcon, ImageIcon } from './Icons';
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
  // 添える画像。投稿するときに S3 に上げる
  const [image, setImage] = useState<File | null>(null);
  const preview = useObjectUrl(image);
  const [busy, setBusy] = useState(false);
  const ref = useRef<HTMLTextAreaElement>(null);
  const fileRef = useRef<HTMLInputElement>(null);
  useAutosize(ref, content);

  const count = countChars(content.trim());
  // 本文か画像のどちらかがあれば投稿できる
  const canSubmit = (count > 0 || image !== null) && countChars(content) <= MAX_POST_LENGTH && !busy;

  const pickImage = (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    // 同じファイルを選び直しても change が起きるよう、空に戻す
    e.target.value = '';
    if (!file) return;
    const error = imageError(file);
    if (error) {
      toast.error(error);
      return;
    }
    setImage(file);
  };

  const submit = async (e?: FormEvent) => {
    e?.preventDefault();
    if (!canSubmit) return;
    setBusy(true);
    try {
      const imageKey = image ? await uploadImage('post', image) : '';
      const res = await createPost(content.trim(), imageKey);
      setContent('');
      setImage(null);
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
        {preview && (
          <div className={styles.preview}>
            <img src={preview} alt="添える画像" />
            <IconButton label="画像を外す" className={styles.removeImage} onClick={() => setImage(null)} disabled={busy}>
              <CloseIcon size={16} />
            </IconButton>
          </div>
        )}
        <div className={styles.footer}>
          <div className={styles.tools}>
            <Button
              variant="ghost"
              size="sm"
              icon={<ImageIcon size={18} />}
              onClick={() => fileRef.current?.click()}
              disabled={busy}
            >
              写真
            </Button>
            <input ref={fileRef} type="file" accept={IMAGE_TYPES.join(',')} hidden onChange={pickImage} />
            <span className={styles.hint}>{MOD_KEY_LABEL} + Enter で投稿</span>
          </div>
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
