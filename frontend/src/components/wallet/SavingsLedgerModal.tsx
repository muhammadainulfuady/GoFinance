import { BiCoinStack, BiRefresh } from 'react-icons/bi'
import type { SavingsLedgerItem, SavingsSource } from '../../types/finance'
import { formatIDR, formatLocalDateTime } from '../../utils/format'
import { Alert, Badge, Button, EmptyState, Modal } from '../ui'
import type { BadgeVariant } from '../ui'

export interface SavingsLedgerModalProps {
  open: boolean
  items: SavingsLedgerItem[]
  loading: boolean
  error: string | null
  activeTimezone: string
  onRetry: () => void
  onClose: () => void
}

function sourceMeta(source: SavingsSource): { label: string; badge: BadgeVariant } {
  switch (source) {
    case 'MANUAL_SAVING':
      return { label: 'Nabung Manual', badge: 'success' }
    case 'AUTO_SWEEP':
      return { label: 'Sisa Hari Ini / Auto 00:00', badge: 'info' }
    case 'SAVING_EDIT_ADJUSTMENT':
      return { label: 'Penyesuaian Edit', badge: 'warning' }
  }
}

export function SavingsLedgerModal({
  open,
  items,
  loading,
  error,
  activeTimezone,
  onRetry,
  onClose,
}: SavingsLedgerModalProps) {
  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Riwayat Dana Masuk Tabungan"
      description="Rekap pertumbuhan Tabungan dari Nabung Manual dan sisa jatah harian."
      size="md"
      footer={
        <Button size="sm" variant="outline" onClick={onClose}>
          Tutup
        </Button>
      }
    >
      {loading ? (
        <div className="space-y-3 py-4" aria-busy="true">
          <p className="text-center text-sm font-medium text-ink-secondary">
            Memuat riwayat Tabungan...
          </p>
        </div>
      ) : error ? (
        <Alert
          variant="danger"
          size="sm"
          message={error}
          action={
            <Button size="sm" variant="outline" leftIcon={<BiRefresh className="h-4 w-4" />} onClick={onRetry}>
              Coba Lagi
            </Button>
          }
        />
      ) : items.length === 0 ? (
        <EmptyState
          size="sm"
          icon={<BiCoinStack className="h-5 w-5" />}
          title="Tabungan masih Rp 0"
          description="Catat Nabung Manual dari jatah harian atau tutup sesi harian dengan sisa jatah untuk mulai menabung."
        />
      ) : (
        <ul className="space-y-2.5">
          {items.map((item) => {
            const meta = sourceMeta(item.source)
            const isPositive = item.amount >= 0
            return (
              <li
                key={item.id_savings_ledger}
                className="clay-inset flex flex-wrap items-center justify-between gap-3 rounded-2xl px-4 py-3"
              >
                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant={meta.badge} size="sm">
                      {meta.label}
                    </Badge>
                    <span className="text-xs text-ink-secondary tabular-nums">
                      {formatLocalDateTime(item.occurred_at, activeTimezone)}
                    </span>
                  </div>
                  <p className="truncate text-sm font-semibold text-ink">
                    {item.note || meta.label}
                  </p>
                </div>

                <div className="text-right tabular-nums">
                  <p
                    className={[
                      'text-sm font-extrabold sm:text-base',
                      isPositive ? 'text-savings-text' : 'text-danger-text',
                    ].join(' ')}
                  >
                    {isPositive ? '+' : ''}
                    {formatIDR(item.amount)}
                  </p>
                  <p className="text-xs text-ink-secondary">
                    Tabungan: {formatIDR(item.balance_after)}
                  </p>
                </div>
              </li>
            )
          })}
        </ul>
      )}
    </Modal>
  )
}
