import type { ReactNode } from 'react'
import { BrowserRouter, Link, Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom'
import { resolveAssetUrl } from './api/client'
import { AppShell } from './components/layout/AppShell'
import { ProtectedRoute, PublicOnlyRoute } from './components/layout/ProtectedRoute'
import { Card } from './components/ui'
import { AuthProvider } from './context/AuthContext'
import { useAuth } from './hooks/useAuth'
import { DesignSystemPage } from './pages/DesignSystemPage'
import { LoginPage } from './pages/LoginPage'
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

function AuthenticatedPlaceholderPage({ title }: { title: string }) {
  const { user } = useAuth()

  return (
    <AuthenticatedShellLayout>
      <Card variant="default" size="lg" className="space-y-3">
        <h1 className="text-xl font-extrabold text-ink">{title}</h1>
        <p className="text-sm text-ink-secondary">
          Layout AppShell SemiMobile sudah aktif untuk <strong>{user?.name}</strong> ({user?.email}).
          Konten lengkap halaman ini akan dibangun pada fase berikutnya (F08 sampai F13).
        </p>
        <div className="pt-1">
          <Link
            to="/design-system"
            className="clay-btn-secondary inline-flex min-h-11 items-center rounded-2xl px-4 py-2 text-sm font-bold text-ink"
          >
            Buka Katalog /design-system
          </Link>
        </div>
      </Card>
    </AuthenticatedShellLayout>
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
                <AuthenticatedPlaceholderPage title="Beranda Hari Ini (Coming soon - Phase F08-F11)" />
              </ProtectedRoute>
            }
          />
          <Route
            path="/riwayat"
            element={
              <ProtectedRoute>
                <AuthenticatedPlaceholderPage title="Riwayat Harian (Coming soon - Phase F12)" />
              </ProtectedRoute>
            }
          />
          <Route
            path="/riwayat/:date"
            element={
              <ProtectedRoute>
                <AuthenticatedPlaceholderPage title="Detail Riwayat (Coming soon - Phase F12)" />
              </ProtectedRoute>
            }
          />
          <Route
            path="/profil"
            element={
              <ProtectedRoute>
                <AuthenticatedPlaceholderPage title="Pengaturan Profil (Coming soon - Phase F13)" />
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
