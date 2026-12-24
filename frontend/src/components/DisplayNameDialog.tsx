import { useEffect, useRef, useState, type FormEvent } from 'react';
import { pickProfileFields, updateMe } from '../api/endpoints';
import type { Me } from '../api/types';
import { countChars, isValidDisplayName, MAX_DISPLAY_NAME_LENGTH } from '../lib/limits';
import { Button } from './Button';
import { TextField } from './Field';
import { useToast } from './Toast';
import styles from './ConfirmDialog.module.css';

type Props = {
  me: Me;
  onSaved: (me: Me) => void;
};

// 表示名が未設定のユーザーに、設定を求めるダイアログ（設定するまで閉じられない）。
// 表示を始めたら開き、保存したら呼び出し側が外す
export function DisplayNameDialog({ me, onSaved }: Props) {
  const toast = useToast();
  const ref = useRef<HTMLDialogElement>(null);
  const [value, setValue] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const dialog = ref.current;
    if (dialog && !dialog.open) dialog.showModal();
  }, []);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (!isValidDisplayName(value)) {
      setError(`1〜${MAX_DISPLAY_NAME_LENGTH}文字で入力してください`);
      return;
    }
    setBusy(true);
    try {
      // 表示名のほかは今の値のまま送る（PUT /me はすべてを置き換える）
      const updated = await updateMe({ ...pickProfileFields(me), display_name: value.trim() });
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
      // Esc で閉じない
      onCancel={(e) => e.preventDefault()}
    >
      <form className={styles.body} onSubmit={submit} noValidate>
        <h2 id="display-name-title" className={styles.title}>
          表示名を設定してください
        </h2>
        <p className={styles.description}>投稿に表示される名前です。あとからプロフィールで変更できます。</p>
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
          <Button type="submit" loading={busy}>
            保存
          </Button>
        </div>
      </form>
    </dialog>
  );
}
