import { useEffect, useRef, useState, type ChangeEvent, type FormEvent, type ReactNode } from 'react';
import { Link, useNavigate } from 'react-router';
import { updateMe, uploadImage } from '../api/endpoints';
import type { ImageKind, Me } from '../api/types';
import { Avatar } from '../components/Avatar';
import { Button } from '../components/Button';
import { TextAreaField, TextField } from '../components/Field';
import { ArrowLeftIcon, ImageIcon } from '../components/Icons';
import { useToast } from '../components/Toast';
import {
  countChars,
  IMAGE_TYPES,
  imageError,
  isValidDisplayName,
  MAX_BIO_LENGTH,
  MAX_DISPLAY_NAME_LENGTH,
  UNNAMED_USER,
} from '../lib/limits';
import { useLayout } from './AppLayout';
import styles from './EditProfilePage.module.css';

// /edit-profile — 自分のプロフィールの編集。保存したら自分のプロフィールに戻る
export function EditProfilePage() {
  const { me, setMe } = useLayout();
  // /me を読み込むまでは、フォームを出さない（読み込んだ値を初期値にするため）
  return me ? <EditProfileForm me={me} onSaved={setMe} /> : null;
}

// 編集中の画像。選んだファイルは保存するときに S3 に上げる（キャンセルしたら上げない）
type ImageState = {
  key: string; // 今の画像のキー（新しいファイルを選んだら空）
  url: string; // 今の画像の URL
  file: File | null;
};

function useImage(key: string, url: string) {
  const [image, setImage] = useState<ImageState>({ key, url, file: null });
  const [preview, setPreview] = useState('');

  // 選んだファイルのプレビューの URL を作り、替えたときと画面を離れたときに解放する
  useEffect(() => {
    if (!image.file) return;
    const objectUrl = URL.createObjectURL(image.file);
    setPreview(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [image.file]);

  return {
    image,
    shownUrl: image.file ? preview : image.url,
    pick: (file: File) => setImage({ key: '', url: '', file }),
  };
}

// 保存する画像のキー。新しいファイルなら S3 に上げる
function saveImage(kind: ImageKind, image: ImageState) {
  return image.file ? uploadImage(kind, image.file) : Promise.resolve(image.key);
}

function EditProfileForm({ me, onSaved }: { me: Me; onSaved: (me: Me) => void }) {
  const navigate = useNavigate();
  const toast = useToast();
  const [displayName, setDisplayName] = useState(me.display_name);
  const [bio, setBio] = useState(me.bio);
  const avatar = useImage(me.avatar_key, me.avatar_url);
  const cover = useImage(me.cover_key, me.cover_url);
  const [errors, setErrors] = useState<{ displayName?: string; bio?: string; form?: string }>({});
  const [busy, setBusy] = useState(false);
  const bioCount = countChars(bio.trim());
  const profilePath = `/profile/${me.id}`;

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    const next = {
      displayName: isValidDisplayName(displayName) ? undefined : `1〜${MAX_DISPLAY_NAME_LENGTH}文字で入力してください`,
      bio: bioCount <= MAX_BIO_LENGTH ? undefined : `${MAX_BIO_LENGTH}文字以内で入力してください`,
    };
    setErrors(next);
    if (next.displayName || next.bio) return;

    setBusy(true);
    try {
      const [avatarKey, coverKey] = await Promise.all([saveImage('avatar', avatar.image), saveImage('cover', cover.image)]);
      onSaved(
        await updateMe({ display_name: displayName.trim(), bio: bio.trim(), avatar_key: avatarKey, cover_key: coverKey }),
      );
      toast.success('プロフィールを保存しました');
      navigate(profilePath);
    } catch (err) {
      setErrors({ form: err instanceof Error ? err.message : '保存できませんでした' });
      setBusy(false);
    }
  };

  // 選べない画像なら、トーストで知らせて選び直してもらう
  const handlePick = (pick: (file: File) => void) => (file: File) => {
    const error = imageError(file);
    if (error) {
      toast.error(error);
      return;
    }
    pick(file);
  };

  return (
    <section className={styles.card} aria-labelledby="edit-profile-title">
      <Link to={profilePath} className={styles.back}>
        <ArrowLeftIcon size={16} />
        プロフィールに戻る
      </Link>
      <h1 id="edit-profile-title" className={styles.title}>
        プロフィールを編集
      </h1>

      {/* カバー画像とアバターは、押すとファイルを選べる（ホバーで「変更」を出す） */}
      <div className={styles.images}>
        <ImagePicker className={styles.cover} label="カバー画像を変更" onPick={handlePick(cover.pick)} disabled={busy}>
          {cover.shownUrl && <img className={styles.coverImage} src={cover.shownUrl} alt="" />}
          <span className={styles.overlay}>
            <ImageIcon size={18} />
            カバー画像を変更
          </span>
        </ImagePicker>
        <ImagePicker className={styles.avatar} label="プロフィール画像を変更" onPick={handlePick(avatar.pick)} disabled={busy}>
          <Avatar seed={me.id} label={displayName.trim() || UNNAMED_USER} src={avatar.shownUrl} size={96} />
          <span className={`${styles.overlay} ${styles.round}`}>変更</span>
        </ImagePicker>
      </div>

      <p className={styles.imageHint}>JPEG か PNG、5MB まで</p>

      <form className={styles.form} onSubmit={submit} noValidate>
        <TextField
          label="表示名"
          value={displayName}
          onChange={(e) => {
            setDisplayName(e.target.value);
            setErrors((v) => ({ ...v, displayName: undefined }));
          }}
          error={errors.displayName}
          hint={`${countChars(displayName.trim())} / ${MAX_DISPLAY_NAME_LENGTH} 文字`}
          autoComplete="nickname"
        />
        <TextAreaField
          label="自己紹介"
          value={bio}
          onChange={(e) => {
            setBio(e.target.value);
            setErrors((v) => ({ ...v, bio: undefined }));
          }}
          error={errors.bio}
          hint={`${bioCount} / ${MAX_BIO_LENGTH} 文字`}
          placeholder="好きなことや、最近していることなど"
        />
        {errors.form && (
          <p className={styles.formError} role="alert">
            {errors.form}
          </p>
        )}
        <div className={styles.actions}>
          <Button variant="secondary" onClick={() => navigate(profilePath)} disabled={busy}>
            キャンセル
          </Button>
          <Button type="submit" loading={busy}>
            保存
          </Button>
        </div>
      </form>
    </section>
  );
}

// 押すとファイルを選べるボタン（見えない input を開く）。見た目は children で渡す
function ImagePicker({
  className,
  label,
  onPick,
  disabled,
  children,
}: {
  className: string;
  label: string;
  onPick: (file: File) => void;
  disabled: boolean;
  children: ReactNode;
}) {
  const ref = useRef<HTMLInputElement>(null);
  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    // 同じファイルを選び直しても change が起きるよう、空に戻す
    e.target.value = '';
    if (file) onPick(file);
  };

  return (
    <>
      <button type="button" className={className} aria-label={label} onClick={() => ref.current?.click()} disabled={disabled}>
        {children}
      </button>
      <input ref={ref} type="file" accept={IMAGE_TYPES.join(',')} hidden onChange={handleChange} />
    </>
  );
}
