import { useEffect, useState } from 'react'
import type { ReactNode } from 'react'
import {
  BiHistory,
  BiHomeAlt,
  BiInfoCircle,
  BiListUl,
  BiLogOut,
  BiMenu,
  BiTimeFive,
  BiUser,
  BiX,
} from 'react-icons/bi'
import { formatLiveClock } from '../../utils/format'
import { formatTimezoneLabel } from '../../utils/timezone'
import { Badge, Button, ConfirmDialog, ProfileChip } from '../ui'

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
    icon: <BiHomeAlt className="h-4 w-4 shrink-0" aria-hidden="true" />,
    match: (p) => p === '/',
  },
  {
    path: '/riwayat',
    label: 'Riwayat',
    icon: <BiHistory className="h-4 w-4 shrink-0" aria-hidden="true" />,
    match: (p) => p === '/riwayat' || p.startsWith('/riwayat/'),
  },
  {
    path: '/mutasi',
    label: 'Mutasi',
    icon: <BiListUl className="h-4 w-4 shrink-0" aria-hidden="true" />,
    match: (p) => p === '/mutasi' || p.startsWith('/mutasi/'),
  },
  {
    path: '/profil',
    label: 'Profil',
    icon: <BiUser className="h-4 w-4 shrink-0" aria-hidden="true" />,
    match: (p) => p === '/profil',
  },
  {
    path: '/tentang',
    label: 'Tentang',
    icon: <BiInfoCircle className="h-4 w-4 shrink-0" aria-hidden="true" />,
    match: (p) => p === '/tentang',
  },
]

