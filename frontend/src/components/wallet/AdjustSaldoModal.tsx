import { useState } from 'react'
import type { FormEvent } from 'react'
import { BiMinusCircle, BiPlusCircle } from 'react-icons/bi'
import type { AdjustWalletRequest, AdjustWalletType } from '../../types/finance'
import { formatIDR } from '../../utils/format'
import { Alert, Button, Input, Modal, NominalInput } from '../ui'

export interface AdjustSaldoModalProps {
  open: boolean
  mainBalance: number
  loading: boolean
  error: string | null
  onSubmit: (payload: AdjustWalletRequest) => Promise<boolean>
  onClose: () => void
}

const SALDO_PRESETS = [50000, 100000, 500000, 1000000]

export function AdjustSaldoModal({
  open,
  mainBalance,
  loading,
  error,
  onSubmit,
  onClose,
}: AdjustSaldoModalProps) {
  const [type, setType] = useState<AdjustWalletType>('TOPUP')
  const [amount, setAmount] = useState(0)
  const [note, setNote] = useState('')
  const [localError, setLocalError] = useState<string | null>(null)

  const handleClose = () => {
    setLocalError(null)
    onClose()
  }

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setLocalError(null)

    if (amount <= 0) {
      setLocalError('Nominal harus lebih besar dari Rp 0.')
      return
    }
    if (type === 'DEDUCT' && amount > mainBalance) {
      setLocalError(`Nominal pengurangan melebihi Saldo Utama (${formatIDR(mainBalance)}).`)
      return
    }

    const ok = await onSubmit({ type, amount, note })
    if (ok) {
      setAmount(0)
      setNote('')
      setType('TOPUP')
      onClose()
    }
  }

  return (
    <Modal
      open={open}
      onClose={handleClose}
      title="Sesuaikan Saldo Utama"
      description={`Saldo Utama saat ini: ${formatIDR(mainBalance)}`}
      size="sm"
    >
      <form onSubmit={handleSubmit} className="space-y-4" noValidate>
        <div
          role="tablist"
          aria-label="Jenis penyesuaian saldo"
          className="clay-inset grid grid-cols-2 gap-2 rounded-2xl p-1.5"
        >
          <button
            type="button"
            role="tab"
            aria-selected={type === 'TOPUP'}
            onClick={() => {
              setType('TOPUP')
              setLocalError(null)
            }}
            className={[
              'inline-flex min-h-11 items-center justify-center gap-2 rounded-xl px-3 py-2 text-sm font-bold transition-all',
              type === 'TOPUP' ? 'clay-btn-primary' : 'text-ink-secondary hover:text-ink',
            ].join(' ')}
          >
            <BiPlusCircle className="h-4 w-4" aria-hidden="true" />
            <span>Tambah Saldo</span>
          </button>

          <button
            type="button"
            role="tab"
            aria-selected={type === 'DEDUCT'}
            onClick={() => {
              setType('DEDUCT')
              setLocalError(null)
            }}
            className={[
              'inline-flex min-h-11 items-center justify-center gap-2 rounded-xl px-3 py-2 text-sm font-bold transition-all',
              type === 'DEDUCT' ? 'clay-btn-danger' : 'text-ink-secondary hover:text-ink',
            ].join(' ')}
          >
            <BiMinusCircle className="h-4 w-4" aria-hidden="true" />
            <span>Kurangi Saldo</span>
          </button>
        </div>

        {error ? <Alert variant="danger" size="sm" message={error} /> : null}

        <NominalInput
          size="sm"
          label={type === 'TOPUP' ? 'Nominal Tambahan' : 'Nominal Pengurangan'}
          value={amount}
          onChange={(val) => {
            setAmount(val)
            setLocalError(null)
          }}
          presets={SALDO_PRESETS}
          helperText={
            type === 'DEDUCT'
              ? `Maksimal pengurangan: ${formatIDR(mainBalance)}`
              : 'Contoh: isi saldo bulanan atau pemasukan baru.'
          }
          error={localError ?? undefined}
          disabled={loading}
        />

        <Input
          size="sm"
          label="Catatan (Opsional)"
          placeholder={type === 'TOPUP' ? 'Misal: Gaji bulanan' : 'Misal: Tarik tunai darurat'}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          maxLength={255}
          disabled={loading}
        />

        <div className="flex flex-wrap items-center justify-end gap-2 pt-2">
          <Button size="sm" variant="outline" onClick={handleClose} disabled={loading}>
            Batal
          </Button>
          <Button
            size="sm"
            type="submit"
            variant={type === 'TOPUP' ? 'primary' : 'danger'}
            loading={loading}
          >
            {type === 'TOPUP' ? 'Simpan Tambahan' : 'Kurangi Saldo'}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
