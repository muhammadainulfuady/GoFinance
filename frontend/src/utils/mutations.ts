import type { BadgeVariant } from '../components/ui'
import type { MutationType, SavingsSource } from '../types/finance'

export function getWalletMutationMeta(type: MutationType): {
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

export function getSavingsLedgerMeta(source: SavingsSource): {
  label: string
  badge: BadgeVariant
} {
  switch (source) {
    case 'MANUAL_SAVING':
      return { label: 'Nabung Manual', badge: 'success' }
    case 'AUTO_SWEEP':
      return { label: 'Sisa Hari Ini / Auto 00:00', badge: 'info' }
    case 'SAVING_EDIT_ADJUSTMENT':
      return { label: 'Penyesuaian Edit', badge: 'warning' }
  }
}
