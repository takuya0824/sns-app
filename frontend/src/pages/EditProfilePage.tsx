import { useState, type FormEvent } from 'react';
import { Link, useNavigate } from 'react-router';
import { updateMe } from '../api/endpoints';
import type { Me } from '../api/types';
import { Avatar } from '../components/Avatar';
import { Button } from '../components/Button';
import { TextAreaField, TextField } from '../components/Field';
import { ArrowLeftIcon } from '../components/Icons';
import { useToast } from '../components/Toast';
import { countChars, isValidDisplayName, MAX_BIO_LENGTH, MAX_DISPLAY_NAME_LENGTH, UNNAMED_USER } from '../lib/limits';
import { useLayout } from './AppLayout';
import styles from './EditProfilePage.module.css';

// /edit-profile — 自分の表示名と自己紹介の編集。保存したら自分のプロフィールに戻る
export function EditProfilePage() {
  const { me, setMe } = useLayout();
  // /me を読み込むまでは、フォームを出さない（読み込んだ値を初期値にするため）
  return me ? <EditProfileForm me={me} onSaved={setMe} /> : null;
}

function EditProfileForm({ me, onSaved }: { me: Me; onSaved: (me: Me) => void }) {
  const navigate = useNavigate();
  const toast = useToast();
  const [displayName, setDisplayName] = useState(me.display_name);
  const [bio, setBio] = useState(me.bio);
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
      onSaved(await updateMe(displayName.trim(), bio.trim()));
      toast.success('プロフィールを保存しました');
      navigate(profilePath);
    } catch (err) {
      setErrors({ form: err instanceof Error ? err.message : '保存できませんでした' });
      setBusy(false);
    }
  };

  return (
    <section className={styles.card} aria-labelledby="edit-profile-title">
      <Link to={profilePath} className={styles.back}>
        <ArrowLeftIcon size={16} />
        プロフィールに戻る
      </Link>
      <div className={styles.heading}>
        <Avatar seed={me.id} label={displayName.trim() || UNNAMED_USER} size={56} ring />
        <h1 id="edit-profile-title" className={styles.title}>
          プロフィールを編集
        </h1>
      </div>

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
