import { AuthProvider, useAuth } from './auth/AuthContext';
import { ToastProvider } from './components/Toast';
import { AuthPage } from './pages/AuthPage';
import { TimelinePage } from './pages/TimelinePage';

// ログインしていればタイムライン、していなければログイン画面
function Screen() {
  const { session } = useAuth();
  return session ? <TimelinePage key={session.expiresAt} session={session} /> : <AuthPage />;
}

export function App() {
  return (
    <ToastProvider>
      <AuthProvider>
        <Screen />
      </AuthProvider>
    </ToastProvider>
  );
}