export function AppShell({
  userName,
  avatarUrl,
  activeTimezone,
  currentPath,
  onNavigate,
  onLogout,
  children,
}: AppShellProps) {
  const [menuOpen, setMenuOpen] = useState(false)
  const [logoutConfirmOpen, setLogoutConfirmOpen] = useState(false)
  const [scrolled, setScrolled] = useState(false)
  const [now, setNow] = useState(() => new Date())
  const tzShort = formatTimezoneLabel(activeTimezone)
  const liveClock = formatLiveClock(now, activeTimezone)

  useEffect(() => {
    const timer = window.setInterval(() => {
      setNow(new Date())
    }, 1000)
    return () => window.clearInterval(timer)
  }, [])

  useEffect(() => {
    const onScroll = () => {
      setScrolled(window.scrollY > 12)
    }
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [])

  useEffect(() => {
    if (!menuOpen) return
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setMenuOpen(false)
      }
    }
    window.addEventListener('keydown', handleKeyDown)
    return () => {
      document.body.style.overflow = previousOverflow
      window.removeEventListener('keydown', handleKeyDown)
    }
  }, [menuOpen])

  const handleNavigate = (path: string) => {
    setMenuOpen(false)
    onNavigate(path)
  }

  return (
    <div className="min-h-dvh text-ink">
      <div
        className={[
          'sticky top-0 z-30 transition-all duration-300 ease-out motion-reduce:transition-none',
          scrolled ? 'px-3 pt-2 sm:px-5' : 'px-0 pt-0',
        ].join(' ')}
      >
        <header
          className={[
            'mx-auto border-white/90 bg-white/90 backdrop-blur-md transition-all duration-300 ease-out motion-reduce:transition-none',
            scrolled
              ? 'max-w-5xl rounded-[22px] border shadow-[0_14px_30px_-10px_rgba(14,116,144,0.28)]'
              : 'w-full border-b shadow-[0_8px_24px_-12px_rgba(14,116,144,0.16)]',
          ].join(' ')}
        >
          <div
            className={[
              'mx-auto flex max-w-5xl items-center justify-between gap-2.5 transition-all duration-300 ease-out motion-reduce:transition-none',
              scrolled ? 'px-3.5 py-2 sm:px-5' : 'px-4 py-2.5 sm:px-6 sm:py-3',
            ].join(' ')}
          >
            <button
              type="button"
              onClick={() => handleNavigate('/')}
              className="inline-flex min-h-11 shrink-0 items-center gap-2.5 rounded-2xl pr-2 text-left transition-opacity hover:opacity-90"
            >
              <img
                src="/logo-gofinance.png"
                alt="Logo GoFinance"
                width={38}
                height={38}
                className="h-9 w-9 shrink-0 rounded-xl object-contain sm:h-10 sm:w-10"
              />
              <span className="text-base font-extrabold tracking-tight text-ink sm:text-lg">
                GoFinance
              </span>
            </button>

            <div className="flex items-center gap-2 sm:gap-2.5">
              <Badge
                variant="info"
                size="sm"
                icon={<BiTimeFive className="h-3.5 w-3.5" />}
                className="shrink-0 whitespace-nowrap tabular-nums"
              >
                {liveClock} {tzShort}
              </Badge>

              <div className="hidden max-w-[220px] sm:block">
                <ProfileChip
                  name={userName}
                  avatarUrl={avatarUrl}
                  size="sm"
                  variant="soft"
                  onClick={() => handleNavigate('/profil')}
                />
              </div>

              <button
                type="button"
                onClick={() => setMenuOpen(true)}
                aria-label="Buka menu navigasi"
                aria-expanded={menuOpen}
                aria-controls="main-nav-drawer"
                className="clay-btn-outline inline-flex min-h-11 min-w-11 items-center justify-center rounded-2xl text-ink"
              >
                <BiMenu className="h-5 w-5" aria-hidden="true" />
              </button>
            </div>
          </div>
        </header>
      </div>

      <div
        aria-hidden={!menuOpen}
        inert={!menuOpen}
        className={[
          'fixed inset-0 z-40',
          menuOpen ? 'pointer-events-auto' : 'pointer-events-none',
        ].join(' ')}
      >
        <button
          type="button"
          tabIndex={menuOpen ? 0 : -1}
          aria-label="Tutup menu navigasi"
          onClick={() => setMenuOpen(false)}
          className={[
            'fixed inset-0 bg-[#082f49]/40 transition-opacity duration-300 ease-out motion-reduce:transition-none',
            menuOpen ? 'opacity-100' : 'opacity-0',
          ].join(' ')}
        />

        <aside
          id="main-nav-drawer"
          aria-label="Menu navigasi utama"
          className={[
            'fixed inset-y-0 right-0 z-50 flex w-72 max-w-[82vw] flex-col border-l border-white/90 bg-gradient-to-b from-white via-[#f7fdfd] to-[#ebf9f5] p-4 shadow-[-12px_0_36px_-10px_rgba(8,47,73,0.32)] transition-transform duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none',
            menuOpen ? 'translate-x-0' : 'translate-x-full',
          ].join(' ')}
        >
          <div className="flex items-center justify-between gap-2 pb-3.5">
            <div className="inline-flex items-center gap-2.5">
              <img
                src="/logo-gofinance.png"
                alt=""
                width={36}
                height={36}
                className="h-9 w-9 shrink-0 rounded-xl object-contain"
              />
              <span className="text-base font-extrabold tracking-tight text-ink">GoFinance</span>
            </div>

            <button
              type="button"
              tabIndex={menuOpen ? 0 : -1}
              onClick={() => setMenuOpen(false)}
              aria-label="Tutup menu navigasi"
              className="clay-btn-outline inline-flex min-h-11 min-w-11 items-center justify-center rounded-2xl text-ink"
            >
              <BiX className="h-5 w-5" aria-hidden="true" />
            </button>
          </div>

          <div className="border-t border-border-subtle py-3.5">
            <ProfileChip
              name={userName}
              avatarUrl={avatarUrl}
              size="sm"
              variant="soft"
              onClick={() => handleNavigate('/profil')}
              className="w-full"
            />
          </div>

          <nav
            aria-label="Daftar halaman"
            className="flex-1 space-y-1.5 overflow-y-auto border-t border-border-subtle py-3.5"
          >
            {NAV_ITEMS.map((item) => {
              const isActive = item.match(currentPath)
              return (
                <button
                  key={item.path}
                  type="button"
                  tabIndex={menuOpen ? 0 : -1}
                  onClick={() => handleNavigate(item.path)}
                  aria-current={isActive ? 'page' : undefined}
                  className={[
                    'flex min-h-11 w-full items-center gap-2.5 rounded-xl px-3.5 py-2 text-left text-sm font-bold transition-all duration-150',
                    isActive ? 'clay-btn-primary' : 'clay-btn-ghost',
                  ].join(' ')}
                >
                  {item.icon}
                  <span>{item.label}</span>
                </button>
              )
            })}
          </nav>

          <div className="mt-auto border-t border-border-subtle pt-3.5">
            <Button
              variant="outline"
              size="sm"
              fullWidth
              tabIndex={menuOpen ? 0 : -1}
              leftIcon={<BiLogOut className="h-4 w-4" />}
              onClick={() => {
                setMenuOpen(false)
                setLogoutConfirmOpen(true)
              }}
            >
              Keluar
            </Button>
          </div>
        </aside>
      </div>

      <main className="mx-auto w-full max-w-5xl px-4 pt-5 pb-10 sm:px-6 md:pt-6">
        <div key={currentPath} className="clay-page-enter">
          {children}
        </div>
      </main>

      <ConfirmDialog
        open={logoutConfirmOpen}
        onClose={() => setLogoutConfirmOpen(false)}
        onConfirm={() => {
          setLogoutConfirmOpen(false)
          onLogout()
        }}
        title="Keluar dari GoFinance?"
        message="Kamu perlu masuk kembali dengan email dan password untuk mengakses Saldo Utama, Jatah Harian, dan Tabungan."
        confirmLabel="Ya, Keluar"
        cancelLabel="Batal"
        variant="danger"
        size="sm"
      />
    </div>
  )
}
