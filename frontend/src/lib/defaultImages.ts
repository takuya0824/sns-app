import type { SyntheticEvent } from 'react';
import defaultAvatar from '../assets/default-avatar.png';
import defaultCover from '../assets/default-cover.jpeg';

// プロフィール画像・カバー画像が未設定のときに出す画像
export const avatarSrc = (url: string | undefined) => url || defaultAvatar;
export const coverSrc = (url: string | undefined) => url || defaultCover;

// 画像が読めないとき（S3 から消えたときなど）も、既定の画像に替える
export const onAvatarError = (e: SyntheticEvent<HTMLImageElement>) => {
  e.currentTarget.src = defaultAvatar;
};
export const onCoverError = (e: SyntheticEvent<HTMLImageElement>) => {
  e.currentTarget.src = defaultCover;
};
