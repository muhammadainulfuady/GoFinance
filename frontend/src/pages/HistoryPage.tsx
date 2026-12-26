import { useNavigate } from 'react-router-dom'
import { BiHistory, BiRefresh, BiWallet } from 'react-icons/bi'
import { HistorySummaryCard } from '../components/history/HistorySummaryCard'
import { Alert, Button, Card, EmptyState } from '../components/ui'
import { useHistory } from '../hooks/useHistory'

export function HistoryPage() {
  const navigate = useNavigate()
  const { items, loading, error, refresh } = useHistory()

  return (
    <div className="space-y-5">
      <header className="space-y-1">
        <h1 className="text-2xl font-extrabold tracking-tight text-ink sm:text-3xl">
          Riwayat Harian
        </h1>
        <p className="text-xs font-medium text-ink-secondary sm:text-sm">
          Ringkasan disiplin keuangan per tanggal. Pilih satu tanggal untuk melihat rincian lengkap.
        </p>
      </header>

      {loading ? (
        <Card variant="default" size="sm" className="py-8 text-center" aria-busy="true">
          <p className="text-sm font-semibold text-ink-secondary">Memuat daftar riwayat...</p>
        </Card>
      ) : error ? (
        <Alert
          variant="danger"
          size="sm"
          title="Gagal Memuat Riwayat"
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
      ) : items.length === 0 ? (
        <EmptyState
          size="sm"
          icon={<BiHistory className="h-5 w-5" />}
          title="Belum ada riwayat harian"
          description="Mulai ambil jatah harian dari Beranda Hari Ini agar catatan keuanganmu tersimpan rapi di sini."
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
          {items.map((item) => (
            <HistorySummaryCard
              key={item.id_daily_sessions}
              item={item}
              onSelectDate={(date) => navigate(`/riwayat/${date}`)}
            />
          ))}
        </div>
      )}
    </div>
  )
}
