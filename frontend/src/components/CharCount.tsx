import { MAX_POST_LENGTH } from '../lib/limits';
import styles from './CharCount.module.css';

// 残りの文字数を円で表す。残りが少なくなったら数字も出す
export function CharCount({ count, max = MAX_POST_LENGTH }: { count: number; max?: number }) {
  const remaining = max - count;
  const ratio = Math.min(count / max, 1);
  const r = 9;
  const circumference = 2 * Math.PI * r;
  const state = remaining < 0 ? styles.over : remaining <= 20 ? styles.warn : '';

  return (
    <span className={`${styles.wrap} ${state}`} aria-live="polite">
      {remaining <= 50 && <span className={styles.number}>{remaining}</span>}
      <svg width="24" height="24" viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="12" cy="12" r={r} className={styles.track} />
        <circle
          cx="12"
          cy="12"
          r={r}
          className={styles.bar}
          strokeDasharray={circumference}
          strokeDashoffset={circumference * (1 - ratio)}
        />
      </svg>
      <span className="visually-hidden">
        {remaining >= 0 ? `残り ${remaining} 文字` : `${-remaining} 文字オーバー`}
      </span>
    </span>
  );
}
