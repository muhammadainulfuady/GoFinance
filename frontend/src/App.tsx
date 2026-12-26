import type { ReactNode } from 'react'
import { BrowserRouter, Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom'
import { resolveAssetUrl } from './api/client'
import { AppShell } from './components/layout/AppShell'
import { ProtectedRoute, PublicOnlyRoute } from './components/layout/ProtectedRoute'
import { AuthProvider } from './context/AuthContext'
import { useAuth } from './hooks/useAuth'
import { AboutPage } from './pages/AboutPage'
import { DashboardPage } from './pages/DashboardPage'
import { DesignSystemPage } from './pages/DesignSystemPage'
import { HistoryDetailPage } from './pages/HistoryDetailPage'
import { HistoryPage } from './pages/HistoryPage'
import { LoginPage } from './pages/LoginPage'
import { MutationDetailPage } from './pages/MutationDetailPage'
import { MutationsPage } from './pages/MutationsPage'
import { ProfilePage } from './pages/ProfilePage'
import { RegisterPage } from './pages/RegisterPage'
import { getClientTimezone } from './utils/timezone'

function AuthenticatedShellLayout({ children }: { children: ReactNode }) {
  const { user, logout } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()

  return (
    <AppShell
      userName={user?.name ?? 'Pengguna'}
      userEmail={user?.email}
      avatarUrl={resolveAssetUrl(user?.avatar_url)}
      activeTimezone={user?.timezone || getClientTimezone()}
      currentPath={location.pathname}
      onNavigate={(path) => navigate(path)}
      onLogout={logout}
    >
      {children}
    </AppShell>
  )
}

export function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <Routes>
          <Route path="/design-system" element={<DesignSystemPage />} />
          <Route
            path="/login"
            element={
              <PublicOnlyRoute>
                <LoginPage />
              </PublicOnlyRoute>
            }
          />
          <Route
            path="/register"
            element={
              <PublicOnlyRoute>
                <RegisterPage />
              </PublicOnlyRoute>
            }
          />
          <Route
            path="/"
            element={
              <ProtectedRoute>
                <AuthenticatedShellLayout>
                  <DashboardPage />
                </AuthenticatedShellLayout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/riwayat"
            element={
              <ProtectedRoute>
                <AuthenticatedShellLayout>
                  <HistoryPage />
                </AuthenticatedShellLayout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/riwayat/:date"
            element={
              <ProtectedRoute>
                <AuthenticatedShellLayout>
                  <HistoryDetailPage />
                </AuthenticatedShellLayout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/mutasi"
            element={
              <ProtectedRoute>
                <AuthenticatedShellLayout>
                  <MutationsPage />
                </AuthenticatedShellLayout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/mutasi/:kind/:id"
            element={
              <ProtectedRoute>
                <AuthenticatedShellLayout>
                  <MutationDetailPage />
                </AuthenticatedShellLayout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/profil"
            element={
              <ProtectedRoute>
                <AuthenticatedShellLayout>
                  <ProfilePage />
                </AuthenticatedShellLayout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/tentang"
            element={
              <ProtectedRoute>
                <AuthenticatedShellLayout>
                  <AboutPage />
                </AuthenticatedShellLayout>
              </ProtectedRoute>
            }
          />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </AuthProvider>
    </BrowserRouter>
  )
}

export default App
