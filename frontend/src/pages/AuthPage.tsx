import { useState, type FormEvent } from 'react';
import { ApiError } from '../api/client';
import { confirmSignup, login, signup } from '../api/endpoints';
import { useAuth } from '../auth/AuthContext';
import { Button } from '../components/Button';
import { PasswordField, TextField } from '../components/Field';
import { AlertIcon, ArrowLeftIcon, ChatIcon, CheckIcon, DotIcon, InfoIcon, LogoMark, MailIcon } from '../components/Icons';
import { isValidDisplayName, MAX_DISPLAY_NAME_LENGTH } from '../lib/limits';
import { isValidEmail, isValidPassword, PASSWORD_RULES } from '../lib/password';
import styles from './AuthPage.module.css';

type Mode = 'login' | 'signup' | 'confirm';
type Banner = { kind: 'error' | 'success' | 'info'; text: string } | null;

function errorMessage(err: unknown, fallback: string) {
  if (err instanceof ApiError && err.status === 0) return err.message;
  return fallback;
}

export function AuthPage() {
  const { signIn, notice, clearNotice } = useAuth();
  const [mode, setMode] = useState<Mode>('login');
  const [email, setEmail] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [password, setPassword] = useState('');
  const [code, setCode] = useState('');
  const [busy, setBusy] = useState(false);
  const [banner, setBanner] = useState<Banner>(notice ? { kind: 'info', text: notice } : null);
  const [errors, setErrors] = useState<{ displayName?: string; email?: string; password?: string; code?: string }>({});
  // 新規登録の直後だけ、確認が済んだら自動でログインするためにパスワードを覚えておく（メモリ上だけ）
  const [pendingPassword, setPendingPassword] = useState<string | null>(null);
  const [loginFailed, setLoginFailed] = useState(false);

  const switchMode = (next: Mode) => {
    setMode(next);
    setBanner(null);
    setErrors({});
    setLoginFailed(false);
    // 確認コードの画面を離れたら、自動ログイン用のパスワードを捨てる
    // （残すと、メールアドレスを変えて確認画面に戻ったときに別のアカウントへ送られる）
    setPendingPassword(null);
    clearNotice();
  };

  const validateEmail = () => {
    if (!email.trim()) return 'メールアドレスを入力してください';
    if (!isValidEmail(email.trim())) return 'メールアドレスの形式が正しくありません';
    return undefined;
  };

  const handleLogin = async (e: FormEvent) => {
    e.preventDefault();
    const next = {
      email: validateEmail(),
      password: password ? undefined : 'パスワードを入力してください',
    };
    setErrors(next);
    if (next.email || next.password) return;

    setBusy(true);
    setBanner(null);
    setLoginFailed(false);
    try {
      const res = await login(email.trim(), password);
      signIn(email.trim(), res.expires_at);
    } catch (err) {
      setLoginFailed(!(err instanceof ApiError && err.status === 0));
      setBanner({
        kind: 'error',
        text: errorMessage(err, 'メールアドレスかパスワードが正しくありません。'),
      });
    } finally {
      setBusy(false);
    }
  };

  const handleSignup = async (e: FormEvent) => {
    e.preventDefault();
    const next = {
      displayName: isValidDisplayName(displayName) ? undefined : `表示名は1〜${MAX_DISPLAY_NAME_LENGTH}文字で入力してください`,
      email: validateEmail(),
      password: isValidPassword(password) ? undefined : 'パスワードの条件を満たしていません',
    };
    setErrors(next);
    if (next.displayName || next.email || next.password) return;

    setBusy(true);
    setBanner(null);
    try {
      await signup(email.trim(), password, displayName.trim());
      setPendingPassword(password);
      setCode('');
      setMode('confirm');
      setBanner({ kind: 'success', text: `${email.trim()} に確認コードを送りました。` });
    } catch (err) {
      setBanner({
        kind: 'error',
        text: errorMessage(err, '登録できませんでした。このメールアドレスがすでに登録されている可能性があります。'),
      });
    } finally {
      setBusy(false);
    }
  };

  const handleConfirm = async (e: FormEvent) => {
    e.preventDefault();
    const next = {
      email: validateEmail(),
      code: /^\d{6}$/.test(code) ? undefined : '6 桁の数字を入力してください',
    };
    setErrors(next);
    if (next.email || next.code) return;

    setBusy(true);
    setBanner(null);
    try {
      await confirmSignup(email.trim(), code);
      if (pendingPassword) {
        // 登録した直後なら、そのままログインする
        const res = await login(email.trim(), pendingPassword);
        setPendingPassword(null);
        signIn(email.trim(), res.expires_at);
        return;
      }
      setPassword('');
      setMode('login');
      setBanner({ kind: 'success', text: '確認が完了しました。ログインしてください。' });
    } catch (err) {
      setBanner({
        kind: 'error',
        text: errorMessage(err, '確認コードが正しくないか、有効期限が切れています。'),
      });
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className={styles.page}>
      <aside className={styles.hero}>
        <div className={styles.heroInner}>
          <div className={styles.brand}>
            <LogoMark size={36} />
            <span>Hitokoto</span>
          </div>
          <h1 className={styles.heroTitle}>
            いま考えていることを、
            <br />
            気軽にシェアしよう。
          </h1>
          <ul className={styles.heroList}>
            <li>
              <ChatIcon size={18} /> 思いついたらすぐ投稿
            </li>
            <li>
              <MailIcon size={18} /> メールアドレスだけで登録
            </li>
          </ul>
        </div>
      </aside>

      <main className={styles.main}>
        <div className={styles.card}>
          <div className={styles.mobileBrand}>
            <LogoMark size={32} />
            <span>Hitokoto</span>
          </div>

          {mode === 'confirm' ? (
            <button type="button" className={styles.back} onClick={() => switchMode(pendingPassword ? 'signup' : 'login')}>
              <ArrowLeftIcon size={16} /> 戻る
            </button>
          ) : (
            <div className={styles.tabs} role="tablist" aria-label="ログインまたは新規登録">
              <button
                type="button"
                role="tab"
                aria-selected={mode === 'login'}
                className={mode === 'login' ? styles.tabActive : styles.tab}
                onClick={() => switchMode('login')}
              >
                ログイン
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={mode === 'signup'}
                className={mode === 'signup' ? styles.tabActive : styles.tab}
                onClick={() => switchMode('signup')}
              >
                新規登録
              </button>
            </div>
          )}

          <h2 className={styles.title}>
            {mode === 'login' && 'おかえりなさい'}
            {mode === 'signup' && 'アカウントを作成'}
            {mode === 'confirm' && 'メールアドレスの確認'}
          </h2>
          <p className={styles.subtitle}>
            {mode === 'login' && 'メールアドレスとパスワードでログインします。'}
            {mode === 'signup' && '登録後、メールに届く確認コードを入力すると使えるようになります。'}
            {mode === 'confirm' && 'メールに届いた 6 桁の確認コードを入力してください。'}
          </p>

          {banner && (
            <div className={`${styles.banner} ${styles[banner.kind]}`} role={banner.kind === 'error' ? 'alert' : 'status'}>
              {banner.kind === 'success' ? <CheckIcon size={16} /> : banner.kind === 'error' ? <AlertIcon size={16} /> : <InfoIcon size={16} />}
              <span>{banner.text}</span>
            </div>
          )}

          {mode === 'login' && (
            <form className={styles.form} onSubmit={handleLogin} noValidate>
              <TextField
                label="メールアドレス"
                type="email"
                autoComplete="username"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                error={errors.email}
                autoFocus
              />
              <PasswordField
                label="パスワード"
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                error={errors.password}
              />
              <Button type="submit" size="lg" block loading={busy}>
                ログイン
              </Button>
              {loginFailed && (
                <p className={styles.helper}>
                  登録したばかりで確認が済んでいない場合は{' '}
                  <button type="button" className={styles.link} onClick={() => switchMode('confirm')}>
                    確認コードを入力
                  </button>
                  してください。
                </p>
              )}
            </form>
          )}

          {mode === 'signup' && (
            <form className={styles.form} onSubmit={handleSignup} noValidate>
              <TextField
                label="表示名"
                autoComplete="nickname"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
                error={errors.displayName}
                hint="投稿に表示される名前です。あとから変更できます。"
                autoFocus
              />
              <TextField
                label="メールアドレス"
                type="email"
                autoComplete="username"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                error={errors.email}
              />
              <PasswordField
                label="パスワード"
                autoComplete="new-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                error={errors.password}
              />
              <ul className={styles.rules} aria-label="パスワードの条件">
                {PASSWORD_RULES.map((rule) => {
                  const ok = rule.test(password);
                  return (
                    <li key={rule.label} className={ok ? styles.ruleOk : styles.rule}>
                      {ok ? <CheckIcon size={14} /> : <DotIcon size={14} />}
                      {rule.label}
                      <span className="visually-hidden">{ok ? '（満たしている）' : '（未達）'}</span>
                    </li>
                  );
                })}
              </ul>
              <Button type="submit" size="lg" block loading={busy}>
                登録して確認コードを受け取る
              </Button>
              <p className={styles.helper}>
                確認コードがすでに届いている場合は{' '}
                <button type="button" className={styles.link} onClick={() => switchMode('confirm')}>
                  こちら
                </button>
              </p>
            </form>
          )}

          {mode === 'confirm' && (
            <form className={styles.form} onSubmit={handleConfirm} noValidate>
              <TextField
                label="メールアドレス"
                type="email"
                autoComplete="username"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                error={errors.email}
                readOnly={!!pendingPassword}
              />
              <TextField
                label="確認コード"
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={6}
                placeholder="123456"
                className={styles.codeField}
                value={code}
                onChange={(e) => setCode(e.target.value.replace(/\D/g, ''))}
                error={errors.code}
                autoFocus
              />
              <Button type="submit" size="lg" block loading={busy}>
                {pendingPassword ? '確認してはじめる' : '確認する'}
              </Button>
            </form>
          )}
        </div>
      </main>
    </div>
  );
}
