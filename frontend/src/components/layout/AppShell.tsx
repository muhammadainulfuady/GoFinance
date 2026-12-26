import type { ReactNode } from 'react'
import { BiHistory, BiHomeAlt, BiLogOut, BiTimeFive, BiUser, BiWallet } from 'react-icons/bi'
import { formatTimezoneLabel } from '../../utils/timezone'
import { Avatar, Badge, Button, ProfileChip } from '../ui'

export interface AppShellProps {
  userName: string
  userEmail?: string
  avatarUrl?: string | null
  activeTimezone: string
  currentPath: string
  onNavigate: (path: string) => void
  onLogout: () => void
  children: ReactNode
}

interface NavItem {
  path: string
  label: string
  icon: ReactNode
  match: (currentPath: string) => boolean
}

const NAV_ITEMS: NavItem[] = [
  {
    path: '/',
    label: 'Hari Ini',
    icon: <BiHomeAlt className="h-5 w-5" aria-hidden="true" />,
    match: (p) => p === '/',
  },
  {
    path: '/riwayat',
    label: 'Riwayat',
    icon: <BiHistory className="h-5 w-5" aria-hidden="true" />,
    match: (p) => p === '/riwayat' || p.startsWith('/riwayat/'),
  },
  {
    path: '/profil',
    label: 'Profil',
    icon: <BiUser className="h-5 w-5" aria-hidden="true" />,
    match: (p) => p === '/profil',
  },
]

export function AppShell({
  userName,
  userEmail,
  avatarUrl,
  activeTimezone,
  currentPath,
  onNavigate,
  onLogout,
  children,
}: AppShellProps) {
  const tzShort = formatTimezoneLabel(activeTimezone)

  return (
    <div className="min-h-dvh text-ink">
      <header className="sticky top-0 z-30 border-b border-white/85 bg-white/85 shadow-[0_8px_24px_-12px_rgba(14,116,144,0.18)] backdrop-blur-md">
        <div className="mx-auto flex max-w-5xl items-center justify-between gap-3 px-4 py-3 sm:px-6">
          <button
            type="button"
            onClick={() => onNavigate('/')}
            className="inline-flex min-h-11 items-center gap-2.5 rounded-2xl pr-2 text-left transition-opacity hover:opacity-90"
          >
            <span className="clay-emblem inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl text-white">
              <BiWallet className="h-5 w-5" aria-hidden="true" />
            </span>
            <span className="min-w-0">
              <span className="block text-base font-extrabold tracking-tight text-ink sm:text-lg">
                GoFinance
              </span>
              <span className="block text-[11px] font-medium text-ink-secondary sm:hidden">
                {userName}
              </span>
            </span>
          </button>

          <nav aria-label="Navigasi utama" className="hidden items-center gap-2 md:flex">
            {NAV_ITEMS.map((item) => {
              const isActive = item.match(currentPath)
              return (
                <button
                  key={item.path}
                  type="button"
                  onClick={() => onNavigate(item.path)}
                  aria-current={isActive ? 'page' : undefined}
                  className={[
                    'inline-flex min-h-11 items-center gap-2 rounded-2xl px-4 py-2 text-sm font-bold transition-all duration-150 motion-reduce:transform-none',
                    isActive ? 'clay-btn-primary' : 'clay-btn-ghost',
                  ].join(' ')}
                >
                  {item.icon}
                  <span>{item.label}</span>
                </button>
              )
            })}
          </nav>

          <div className="flex items-center gap-2 sm:gap-2.5">
            <Badge variant="info" size="sm" icon={<BiTimeFive className="h-3.5 w-3.5" />}>
              {tzShort}
            </Badge>

            <div className="hidden lg:block">
              <ProfileChip
                name={userName}
                subtitle={userEmail}
                avatarUrl={avatarUrl}
                size="sm"
                variant="soft"
                onClick={() => onNavigate('/profil')}
              />
            </div>

            <button
              type="button"
              onClick={() => onNavigate('/profil')}
              aria-label={`Buka profil ${userName}`}
              className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-2xl lg:hidden"
            >
              <Avatar name={userName} src={avatarUrl} size="sm" variant="brand" />
            </button>

            <Button
              variant="outline"
              size="sm"
              onClick={onLogout}
              aria-label="Keluar dari akun"
              className="min-h-11 min-w-11 px-3"
              leftIcon={<BiLogOut className="h-4 w-4" />}
            >
              <span className="hidden sm:inline">Keluar</span>
            </Button>
          </div>
        </div>
      </header>

      <main className="mx-auto w-full max-w-5xl px-4 pt-5 pb-28 sm:px-6 md:pt-6 md:pb-10">
        {children}
      </main>

      <nav
        aria-label="Navigasi bawah mobile"
        className="fixed inset-x-0 bottom-0 z-30 border-t border-white/90 bg-[#f7fdfd] px-3 pt-2 pb-[calc(0.5rem+env(safe-area-inset-bottom))] shadow-[0_-10px_28px_-12px_rgba(14,116,144,0.22)] md:hidden"
      >
        <div className="mx-auto grid max-w-md grid-cols-3 gap-2">
          {NAV_ITEMS.map((item) => {
            const isActive = item.match(currentPath)
            return (
              <button
                key={item.path}
                type="button"
                onClick={() => onNavigate(item.path)}
                aria-current={isActive ? 'page' : undefined}
                className={[
                  'flex min-h-12 flex-col items-center justify-center gap-0.5 rounded-2xl px-2 py-1.5 text-xs font-bold transition-all duration-150 motion-reduce:transform-none',
                  isActive ? 'clay-btn-primary' : 'clay-btn-ghost',
                ].join(' ')}
              >
                {item.icon}
                <span>{item.label}</span>
              </button>
            )
          })}
        </div>
      </nav>
    </div>
  )
}
