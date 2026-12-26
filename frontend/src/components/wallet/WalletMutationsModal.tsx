import { BiListUl, BiRefresh } from 'react-icons/bi'
import type { MutationType, WalletMutationItem } from '../../types/finance'
import { formatIDR, formatLocalDateTime } from '../../utils/format'
import { Alert, Badge, Button, EmptyState, Modal } from '../ui'
import type { BadgeVariant } from '../ui'

export interface WalletMutationsModalProps {
  open: boolean
  items: WalletMutationItem[]
  loading: boolean
  error: string | null
  activeTimezone: string
  onRetry: () => void
  onClose: () => void
}

function mutationMeta(type: MutationType): {
  label: string
  badge: BadgeVariant
  isPositive: boolean
} {
  switch (type) {
    case 'TOPUP':
      return { label: 'Tambah Saldo', badge: 'success', isPositive: true }
    case 'ALLOWANCE_REFUND':
      return { label: 'Pengembalian Jatah', badge: 'info', isPositive: true }
    case 'ALLOWANCE_OUT':
      return { label: 'Ambil Jatah', badge: 'warning', isPositive: false }
    case 'DEDUCT':
      return { label: 'Kurangi Saldo', badge: 'danger', isPositive: false }
  }
}

export function WalletMutationsModal({
  open,
  items,
  loading,
  error,
  activeTimezone,
  onRetry,
  onClose,
}: WalletMutationsModalProps) {
  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Riwayat Mutasi Saldo Utama"
      description="Catatan kronologis keluar dan masuknya dana di Saldo Utama."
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
            Memuat riwayat mutasi Saldo Utama...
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
          icon={<BiListUl className="h-5 w-5" />}
          title="Belum ada mutasi Saldo Utama"
          description="Isi Saldo Utama terlebih dahulu agar riwayat keluar-masuk dana tercatat di sini."
        />
      ) : (
        <ul className="space-y-2.5">
          {items.map((item) => {
            const meta = mutationMeta(item.type)
            return (
              <li
                key={item.id_wallet_mutations}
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
                      meta.isPositive ? 'text-savings-text' : 'text-danger-text',
                    ].join(' ')}
                  >
                    {meta.isPositive ? '+' : '-'}
                    {formatIDR(item.amount)}
                  </p>
                  <p className="text-xs text-ink-secondary">
                    Saldo: {formatIDR(item.balance_after)}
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
