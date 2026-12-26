import { useNavigate, useSearchParams } from 'react-router-dom'
import { BiCoinStack, BiListUl, BiRefresh, BiWallet } from 'react-icons/bi'
import { Alert, Button, Card, EmptyState } from '../components/ui'
import { MutationSummaryCard } from '../components/wallet/MutationSummaryCard'
import { useAuth } from '../hooks/useAuth'
import { useMutations } from '../hooks/useMutations'
import type { MutationKind } from '../hooks/useMutations'
import { formatIDR } from '../utils/format'
import { getClientTimezone } from '../utils/timezone'

export function MutationsPage() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const { user } = useAuth()
  const activeTimezone = user?.timezone || getClientTimezone()

  const activeTab: MutationKind =
    searchParams.get('tab') === 'tabungan' ? 'tabungan' : 'saldo'

  const {
    mainBalance,
    walletItems,
    savingsBalance,
    savingsItems,
    loading,
    error,
    refresh,
  } = useMutations()

  const switchTab = (tab: MutationKind) => {
    setSearchParams({ tab }, { replace: true })
  }

  return (
    <div className="space-y-4">
      <header className="space-y-1">
        <h1 className="text-2xl font-extrabold tracking-tight text-ink sm:text-3xl">Mutasi</h1>
        <p className="text-xs font-medium text-ink-secondary sm:text-sm">
          Catatan kronologis terpisah untuk Saldo Utama dan dana masuk Tabungan.
        </p>
      </header>

      <div
        role="tablist"
        aria-label="Pilih kantong mutasi"
        className="clay-inset grid max-w-md grid-cols-2 gap-1.5 rounded-2xl p-1.5"
      >
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'saldo'}
          onClick={() => switchTab('saldo')}
          className={[
            'inline-flex min-h-9 items-center justify-center gap-1.5 rounded-xl px-3 py-1.5 text-xs font-bold transition-all',
            activeTab === 'saldo' ? 'clay-btn-primary' : 'text-ink-secondary hover:text-ink',
          ].join(' ')}
        >
          <BiWallet className="h-4 w-4" aria-hidden="true" />
          <span>Saldo Utama</span>
        </button>

        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'tabungan'}
          onClick={() => switchTab('tabungan')}
          className={[
            'inline-flex min-h-9 items-center justify-center gap-1.5 rounded-xl px-3 py-1.5 text-xs font-bold transition-all',
            activeTab === 'tabungan' ? 'clay-btn-savings' : 'text-ink-secondary hover:text-ink',
          ].join(' ')}
        >
          <BiCoinStack className="h-4 w-4" aria-hidden="true" />
          <span>Tabungan</span>
        </button>
      </div>

      {activeTab === 'saldo' ? (
        <Card
          variant="elevated"
          size="sm"
          className="flex flex-wrap items-center justify-between gap-2"
        >
          <span className="text-xs font-extrabold uppercase tracking-wider text-brand">
            Saldo Utama Saat Ini
          </span>
          <span className="text-lg font-extrabold text-ink tabular-nums sm:text-xl">
            {formatIDR(mainBalance)}
          </span>
        </Card>
      ) : (
        <Card
          variant="savings"
          size="sm"
          className="flex flex-wrap items-center justify-between gap-2"
        >
          <span className="text-xs font-extrabold uppercase tracking-wider text-savings-text">
            Total Tabungan Saat Ini
          </span>
          <span className="text-lg font-extrabold text-savings-text tabular-nums sm:text-xl">
            {formatIDR(savingsBalance)}
          </span>
        </Card>
      )}

      {loading ? (
        <Card variant="default" size="sm" className="py-8 text-center" aria-busy="true">
          <p className="text-sm font-semibold text-ink-secondary">Memuat daftar mutasi...</p>
        </Card>
      ) : error ? (
        <Alert
          variant="danger"
          size="sm"
          title="Gagal Memuat Mutasi"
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
      ) : activeTab === 'saldo' ? (
        walletItems.length === 0 ? (
          <EmptyState
            size="sm"
            icon={<BiListUl className="h-5 w-5" />}
            title="Belum ada mutasi Saldo Utama"
            description="Isi Saldo Utama terlebih dahulu dari Beranda Hari Ini agar riwayat keluar-masuk dana tercatat di sini."
            action={
              <Button
                size="sm"
                variant="primary"
                leftIcon={<BiWallet className="h-4 w-4" />}
                onClick={() => navigate('/')}
              >
                Buka Hari Ini
              </Button>
            }
          />
        ) : (
          <div className="space-y-3">
            {walletItems.map((item) => (
              <MutationSummaryCard
                key={item.id_wallet_mutations}
                kind="saldo"
                item={item}
                activeTimezone={activeTimezone}
                onSelectDetail={() => navigate(`/mutasi/saldo/${item.id_wallet_mutations}`)}
              />
            ))}
          </div>
        )
      ) : savingsItems.length === 0 ? (
        <EmptyState
          size="sm"
          icon={<BiCoinStack className="h-5 w-5" />}
          title="Belum ada mutasi Tabungan"
          description="Catat Nabung Manual atau tutup sesi harian dengan sisa jatah agar pertumbuhan Tabungan tercatat di sini."
          action={
            <Button
              size="sm"
              variant="savings"
              leftIcon={<BiWallet className="h-4 w-4" />}
              onClick={() => navigate('/')}
            >
              Buka Hari Ini
            </Button>
          }
        />
      ) : (
        <div className="space-y-3">
          {savingsItems.map((item) => (
            <MutationSummaryCard
              key={item.id_savings_ledger}
              kind="tabungan"
              item={item}
              activeTimezone={activeTimezone}
              onSelectDetail={() => navigate(`/mutasi/tabungan/${item.id_savings_ledger}`)}
            />
          ))}
        </div>
      )}
    </div>
  )
}
