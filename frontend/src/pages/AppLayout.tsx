import { Link, NavLink, Outlet, useNavigate, useOutletContext } from 'react-router';
import { logout } from '../api/endpoints';
import type { Me } from '../api/types';
import { useAuth } from '../auth/AuthContext';
import type { Session } from '../auth/session';
import { Avatar } from '../components/Avatar';
import { IconButton } from '../components/Button';
import { DisplayNameDialog } from '../components/DisplayNameDialog';
import { HomeIcon, LogoMark, LogoutIcon, UsersIcon } from '../components/Icons';
import { useToast } from '../components/Toast';
import { useMe } from '../hooks/useMe';
import { UNNAMED_USER } from '../lib/limits';
import styles from './AppLayout.module.css';

// 各画面（Outlet）に渡すもの。useLayout() で受け取る
type LayoutContext = {
  session: Session;
  // 読み込むまでは null
  me: Me | null;
  setMe: (me: Me) => void;
};

export function useLayout() {
  return useOutletContext<LayoutContext>();
}

const NAV = [
  { to: '/', label: 'すべて', Icon: HomeIcon },
  { to: '/following', label: 'フォロー中', Icon: UsersIcon },
];

// ログインしているときの画面の枠（ヘッダーと左の列）。中身は URL ごとの画面（Outlet）
export function AppLayout({ session }: { session: Session }) {
  const { signOut } = useAuth();
  const navigate = useNavigate();
  const toast = useToast();
  const { me, setMe } = useMe();
  // 表示名が未設定（表示名の機能より前に登録したユーザー）なら、設定するまで閉じられないダイアログを出す
  const nameRequired = me !== null && me.display_name === '';
  const myName = me?.display_name || (me ? UNNAMED_USER : session.email);

  // API でセッションを取り消してから、画面をログアウトの状態にする。
  // 失敗したら Cookie が残っている可能性があるので、ログインしたままにする（Cookie は JavaScript から消せない）。
  // 次にログインした人が前の画面（/following など）から始まらないよう、URL は / に戻す
  const handleLogout = async () => {
    try {
      await logout();
      navigate('/', { replace: true });
      signOut();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'ログアウトできませんでした');
    }
  };

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <div className={styles.headerInner}>
          <Link to="/" className={styles.brand}>
            <LogoMark size={30} />
            <span>SNS App</span>
          </Link>
        </div>
      </header>

      <div className={styles.layout}>
        {/* 広い画面では左の列、狭い画面では本文の上に横に並ぶ */}
        <aside className={styles.sidebar}>
          <section className={me ? styles.profile : `${styles.profile} ${styles.loading}`} aria-label="自分">
            {/* カバー画像があれば、上の帯をその画像にする */}
            {me?.cover_url && <img className={styles.cover} src={me.cover_url} alt="" />}
            <Link
              to={me ? `/profile/${me.id}` : '/'}
              className={styles.profileLink}
              title="自分のプロフィール"
            >
              <Avatar seed={me?.id ?? session.email} label={myName} src={me?.avatar_url} size={52} ring loading={!me} />
              <div className={styles.profileText}>
                <p className={styles.profileName}>{myName}</p>
                <p className={styles.profileEmail}>{session.email}</p>
              </div>
            </Link>
            <IconButton label="ログアウト" onClick={handleLogout} className={styles.logout}>
              <LogoutIcon />
            </IconButton>
          </section>

          <nav className={styles.tabs} aria-label="表示する投稿">
            {NAV.map(({ to, label, Icon }) => (
              <NavLink key={to} to={to} end className={styles.tab}>
                <Icon size={20} />
                {label}
              </NavLink>
            ))}
          </nav>
        </aside>

        <main className={styles.main}>
          <Outlet context={{ session, me, setMe } satisfies LayoutContext} />
        </main>
      </div>

      {me && nameRequired && <DisplayNameDialog me={me} onSaved={setMe} />}
    </div>
  );
}
