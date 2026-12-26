import { useNavigate, useParams } from 'react-router-dom'
import {
  BiArrowBack,
  BiCalendarX,
  BiCheckCircle,
  BiCoinStack,
  BiRefresh,
  BiTimeFive,
} from 'react-icons/bi'
import { TimelineList } from '../components/session/TimelineList'
import { Alert, Badge, Button, Card, EmptyState } from '../components/ui'
import type { BadgeVariant } from '../components/ui'
import { useHistoryDetail } from '../hooks/useHistory'
import type { SavingsSource, SessionStatus } from '../types/finance'
import { formatIDR, formatLocalDate, formatLocalTime } from '../utils/format'

function statusMeta(status: SessionStatus): { label: string; variant: BadgeVariant } {
  switch (status) {
    case 'CLOSED_MANUAL':
      return { label: 'Selesai Manual', variant: 'success' }
    case 'CLOSED_AUTO':
      return { label: 'Auto 00:00', variant: 'warning' }
    default:
      return { label: 'Berjalan (OPEN)', variant: 'info' }
  }
}

function savingsSourceMeta(source: SavingsSource): { label: string; variant: BadgeVariant } {
  switch (source) {
    case 'MANUAL_SAVING':
      return { label: 'Nabung Manual', variant: 'success' }
    case 'AUTO_SWEEP':
      return { label: 'Sisa Jatah / Auto 00:00', variant: 'info' }
    case 'SAVING_EDIT_ADJUSTMENT':
      return { label: 'Penyesuaian Edit', variant: 'warning' }
  }
}

const noop = () => {}

