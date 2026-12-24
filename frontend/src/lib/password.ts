// Cognito のユーザープール（infra/cognito-local/cognito.tf の password_policy）と同じ条件
export const PASSWORD_RULES = [
  { label: '8文字以上', test: (v: string) => v.length >= 8 },
  { label: '大文字を含む', test: (v: string) => /[A-Z]/.test(v) },
  { label: '小文字を含む', test: (v: string) => /[a-z]/.test(v) },
  { label: '数字を含む', test: (v: string) => /[0-9]/.test(v) },
] as const;

export function isValidPassword(value: string) {
  return PASSWORD_RULES.every((rule) => rule.test(value));
}

export function isValidEmail(value: string) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value);
}
