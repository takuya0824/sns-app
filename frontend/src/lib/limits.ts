// 投稿の最大文字数（画面側の制限。API には文字数の制限はない）
export const MAX_POST_LENGTH = 500;

// 表示名の最大文字数（Go の model.MaxDisplayNameLength と同じ）
export const MAX_DISPLAY_NAME_LENGTH = 30;

// 自己紹介の最大文字数（Go の model.MaxBioLength と同じ）
export const MAX_BIO_LENGTH = 160;

// 上げられる画像（Go の handler の imageExtensions・util.MaxImageSize と同じ。大きさは S3 も署名の条件で確かめる）
export const IMAGE_TYPES = ['image/jpeg', 'image/png'];
export const MAX_IMAGE_SIZE = 5 * 1024 * 1024;

// 上げられない画像なら、その理由を返す
export function imageError(file: File) {
  if (!IMAGE_TYPES.includes(file.type)) return 'JPEG か PNG の画像を選んでください';
  if (file.size > MAX_IMAGE_SIZE) return '5MB 以下の画像を選んでください';
  return null;
}

// 表示名が未設定のときに出す名前
export const UNNAMED_USER = '名前未設定';

// Mac は ⌘、それ以外は Ctrl
export const MOD_KEY_LABEL =
  typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘' : 'Ctrl';

export function countChars(value: string) {
  // サロゲートペア（絵文字など）を 1 文字として数える
  return [...value].length;
}

// 表示名として使えるか（前後の空白を除いて 1〜30 文字）
export function isValidDisplayName(value: string) {
  const n = countChars(value.trim());
  return n >= 1 && n <= MAX_DISPLAY_NAME_LENGTH;
}
