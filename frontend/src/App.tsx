import { BrowserRouter, Route, Routes } from 'react-router-dom'
import { BiCalendar, BiCheckShield, BiWallet } from 'react-icons/bi'

function SetupPreviewPage() {
  return (
    <main className="min-h-dvh bg-canvas px-4 py-8 text-ink sm:px-6">
      <div className="mx-auto max-w-2xl space-y-6">
        <header className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-wide text-brand">
            GoFinance Frontend Setup
          </p>
          <h1 className="text-2xl font-bold text-ink">
            Fondasi Vite, Tailwind CSS, Router, dan Boxicons Aktif
          </h1>
          <p className="text-sm text-ink-secondary">
            Konfigurasi Phase F01 siap melanjutkan ke definisi tipe data, API client, dan katalog UI Primitives.
          </p>
        </header>

        <section className="grid gap-4 sm:grid-cols-2">
          <div className="rounded-xl border border-border-subtle bg-surface p-5">
            <div className="flex items-center gap-2 text-brand">
              <BiWallet className="h-5 w-5" aria-hidden="true" />
              <h2 className="text-base font-semibold text-ink">Saldo Utama</h2>
            </div>
            <p className="mt-2 text-sm text-ink-secondary">
              Token visual operasional menggunakan aksen Navy (#1E3A5F) di permukaan putih bersih.
            </p>
          </div>

          <div className="rounded-xl border border-savings/25 bg-savings-soft p-5">
            <div className="flex items-center gap-2 text-savings-text">
              <BiCheckShield className="h-5 w-5" aria-hidden="true" />
              <h2 className="text-base font-semibold text-savings-text">Tabungan Terkunci</h2>
            </div>
            <p className="mt-2 text-sm text-savings-text">
              Token visual brankas menggunakan palet Forest Emerald terpisah dari Saldo Utama.
            </p>
          </div>
        </section>

        <footer className="flex items-center gap-2 text-xs text-ink-secondary">
          <BiCalendar className="h-4 w-4 text-brand" aria-hidden="true" />
          <span>Router dan ikon react-icons/bi terverifikasi siap pakai.</span>
        </footer>
      </div>
    </main>
  )
}

export function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="*" element={<SetupPreviewPage />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App
