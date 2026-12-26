import {
  BiCoinStack,
  BiEditAlt,
  BiReceipt,
  BiTimeFive,
  BiTrash,
  BiWallet,
} from 'react-icons/bi'
import type { AllowanceEntry, DailyTransaction } from '../../types/finance'
import { formatIDR, formatLocalTime } from '../../utils/format'
import { Badge, Card, EmptyState } from '../ui'

export interface TimelineListProps {
  allowanceEntries: AllowanceEntry[]
  transactions: DailyTransaction[]
  isSessionOpen: boolean
  activeTimezone: string
  onEditAllowance: (entry: AllowanceEntry) => void
  onDeleteAllowance: (entry: AllowanceEntry) => void
  onEditTransaction: (tx: DailyTransaction) => void
  onDeleteTransaction: (tx: DailyTransaction) => void
}

type TimelineItem =
  | {
      kind: 'ALLOWANCE'
      key: string
      occurredAt: string
      entry: AllowanceEntry
    }
  | {
      kind: 'TRANSACTION'
      key: string
      occurredAt: string
      tx: DailyTransaction
    }

export function TimelineList({
  allowanceEntries,
  transactions,
  isSessionOpen,
  activeTimezone,
  onEditAllowance,
  onDeleteAllowance,
  onEditTransaction,
  onDeleteTransaction,
}: TimelineListProps) {
  const combined: TimelineItem[] = [
    ...allowanceEntries.map((entry) => ({
      kind: 'ALLOWANCE' as const,
      key: `allow-${entry.id_allowance_entries}`,
      occurredAt: entry.occurred_at,
      entry,
    })),
    ...transactions.map((tx) => ({
      kind: 'TRANSACTION' as const,
      key: `tx-${tx.id_daily_transactions}`,
      occurredAt: tx.occurred_at,
      tx,
    })),
  ].sort((a, b) => new Date(a.occurredAt).getTime() - new Date(b.occurredAt).getTime())

  return (
    <Card variant="default" size="sm" className="space-y-3.5">
      <div className="flex items-center justify-between gap-2">
        <div>
          <h2 className="text-base font-extrabold text-ink">Timeline Aktivitas Hari Ini</h2>
          <p className="text-xs text-ink-secondary">
            Rekam jejak jatah, jajan, dan tabunganmu sepanjang hari ini.
          </p>
        </div>
        <Badge variant="neutral" size="sm" className="shrink-0 whitespace-nowrap">
          {combined.length} item
        </Badge>
      </div>

      {combined.length === 0 ? (
        <EmptyState
          size="sm"
          icon={<BiTimeFive className="h-5 w-5" />}
          title="Belum ada aktivitas hari ini"
          description="Ambil jatah harian terlebih dahulu lalu catat pengeluaran atau nabung manualmu di sini."
        />
      ) : (
        <ul className="space-y-2.5">
          {combined.map((item) => {
            if (item.kind === 'ALLOWANCE') {
              const { entry } = item
              return (
                <li
                  key={item.key}
                  className="clay-inset flex items-start justify-between gap-3 rounded-2xl p-3.5"
                >
                  <div className="flex min-w-0 flex-1 items-start gap-3.5">
                    <span className="clay-emblem inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl text-white">
                      <BiWallet className="h-5 w-5" aria-hidden="true" />
                    </span>
                    <div className="min-w-0 flex-1 space-y-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-xs font-bold text-ink-secondary tabular-nums">
                          {formatLocalTime(entry.occurred_at, activeTimezone)}
                        </span>
                        <Badge variant="info" size="sm">
                          Jatah Harian
                        </Badge>
                      </div>
                      <p className="truncate text-sm font-bold text-ink">
                        {entry.note || 'Jatah harian'}
                      </p>
                      <p className="text-sm font-extrabold text-brand tabular-nums">
                        +{formatIDR(entry.amount)}
                      </p>
                    </div>
                  </div>

                  {isSessionOpen ? (
                    <div className="flex shrink-0 items-center gap-1.5">
                      <button
                        type="button"
                        onClick={() => onEditAllowance(entry)}
                        aria-label="Sesuaikan nominal jatah"
                        className="clay-btn-outline inline-flex min-h-11 min-w-11 items-center justify-center rounded-xl text-brand"
                      >
                        <BiEditAlt className="h-5 w-5" aria-hidden="true" />
                      </button>
                      <button
                        type="button"
                        onClick={() => onDeleteAllowance(entry)}
                        aria-label="Hapus jatah harian"
                        className="clay-btn-outline inline-flex min-h-11 min-w-11 items-center justify-center rounded-xl text-danger"
                      >
                        <BiTrash className="h-5 w-5" aria-hidden="true" />
                      </button>
                    </div>
                  ) : null}
                </li>
              )
            }

            const { tx } = item
            const isSaving = tx.type === 'MANUAL_SAVING'
            return (
              <li
                key={item.key}
                className="clay-inset flex items-start justify-between gap-3 rounded-2xl p-3.5"
              >
                <div className="flex min-w-0 flex-1 items-start gap-3.5">
                  <span
                    className={[
                      'pointer-events-none inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl text-white',
                      isSaving ? 'clay-btn-savings' : 'clay-btn-danger',
                    ].join(' ')}
                  >
                    {isSaving ? (
                      <BiCoinStack className="h-5 w-5" aria-hidden="true" />
                    ) : (
                      <BiReceipt className="h-5 w-5" aria-hidden="true" />
                    )}
                  </span>
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-xs font-bold text-ink-secondary tabular-nums">
                        {formatLocalTime(tx.occurred_at, activeTimezone)}
                      </span>
                      <Badge variant={isSaving ? 'success' : 'danger'} size="sm">
                        {isSaving ? 'Nabung Manual' : 'Pengeluaran'}
                      </Badge>
                    </div>
                    <p className="truncate text-sm font-bold text-ink">
                      {tx.note || (isSaving ? 'Nabung manual' : 'Pengeluaran')}
                    </p>
                    <p
                      className={[
                        'text-sm font-extrabold tabular-nums',
                        isSaving ? 'text-savings-text' : 'text-danger-text',
                      ].join(' ')}
                    >
                      -{formatIDR(tx.amount)}
                    </p>
                  </div>
                </div>

                {isSessionOpen ? (
                  <div className="flex shrink-0 items-center gap-1.5">
                    <button
                      type="button"
                      onClick={() => onEditTransaction(tx)}
                      aria-label={`Edit ${tx.note || 'transaksi'}`}
                      className="clay-btn-outline inline-flex min-h-11 min-w-11 items-center justify-center rounded-xl text-brand"
                    >
                      <BiEditAlt className="h-5 w-5" aria-hidden="true" />
                    </button>
                    <button
                      type="button"
                      onClick={() => onDeleteTransaction(tx)}
                      aria-label={`Hapus ${tx.note || 'transaksi'}`}
                      className="clay-btn-outline inline-flex min-h-11 min-w-11 items-center justify-center rounded-xl text-danger"
                    >
                      <BiTrash className="h-5 w-5" aria-hidden="true" />
                    </button>
                  </div>
                ) : null}
              </li>
            )
          })}
        </ul>
      )}
    </Card>
  )
}