export function HistoryDetailPage() {
  const { date } = useParams<{ date: string }>()
  const navigate = useNavigate()
  const { detail, loading, notFound, error, refresh } = useHistoryDetail(date)

  return (
    <div className="space-y-5">
      <div>
        <Button
          variant="outline"
          size="sm"
          leftIcon={<BiArrowBack className="h-4 w-4" />}
          onClick={() => navigate('/riwayat')}
          className="px-3.5"
        >
          Kembali ke Riwayat
        </Button>
      </div>

      {loading ? (
        <Card variant="default" size="sm" className="py-8 text-center" aria-busy="true">
          <p className="text-sm font-semibold text-ink-secondary">Memuat rincian tanggal...</p>
        </Card>
      ) : notFound ? (
        <EmptyState
          size="sm"
          icon={<BiCalendarX className="h-5 w-5" />}
          title="Riwayat Tanggal Tidak Ditemukan"
          description={`Tidak ada catatan sesi harian untuk tanggal "${date ?? '-'}".`}
          action={
            <Button size="sm" variant="primary" onClick={() => navigate('/riwayat')}>
              Lihat Daftar Riwayat
            </Button>
          }
        />
      ) : error ? (
        <Alert
          variant="danger"
          size="sm"
          title="Gagal Memuat Detail Riwayat"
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
      ) : detail ? (
        <>
          <Card variant="elevated" size="sm" className="space-y-3.5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <p className="text-xs font-bold uppercase tracking-wide text-brand">
                  Detail Riwayat Harian
                </p>
                <h1 className="mt-1 text-2xl font-extrabold tracking-tight text-ink sm:text-3xl">
                  {formatLocalDate(detail.session.session_date, detail.session.timezone)}
                </h1>
                <p className="mt-0.5 text-xs text-ink-secondary">
                  Zona waktu: {detail.session.timezone}
                  {detail.session.closed_at
                    ? ` | Ditutup pukul ${formatLocalTime(detail.session.closed_at, detail.session.timezone)}`
                    : ''}
                </p>
              </div>

              <Badge
                variant={statusMeta(detail.session.status).variant}
                size="sm"
                icon={
                  detail.session.status === 'CLOSED_MANUAL' ? (
                    <BiCheckCircle className="h-4 w-4" />
                  ) : (
                    <BiTimeFive className="h-4 w-4" />
                  )
                }
              >
                {statusMeta(detail.session.status).label}
              </Badge>
            </div>

            <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
              <div className="clay-inset rounded-2xl p-3">
                <p className="text-xs font-semibold text-ink-secondary">Total Jatah</p>
                <p className="mt-1 text-base font-extrabold text-ink tabular-nums">
                  {formatIDR(detail.session.total_allowance)}
                </p>
              </div>
              <div className="clay-inset rounded-2xl p-3">
                <p className="text-xs font-semibold text-ink-secondary">Pengeluaran</p>
                <p className="mt-1 text-base font-extrabold text-danger-text tabular-nums">
                  {formatIDR(detail.session.total_expense)}
                </p>
              </div>
              <div className="clay-inset rounded-2xl p-3">
                <p className="text-xs font-semibold text-ink-secondary">Nabung Manual</p>
                <p className="mt-1 text-base font-extrabold text-savings-text tabular-nums">
                  {formatIDR(detail.session.total_manual_saving)}
                </p>
              </div>
              <div className="clay-card-savings rounded-2xl p-3">
                <p className="text-xs font-bold text-savings-text">Total Masuk Tabungan</p>
                <p className="mt-1 text-base font-extrabold text-savings-text tabular-nums">
                  {formatIDR(detail.session.total_saved_today)}
                </p>
              </div>
            </div>
          </Card>

          <div className="grid gap-5 lg:grid-cols-2 lg:items-start">
            <div className="min-w-0">
              <TimelineList
                allowanceEntries={detail.allowance_entries}
                transactions={detail.transactions}
                isSessionOpen={false}
                activeTimezone={detail.session.timezone}
                onEditAllowance={noop}
                onDeleteAllowance={noop}
                onEditTransaction={noop}
                onDeleteTransaction={noop}
              />
            </div>

            <Card variant="savings" size="sm" className="min-w-0 space-y-3.5">
              <div className="flex items-start justify-between gap-2.5">
                <div className="flex min-w-0 flex-1 items-center gap-2.5">
                  <span className="clay-btn-savings pointer-events-none inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl text-white">
                    <BiCoinStack className="h-5 w-5" aria-hidden="true" />
                  </span>
                  <div className="min-w-0">
                    <h2 className="text-base font-extrabold text-savings-text">
                      Rincian Masuk Tabungan
                    </h2>
                    <p className="text-xs text-savings-text/85">
                      Nabung Manual dan sisa jatah otomatis hari ini.
                    </p>
                  </div>
                </div>
                <Badge variant="success" size="sm" className="shrink-0 whitespace-nowrap">
                  {detail.savings_ledger.length} log
                </Badge>
              </div>

              {detail.savings_ledger.length === 0 ? (
                <p className="clay-inset rounded-2xl px-4 py-5 text-center text-xs font-medium text-ink-secondary">
                  Tidak ada mutasi dana masuk ke Tabungan pada tanggal ini.
                </p>
              ) : (
                <ul className="space-y-2.5">
                  {detail.savings_ledger.map((row) => {
                    const meta = savingsSourceMeta(row.source)
                    const isPositive = row.amount >= 0
                    return (
                      <li
                        key={row.id_savings_ledger}
                        className="clay-card flex items-center justify-between gap-3 rounded-2xl px-4 py-3"
                      >
                        <div className="min-w-0 flex-1 space-y-1">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="text-xs font-bold text-ink-secondary tabular-nums">
                              {formatLocalTime(row.occurred_at, detail.session.timezone)}
                            </span>
                            <Badge variant={meta.variant} size="sm">
                              {meta.label}
                            </Badge>
                          </div>
                          <p className="truncate text-sm font-semibold text-ink">
                            {row.note || meta.label}
                          </p>
                        </div>

                        <div className="text-right tabular-nums">
                          <p
                            className={[
                              'text-sm font-extrabold',
                              isPositive ? 'text-savings-text' : 'text-danger-text',
                            ].join(' ')}
                          >
                            {isPositive ? '+' : ''}
                            {formatIDR(row.amount)}
                          </p>
                          <p className="text-xs text-ink-secondary">
                            Saldo: {formatIDR(row.balance_after)}
                          </p>
                        </div>
                      </li>
                    )
                  })}
                </ul>
              )}
            </Card>
          </div>
        </>
      ) : null}
    </div>
  )
}
