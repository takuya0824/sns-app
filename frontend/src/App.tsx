import { BrowserRouter, Navigate, Route, Routes } from 'react-router';
import { AuthProvider, useAuth } from './auth/AuthContext';
import { ToastProvider } from './components/Toast';
import { AppLayout } from './pages/AppLayout';
import { AuthPage } from './pages/AuthPage';
import { EditProfilePage } from './pages/EditProfilePage';
import { ProfilePage } from './pages/ProfilePage';
import { TimelinePage } from './pages/TimelinePage';

// ログインしていなければ、URL を / にしてログイン画面を出す（期限切れなどでログアウトしたときも、前の画面の URL を残さない）
function Screen() {
  const { session } = useAuth();
  if (!session) {
    return (
      <Routes>
        <Route index element={<AuthPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    );
  }

  return (
    <Routes>
      {/* ログインし直すたびに作り直す */}
      <Route element={<AppLayout key={session.expiresAt} session={session} />}>
        <Route index element={<TimelinePage scope="all" />} />
        <Route path="following" element={<TimelinePage scope="following" />} />
        <Route path="profile/:userId" element={<ProfilePage />} />
        <Route path="edit-profile" element={<EditProfilePage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  );
}

export function App() {
  return (
    <BrowserRouter>
      <ToastProvider>
        <AuthProvider>
          <Screen />
        </AuthProvider>
      </ToastProvider>
    </BrowserRouter>
  );
}
