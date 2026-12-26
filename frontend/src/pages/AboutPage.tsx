import {
  BiCheckShield,
  BiCodeAlt,
  BiCoinStack,
  BiErrorCircle,
  BiLinkExternal,
  BiMap,
  BiTimeFive,
  BiWallet,
} from 'react-icons/bi'
import { Avatar, Badge, Card } from '../components/ui'

const GITHUB_PROFILE_URL = 'https://github.com/muhammadainulfuady'
const GITHUB_REPO_URL = 'https://github.com/muhammadainulfuady/GoFinance'

const TECH_STACK = [
  'Golang (net/http)',
  'MySQL',
  'JWT Auth',
  'React + TypeScript',
  'Tailwind CSS',
] as const

export function AboutPage() {
  return (
    <div className="space-y-5">
      <header className="space-y-1">
        <h1 className="text-2xl font-extrabold tracking-tight text-ink sm:text-3xl">
          Tentang GoFinance
        </h1>
        <p className="text-xs font-medium text-ink-secondary sm:text-sm">
          Kenali pembuat, latar belakang masalah, dan solusi disiplin keuangan di balik GoFinance.
        </p>
      </header>

      <Card variant="elevated" size="sm" className="space-y-4">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-3.5">
            <Avatar name="Muhammad Ainul Fuady" size="lg" variant="brand" />
            <div className="min-w-0 space-y-1">
              <div className="flex flex-wrap items-center gap-2">
                <h2 className="text-base font-extrabold text-ink sm:text-lg">
                  Muhammad Ainul Fuady
                </h2>
                <Badge variant="info" size="sm">
                  Backend Developer
                </Badge>
              </div>
              <p className="flex items-center gap-1.5 text-xs font-semibold text-ink-secondary">
                <BiMap className="h-4 w-4 shrink-0 text-brand" aria-hidden="true" />
                <span>Gresik, Indonesia</span>
              </p>
            </div>
          </div>

          <div className="flex flex-wrap gap-2">
            <a
              href={GITHUB_PROFILE_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="clay-btn-primary inline-flex min-h-9 items-center justify-center gap-1.5 rounded-xl px-3.5 py-1.5 text-xs font-bold transition-all duration-150 motion-reduce:transform-none"
            >
              <span>GitHub</span>
              <BiLinkExternal className="h-4 w-4 shrink-0" aria-hidden="true" />
            </a>

            <a
              href={GITHUB_REPO_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="clay-btn-outline inline-flex min-h-9 items-center justify-center gap-1.5 rounded-xl px-3.5 py-1.5 text-xs font-bold transition-all duration-150 motion-reduce:transform-none"
            >
              <BiCodeAlt className="h-4 w-4 shrink-0 text-brand" aria-hidden="true" />
              <span>Repositori</span>
            </a>
          </div>
        </div>
      </Card>

      <div className="grid gap-4 lg:grid-cols-[minmax(0,0.92fr)_minmax(0,1.08fr)] lg:items-start">
        <Card variant="default" size="sm" className="space-y-3">
          <div className="flex items-center gap-2.5">
            <span className="clay-btn-danger pointer-events-none inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-white">
              <BiErrorCircle className="h-4 w-4" aria-hidden="true" />
            </span>
            <h2 className="text-base font-extrabold text-ink">Kenapa GoFinance Dibangun?</h2>
          </div>

          <p className="text-justify text-sm leading-relaxed hyphens-auto text-ink-secondary">
            Dalam keseharian, pengeluaran kecil dan jajan impulsif sering terasa sepele sampai
            akhirnya saldo bulanan habis lebih cepat dari rencana. Di sisi lain, saat uang tabungan
            masih tercampur di satu rekening atau catatan yang sama dengan uang operasional, dana
            tabungan sangat mudah ikut terpakai kembali.
          </p>
          <p className="text-justify text-sm leading-relaxed hyphens-auto text-ink-secondary">
            GoFinance dibangun untuk menjawab masalah tersebut dengan sistem amplop harian yang
            tegas, sederhana dipakai setiap hari, dan menjaga perhitungan saldo secara konsisten di
            sisi backend.
          </p>
        </Card>

        <Card variant="savings" size="sm" className="space-y-3.5">
          <div className="flex items-center gap-2.5">
            <span className="clay-btn-savings pointer-events-none inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-white">
              <BiCheckShield className="h-4 w-4" aria-hidden="true" />
            </span>
            <h2 className="text-base font-extrabold text-savings-text">Solusi yang Dibuat</h2>
          </div>

          <ul className="space-y-2.5">
            <li className="clay-card flex items-start gap-3 rounded-2xl p-3">
              <span className="clay-emblem mt-0.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl text-white">
                <BiWallet className="h-4 w-4" aria-hidden="true" />
              </span>
              <div className="min-w-0 space-y-0.5">
                <p className="text-sm font-extrabold text-ink">Pemisahan 3 Kantong Dana</p>
                <p className="text-justify text-xs leading-relaxed hyphens-auto text-ink-secondary">
                  Saldo Utama, Jatah Harian, dan Tabungan berdiri terpisah sepenuhnya. Tabungan
                  terlindungi tanpa tombol tarik manual agar tidak tercampur uang jajan.
                </p>
              </div>
            </li>

            <li className="clay-card flex items-start gap-3 rounded-2xl p-3">
              <span className="clay-btn-savings pointer-events-none mt-0.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl text-white">
                <BiCoinStack className="h-4 w-4" aria-hidden="true" />
              </span>
              <div className="min-w-0 space-y-0.5">
                <p className="text-sm font-extrabold text-ink">Jatah 1x Sehari &amp; Anti-Minus</p>
                <p className="text-justify text-xs leading-relaxed hyphens-auto text-ink-secondary">
                  Ambil jatah harian 1 kali untuk membuka sesi hari. Transaksi yang melebihi sisa
                  jatah otomatis ditolak agar pengeluaran tetap terkendali sesuai batas.
                </p>
              </div>
            </li>

            <li className="clay-card flex items-start gap-3 rounded-2xl p-3">
              <span className="clay-btn-secondary pointer-events-none mt-0.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl text-brand">
                <BiTimeFive className="h-4 w-4" aria-hidden="true" />
              </span>
              <div className="min-w-0 space-y-0.5">
                <p className="text-sm font-extrabold text-ink">Auto-Sweep Sisa ke Tabungan 00:00</p>
                <p className="text-justify text-xs leading-relaxed hyphens-auto text-ink-secondary">
                  Sisa jatah harian langsung masuk ke Tabungan saat kamu menekan Selesai Hari Ini,
                  atau otomatis pukul 00:00 sesuai zona waktu perangkat, lalu hari terkunci sampai
                  pergantian hari berikutnya.
                </p>
              </div>
            </li>
          </ul>
        </Card>
      </div>

      <Card variant="default" size="sm" className="space-y-4">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
          <div className="clay-inset flex shrink-0 items-center justify-center self-start rounded-2xl p-3 sm:self-center">
            <img
              src="/logo-gofinance.png"
              alt="Logo resmi GoFinance berbentuk tiga lapisan kantong dana"
              width={88}
              height={88}
              className="h-22 w-22 object-contain"
            />
          </div>

          <div className="min-w-0 flex-1 space-y-2">
            <h2 className="text-base font-extrabold text-ink">Makna &amp; Filosofi Logo</h2>
            <p className="text-justify text-xs leading-relaxed hyphens-auto text-ink-secondary sm:text-sm">
              Logo GoFinance berbentuk tiga lapisan kartu yang tersusun rapi sebagai simbol
              kedisiplinan memisahkan keuangan harian. Setiap warna dan bentuknya mewakili satu
              kantong dengan peran berbeda agar dana operasional dan tabungan tidak pernah
              bercampur.
            </p>
          </div>
        </div>

        <div className="grid gap-3 md:grid-cols-3">
          <div className="clay-inset space-y-1 rounded-2xl p-3">
            <div className="flex items-center gap-2">
              <span
                className="inline-block h-3 w-3 shrink-0 rounded-full bg-gradient-to-br from-[#38bdf8] to-[#0284c7]"
                aria-hidden="true"
              />
              <p className="text-xs font-extrabold text-ink">Lapisan Biru Samudra (Atas)</p>
            </div>
            <p className="text-justify text-xs leading-relaxed hyphens-auto text-ink-secondary">
              Melambangkan Saldo Utama sebagai sumber dana induk yang tenang, stabil, dan terencana
              untuk menopang kebutuhan harian.
            </p>
          </div>

          <div className="clay-inset space-y-1 rounded-2xl p-3">
            <div className="flex items-center gap-2">
              <span
                className="inline-block h-3 w-3 shrink-0 rounded-full bg-gradient-to-br from-[#14b8a6] to-[#0e7490]"
                aria-hidden="true"
              />
              <p className="text-xs font-extrabold text-ink">Lapisan Cyan-Teal (Tengah)</p>
            </div>
            <p className="text-justify text-xs leading-relaxed hyphens-auto text-ink-secondary">
              Mewakili Jatah Harian sebagai amplop operasional yang terukur dan menjadi batas tegas
              agar pengeluaran tetap terkendali setiap hari.
            </p>
          </div>

          <div className="clay-inset space-y-1 rounded-2xl p-3">
            <div className="flex items-center gap-2">
              <span
                className="inline-block h-3 w-3 shrink-0 rounded-full bg-gradient-to-br from-[#10b981] to-[#047857]"
                aria-hidden="true"
              />
              <p className="text-xs font-extrabold text-ink">
                Lapisan Hijau Emerald &amp; Pengunci (Depan)
              </p>
            </div>
            <p className="text-justify text-xs leading-relaxed hyphens-auto text-ink-secondary">
              Melambangkan Tabungan yang bertumbuh dan dijaga dengan pengunci putih di bagian depan,
              menegaskan bahwa dana tabungan terlindungi dan terpisah dari uang jajan.
            </p>
          </div>
        </div>
      </Card>

      <Card variant="inset" size="sm" className="space-y-2.5">
        <p className="text-xs font-extrabold uppercase tracking-wider text-ink-secondary">
          Dibangun Dengan
        </p>
        <div className="flex flex-wrap gap-2">
          {TECH_STACK.map((tech) => (
            <Badge key={tech} variant="neutral" size="sm">
              {tech}
            </Badge>
          ))}
        </div>
      </Card>
    </div>
  )
}
