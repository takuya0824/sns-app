import styles from './Avatar.module.css';

// ユーザーごとに色を変える（同じ ID なら常に同じ色）
const PALETTE = ['#6366f1', '#0ea5e9', '#14b8a6', '#22c55e', '#f59e0b', '#ef4444', '#ec4899', '#8b5cf6'];

type Props = {
  seed: string | number;
  label: string;
  // プロフィール画像の URL。空なら、色と頭文字で描く
  src?: string;
  size?: number;
  ring?: boolean; // 自分のアバターに、強調の色の輪を付ける
  // 画像があるか分かるまでは無地の丸にする（色と頭文字が一瞬出てから画像に変わらないように）
  loading?: boolean;
};

export function Avatar({ seed, label, src, size = 40, ring = false, loading = false }: Props) {
  const className = ring ? `${styles.avatar} ${styles.ring}` : styles.avatar;
  if (loading) {
    return <span className={`${className} ${styles.blank}`} style={{ width: size, height: size }} aria-hidden="true" />;
  }
  if (src) {
    return <img className={className} src={src} alt="" width={size} height={size} aria-hidden="true" />;
  }

  const key = String(seed);
  let hash = 0;
  for (const ch of key) hash = (hash * 31 + ch.charCodeAt(0)) >>> 0;
  const color = PALETTE[hash % PALETTE.length];
  const initial = label.trim().charAt(0).toUpperCase() || '?';

  return (
    <span
      className={className}
      style={{ width: size, height: size, fontSize: size * 0.42, background: color }}
      aria-hidden="true"
    >
      {initial}
    </span>
  );
}
