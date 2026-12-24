import styles from './Avatar.module.css';

// ユーザーごとに色を変える（同じ ID なら常に同じ色）
const PALETTE = ['#6366f1', '#0ea5e9', '#14b8a6', '#22c55e', '#f59e0b', '#ef4444', '#ec4899', '#8b5cf6'];

type Props = {
  seed: string | number;
  label: string;
  size?: number;
  ring?: boolean; // 自分のアバターに、強調の色の輪を付ける
};

export function Avatar({ seed, label, size = 40, ring = false }: Props) {
  const key = String(seed);
  let hash = 0;
  for (const ch of key) hash = (hash * 31 + ch.charCodeAt(0)) >>> 0;
  const color = PALETTE[hash % PALETTE.length];
  const initial = label.trim().charAt(0).toUpperCase() || '?';

  return (
    <span
      className={ring ? `${styles.avatar} ${styles.ring}` : styles.avatar}
      style={{ width: size, height: size, fontSize: size * 0.42, background: color }}
      aria-hidden="true"
    >
      {initial}
    </span>
  );
}
