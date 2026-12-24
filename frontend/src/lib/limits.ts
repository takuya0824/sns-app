// 投稿の最大文字数（画面側の制限。API には文字数の制限はない）
export const MAX_POST_LENGTH = 500;

// 表示名の最大文字数（Go の model.MaxDisplayNameLength と同じ）
export const MAX_DISPLAY_NAME_LENGTH = 30;

// 自己紹介の最大文字数（Go の model.MaxBioLength と同じ）
export const MAX_BIO_LENGTH = 160;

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
