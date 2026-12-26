import { useState } from 'react'
import type { FormEvent } from 'react'
import type { TakeAllowanceRequest } from '../../types/finance'
import { formatIDR } from '../../utils/format'
import { Alert, Button, Input, Modal, NominalInput } from '../ui'

export interface AllowanceModalProps {
  open: boolean
  mode: 'take' | 'adjust'
  mainBalance: number
  currentAllowance?: number
  initialAmount?: number
  initialNote?: string
  loading: boolean
  error: string | null
  onSubmit: (payload: TakeAllowanceRequest) => Promise<boolean>
  onClose: () => void
}

const ALLOWANCE_PRESETS = [10000, 20000, 50000, 100000]

export function AllowanceModal({
  open,
  mode,
  mainBalance,
  currentAllowance = 0,
  initialAmount = 0,
  initialNote = '',
  loading,
  error,
  onSubmit,
  onClose,
}: AllowanceModalProps) {
  const [amount, setAmount] = useState(initialAmount)
  const [note, setNote] = useState(initialNote)
  const [localError, setLocalError] = useState<string | null>(null)

  const isTake = mode === 'take'

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setLocalError(null)

    if (amount <= 0) {
      setLocalError('Nominal jatah harus lebih besar dari Rp 0.')
      return
    }
    if (isTake && amount > mainBalance) {
      setLocalError(`Nominal melebihi Saldo Utama (${formatIDR(mainBalance)}).`)
      return
    }
    if (!isTake && amount - currentAllowance > mainBalance) {
      setLocalError(`Kenaikan jatah melebihi Saldo Utama tersedia (${formatIDR(mainBalance)}).`)
      return
    }

    const ok = await onSubmit({ amount, note })
    if (ok) {
      onClose()
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={isTake ? 'Ambil Jatah Hari Ini' : 'Sesuaikan Jatah Hari Ini'}
      description={
        isTake
          ? `Jatah diambil 1x untuk membuka sesi hari ini. Saldo Utama: ${formatIDR(mainBalance)}`
          : `Jatah saat ini ${formatIDR(currentAllowance)}. Masukkan nominal total jatah baru hari ini.`
      }
      size="sm"
    >
      <form onSubmit={handleSubmit} className="space-y-3.5" noValidate>
        {error ? <Alert variant="danger" size="sm" message={error} /> : null}

        <NominalInput
          size="sm"
          label={isTake ? 'Nominal Jatah Harian' : 'Nominal Total Jatah Baru'}
          value={amount}
          onChange={(val) => {
            setAmount(val)
            setLocalError(null)
          }}
          presets={ALLOWANCE_PRESETS}
          helperText={
            isTake
              ? `Saldo Utama tersedia: ${formatIDR(mainBalance)}`
              : `Saldo Utama tersedia: ${formatIDR(mainBalance)}. Selisih naik/turun otomatis disinkronkan.`
          }
          error={localError ?? undefined}
          disabled={loading}
        />

        <Input
          size="sm"
          label="Catatan (Opsional)"
          placeholder={isTake ? 'Misal: Jatah harian' : 'Misal: Jatah harian + ongkos'}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          maxLength={255}
          disabled={loading}
        />

        <div className="flex flex-wrap items-center justify-end gap-2 pt-2">
          <Button size="sm" variant="outline" onClick={onClose} disabled={loading}>
            Batal
          </Button>
          <Button size="sm" type="submit" variant="primary" loading={loading}>
            {isTake ? 'Ambil Jatah' : 'Simpan Penyesuaian'}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
