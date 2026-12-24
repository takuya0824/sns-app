import { avatarSrc, onAvatarError } from '../lib/defaultImages';
import styles from './Avatar.module.css';

type Props = {
  // プロフィール画像の URL。空なら既定の画像
  src?: string;
  size?: number;
  ring?: boolean; // 自分のアバターに、強調の色の輪を付ける
  // 画像があるか分かるまでは無地の丸にする（既定の画像が一瞬出てから画像に変わらないように）
  loading?: boolean;
};

export function Avatar({ src, size = 40, ring = false, loading = false }: Props) {
  const className = ring ? `${styles.avatar} ${styles.ring}` : styles.avatar;
  if (loading) {
    return <span className={className} style={{ width: size, height: size }} aria-hidden="true" />;
  }
  return (
    <img
      className={className}
      src={avatarSrc(src)}
      onError={onAvatarError}
      alt=""
      width={size}
      height={size}
      aria-hidden="true"
    />
  );
}
