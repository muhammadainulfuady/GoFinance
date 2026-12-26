import { useState } from 'react'
import type { FormEvent } from 'react'
import { BiCoinStack, BiReceipt, BiSliderAlt } from 'react-icons/bi'
import type { InsufficientAllowanceDetails } from '../../types/api'
import type {
  CreateTransactionRequest,
  TransactionType,
  UpdateTransactionRequest,
} from '../../types/finance'
import { formatIDR } from '../../utils/format'
import { Alert, Badge, Button, Input, Modal, NominalInput } from '../ui'

export interface TransactionModalProps {
  open: boolean
  mode: 'create' | 'edit'
  remainingAllowance: number
  totalAllowance: number
  initialType?: TransactionType
  initialAmount?: number
  initialNote?: string
  loading: boolean
  error: string | null
  shortfallInfo: InsufficientAllowanceDetails | null
  onShortcutAdjustAllowance: (recommendedTotalAllowance: number) => void
  onSubmitCreate: (payload: CreateTransactionRequest) => Promise<boolean>
  onSubmitUpdate: (payload: UpdateTransactionRequest) => Promise<boolean>
  onClose: () => void
}

const TX_PRESETS = [5000, 10000, 15000, 25000]

export function TransactionModal({
  open,
  mode,
  remainingAllowance,
  totalAllowance,
  initialType = 'EXPENSE',
  initialAmount = 0,
  initialNote = '',
  loading,
  error,
  shortfallInfo,
  onShortcutAdjustAllowance,
  onSubmitCreate,
  onSubmitUpdate,
  onClose,
}: TransactionModalProps) {
  const [type, setType] = useState<TransactionType>(initialType)
  const [amount, setAmount] = useState(initialAmount)
  const [note, setNote] = useState(initialNote)
  const [localError, setLocalError] = useState<string | null>(null)

  const isCreate = mode === 'create'

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setLocalError(null)

    if (amount <= 0) {
      setLocalError('Nominal transaksi harus lebih besar dari Rp 0.')
      return
    }

    const ok = isCreate
      ? await onSubmitCreate({ type, amount, note })
      : await onSubmitUpdate({ amount, note })

    if (ok) {
      onClose()
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={isCreate ? 'Catat Transaksi Hari Ini' : 'Edit Transaksi'}
      description={`Sisa Jatah tersedia saat ini: ${formatIDR(remainingAllowance)}`}
      size="sm"
    >
      <form onSubmit={handleSubmit} className="space-y-3.5" noValidate>
        {isCreate ? (
          <div
            role="tablist"
            aria-label="Tipe transaksi harian"
            className="clay-inset grid grid-cols-2 gap-2 rounded-2xl p-1.5"
          >
            <button
              type="button"
              role="tab"
              aria-selected={type === 'EXPENSE'}
              onClick={() => setType('EXPENSE')}
              className={[
                'inline-flex min-h-11 items-center justify-center gap-2 rounded-xl px-3 py-2 text-sm font-bold transition-all',
                type === 'EXPENSE' ? 'clay-btn-primary' : 'text-ink-secondary hover:text-ink',
              ].join(' ')}
            >
              <BiReceipt className="h-4 w-4" aria-hidden="true" />
              <span>Pengeluaran</span>
            </button>

            <button
              type="button"
              role="tab"
              aria-selected={type === 'MANUAL_SAVING'}
              onClick={() => setType('MANUAL_SAVING')}
              className={[
                'inline-flex min-h-11 items-center justify-center gap-2 rounded-xl px-3 py-2 text-sm font-bold transition-all',
                type === 'MANUAL_SAVING' ? 'clay-btn-savings' : 'text-ink-secondary hover:text-ink',
              ].join(' ')}
            >
              <BiCoinStack className="h-4 w-4" aria-hidden="true" />
              <span>Nabung Manual</span>
            </button>
          </div>
        ) : (
          <div className="flex items-center gap-2">
            <span className="text-xs font-semibold text-ink-secondary">Tipe:</span>
            <Badge variant={type === 'MANUAL_SAVING' ? 'success' : 'info'} size="sm">
              {type === 'MANUAL_SAVING' ? 'Nabung Manual' : 'Pengeluaran / Jajan'}
            </Badge>
          </div>
        )}

        {shortfallInfo ? (
          <Alert
            variant="warning"
            size="sm"
            title="Sisa Jatah Tidak Mencukupi"
            message={`Sisa jatah tinggal ${formatIDR(shortfallInfo.remaining_allowance)}, kurang ${formatIDR(shortfallInfo.shortfall)} untuk transaksi ini.`}
            action={
              <Button
                size="sm"
                variant="primary"
                leftIcon={<BiSliderAlt className="h-4 w-4" />}
                onClick={() =>
                  onShortcutAdjustAllowance(totalAllowance + shortfallInfo.shortfall)
                }
              >
                Sesuaikan Jatah Sekarang ({formatIDR(totalAllowance + shortfallInfo.shortfall)})
              </Button>
            }
          />
        ) : error ? (
          <Alert variant="danger" size="sm" message={error} />
        ) : null}

        <NominalInput
          size="sm"
          label={type === 'MANUAL_SAVING' ? 'Nominal Nabung Manual' : 'Nominal Pengeluaran'}
          value={amount}
          onChange={(val) => {
            setAmount(val)
            setLocalError(null)
          }}
          presets={TX_PRESETS}
          helperText={
            type === 'MANUAL_SAVING'
              ? 'Dana langsung masuk ke kantong Tabungan saat dicatat.'
              : `Sisa jatah saat ini: ${formatIDR(remainingAllowance)}`
          }
          error={localError ?? undefined}
          disabled={loading}
        />

        <Input
          size="sm"
          label="Keterangan"
          placeholder={
            type === 'MANUAL_SAVING' ? 'Misal: Sisihkan nabung siang' : 'Misal: Makan siang'
          }
          value={note}
          onChange={(e) => setNote(e.target.value)}
          maxLength={255}
          disabled={loading}
        />

        <div className="flex flex-wrap items-center justify-end gap-2 pt-2">
          <Button size="sm" variant="outline" onClick={onClose} disabled={loading}>
            Batal
          </Button>
          <Button
            size="sm"
            type="submit"
            variant={type === 'MANUAL_SAVING' ? 'savings' : 'primary'}
            loading={loading}
          >
            {isCreate ? 'Simpan Transaksi' : 'Simpan Perubahan'}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
