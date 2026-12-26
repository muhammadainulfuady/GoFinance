import { useNavigate, useParams } from 'react-router-dom'
import { BiArrowBack, BiCoinStack, BiErrorCircle, BiRefresh, BiWallet } from 'react-icons/bi'
import { Alert, Badge, Button, Card, EmptyState } from '../components/ui'
import { useAuth } from '../hooks/useAuth'
import { useMutations } from '../hooks/useMutations'
import { formatIDR, formatLocalDateTime } from '../utils/format'
import { getSavingsLedgerMeta, getWalletMutationMeta } from '../utils/mutations'
import { getClientTimezone } from '../utils/timezone'

export function MutationDetailPage() {
  const { kind, id } = useParams<{ kind: string; id: string }>()
  const navigate = useNavigate()
  const { user } = useAuth()
  const activeTimezone = user?.timezone || getClientTimezone()

  const { walletItems, savingsItems, loading, error, refresh } = useMutations()

  const isSaldo = kind === 'saldo'
  const isTabungan = kind === 'tabungan'
  const numericId = Number(id)

  const walletItem =
    isSaldo && Number.isFinite(numericId)
      ? walletItems.find((row) => row.id_wallet_mutations === numericId) ?? null
      : null
  const savingsItem =
    isTabungan && Number.isFinite(numericId)
      ? savingsItems.find((row) => row.id_savings_ledger === numericId) ?? null
      : null

  const backPath = isTabungan ? '/mutasi?tab=tabungan' : '/mutasi?tab=saldo'

  return (
    <div className="space-y-4">
      <div>
        <Button
          variant="outline"
          size="sm"
          leftIcon={<BiArrowBack className="h-4 w-4" />}
          onClick={() => navigate(backPath)}
          className="px-3.5"
        >
          Kembali ke Mutasi
        </Button>
      </div>

      {loading ? (
        <Card variant="default" size="sm" className="py-8 text-center" aria-busy="true">
          <p className="text-sm font-semibold text-ink-secondary">Memuat detail mutasi...</p>
        </Card>
      ) : error ? (
        <Alert
          variant="danger"
          size="sm"
          title="Gagal Memuat Detail Mutasi"
          message={error}
          action={
            <Button
              size="sm"
              variant="outline"
              leftIcon={<BiRefresh className="h-4 w-4" />}
              onClick={() => void refresh()}
            >
              Coba Lagi
            </Button>
          }
        />
      ) : walletItem ? (
        (() => {
          const meta = getWalletMutationMeta(walletItem.type)
          return (
            <Card variant="elevated" size="sm" className="space-y-4">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="flex items-center gap-3">
                  <span className="clay-emblem inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-xl text-white">
                    <BiWallet className="h-5 w-5" aria-hidden="true" />
                  </span>
                  <div>
                    <p className="text-xs font-extrabold uppercase tracking-wider text-brand">
                      Detail Mutasi Saldo Utama
                    </p>
                    <h1 className="text-lg font-extrabold text-ink sm:text-xl">
                      {walletItem.note || meta.label}
                    </h1>
                  </div>
                </div>

                <Badge variant={meta.badge} size="sm">
                  {meta.label}
                </Badge>
              </div>

              <div className="clay-inset rounded-2xl p-4 text-center">
                <p className="text-xs font-semibold text-ink-secondary">Nominal Mutasi</p>
                <p
                  className={[
                    'mt-1 text-2xl font-extrabold tabular-nums sm:text-3xl',
                    meta.isPositive ? 'text-savings-text' : 'text-danger-text',
                  ].join(' ')}
                >
                  {meta.isPositive ? '+' : '-'}
                  {formatIDR(walletItem.amount)}
                </p>
              </div>

              <dl className="grid gap-3 sm:grid-cols-3">
                <div className="clay-card rounded-2xl p-3">
                  <dt className="text-xs font-semibold text-ink-secondary">Saldo Setelah Mutasi</dt>
                  <dd className="mt-1 text-sm font-extrabold text-ink tabular-nums">
                    {formatIDR(walletItem.balance_after)}
                  </dd>
                </div>
                <div className="clay-card rounded-2xl p-3">
                  <dt className="text-xs font-semibold text-ink-secondary">Waktu Transaksi</dt>
                  <dd className="mt-1 text-sm font-bold text-ink tabular-nums">
                    {formatLocalDateTime(walletItem.occurred_at, activeTimezone)}
                  </dd>
                </div>
                <div className="clay-card rounded-2xl p-3">
                  <dt className="text-xs font-semibold text-ink-secondary">Kantong Dana</dt>
                  <dd className="mt-1 text-sm font-bold text-brand">Saldo Utama (Operasional)</dd>
                </div>
              </dl>

              <div className="clay-card rounded-2xl p-3">
                <p className="text-xs font-semibold text-ink-secondary">Catatan</p>
                <p className="mt-1 text-sm font-medium text-ink">
                  {walletItem.note || 'Tidak ada catatan tambahan.'}
                </p>
              </div>
            </Card>
          )
        })()
      ) : savingsItem ? (
        (() => {
          const meta = getSavingsLedgerMeta(savingsItem.source)
          const isPositive = savingsItem.amount >= 0
          return (
            <Card variant="savings" size="sm" className="space-y-4">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="flex items-center gap-3">
                  <span className="clay-btn-savings pointer-events-none inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-xl text-white">
                    <BiCoinStack className="h-5 w-5" aria-hidden="true" />
                  </span>
                  <div>
                    <p className="text-xs font-extrabold uppercase tracking-wider text-savings-text">
                      Detail Mutasi Tabungan
                    </p>
                    <h1 className="text-lg font-extrabold text-ink sm:text-xl">
                      {savingsItem.note || meta.label}
                    </h1>
                  </div>
                </div>

                <Badge variant={meta.badge} size="sm">
                  {meta.label}
                </Badge>
              </div>

              <div className="clay-inset rounded-2xl p-4 text-center">
                <p className="text-xs font-semibold text-ink-secondary">Nominal Masuk Tabungan</p>
                <p
                  className={[
                    'mt-1 text-2xl font-extrabold tabular-nums sm:text-3xl',
                    isPositive ? 'text-savings-text' : 'text-danger-text',
                  ].join(' ')}
                >
                  {isPositive ? '+' : '-'}
                  {formatIDR(Math.abs(savingsItem.amount))}
                </p>
              </div>

              <dl className="grid gap-3 sm:grid-cols-3">
                <div className="clay-card rounded-2xl p-3">
                  <dt className="text-xs font-semibold text-ink-secondary">
                    Total Tabungan Setelah Mutasi
                  </dt>
                  <dd className="mt-1 text-sm font-extrabold text-savings-text tabular-nums">
                    {formatIDR(savingsItem.balance_after)}
                  </dd>
                </div>
                <div className="clay-card rounded-2xl p-3">
                  <dt className="text-xs font-semibold text-ink-secondary">Waktu Tercatat</dt>
                  <dd className="mt-1 text-sm font-bold text-ink tabular-nums">
                    {formatLocalDateTime(savingsItem.occurred_at, activeTimezone)}
                  </dd>
                </div>
                <div className="clay-card rounded-2xl p-3">
                  <dt className="text-xs font-semibold text-ink-secondary">Kantong Dana</dt>
                  <dd className="mt-1 text-sm font-bold text-savings-text">
                    Tabungan (Terlindungi)
                  </dd>
                </div>
              </dl>

              <div className="clay-card rounded-2xl p-3">
                <p className="text-xs font-semibold text-ink-secondary">Catatan</p>
                <p className="mt-1 text-sm font-medium text-ink">
                  {savingsItem.note || 'Tidak ada catatan tambahan.'}
                </p>
              </div>
            </Card>
          )
        })()
      ) : (
        <EmptyState
          size="sm"
          icon={<BiErrorCircle className="h-5 w-5" />}
          title="Detail Mutasi Tidak Ditemukan"
          description="Data mutasi yang dicari tidak tersedia atau tidak ditemukan pada akun kamu."
          action={
            <Button size="sm" variant="primary" onClick={() => navigate('/mutasi')}>
              Lihat Daftar Mutasi
            </Button>
          }
        />
      )}
    </div>
  )
}
