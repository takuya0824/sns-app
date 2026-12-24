import { useEffect, useRef, useState, type FormEvent } from 'react';
import { updateMe } from '../api/endpoints';
import type { Me } from '../api/types';
import { countChars, isValidDisplayName, MAX_DISPLAY_NAME_LENGTH } from '../lib/limits';
import { Button } from './Button';
import { TextField } from './Field';
import { useToast } from './Toast';
import styles from './ConfirmDialog.module.css';

type Props = {
  open: boolean;
  me: Me;
  // 表示名が未設定のときは閉じられないようにする
  required: boolean;
  onSaved: (me: Me) => void;
  onClose: () => void;
};

export function DisplayNameDialog({ open, me, required, onSaved, onClose }: Props) {
  const toast = useToast();
  const ref = useRef<HTMLDialogElement>(null);
  const [value, setValue] = useState(me.display_name);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) {
      setValue(me.display_name);
      setError(null);
      dialog.showModal();
    }
    if (!open && dialog.open) dialog.close();
  }, [open, me.display_name]);

  const close = () => {
    if (!required && !busy) onClose();
  };

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (!isValidDisplayName(value)) {
      setError(`1〜${MAX_DISPLAY_NAME_LENGTH}文字で入力してください`);
      return;
    }
    setBusy(true);
    try {
      const updated = await updateMe(value.trim());
      onSaved(updated);
      toast.success('表示名を保存しました');
    } catch (err) {
      setError(err instanceof Error ? err.message : '保存できませんでした');
    } finally {
      setBusy(false);
    }
  };

  return (
    <dialog
      ref={ref}
      className={styles.dialog}
      aria-labelledby="display-name-title"
      onCancel={(e) => {
        e.preventDefault();
        close();
      }}
      onClick={(e) => {
        if (e.target === ref.current) close();
      }}
    >
      <form className={styles.body} onSubmit={submit} noValidate>
        <h2 id="display-name-title" className={styles.title}>
          {required ? '表示名を設定してください' : '表示名を変更'}
        </h2>
        <p className={styles.description}>
          {required ? '投稿に表示される名前です。あとから変更できます。' : '投稿に表示される名前です。'}
        </p>
        <div style={{ marginTop: 20 }}>
          <TextField
            label="表示名"
            value={value}
            onChange={(e) => {
              setValue(e.target.value);
              setError(null);
            }}
            error={error}
            hint={`${countChars(value.trim())} / ${MAX_DISPLAY_NAME_LENGTH} 文字`}
            autoComplete="nickname"
            autoFocus
          />
        </div>
        <div className={styles.actions}>
          {!required && (
            <Button variant="secondary" onClick={close} disabled={busy}>
              キャンセル
            </Button>
          )}
          <Button type="submit" loading={busy}>
            保存
          </Button>
        </div>
      </form>
    </dialog>
  );
}
