import { BiCheckCircle, BiLockAlt } from 'react-icons/bi'
import { formatIDR } from '../../utils/format'
import { Alert, Button, Modal } from '../ui'

export interface CloseDayConfirmModalProps {
  open: boolean
  remainingAllowance: number
  loading: boolean
  error: string | null
  onConfirm: () => Promise<void>
  onClose: () => void
}

export function CloseDayConfirmModal({
  open,
  remainingAllowance,
  loading,
  error,
  onConfirm,
  onClose,
}: CloseDayConfirmModalProps) {
  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Selesai Hari Ini?"
      description="Konfirmasi penutupan sesi jatah harian."
      size="sm"
      footer={
        <>
          <Button size="sm" variant="outline" onClick={onClose} disabled={loading}>
            Batal
          </Button>
          <Button
            size="sm"
            variant="savings"
            leftIcon={<BiCheckCircle className="h-4 w-4" />}
            onClick={() => void onConfirm()}
            loading={loading}
          >
            Ya, Selesai Hari Ini
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {error ? <Alert variant="danger" size="sm" message={error} /> : null}

        <div className="clay-card-savings rounded-2xl p-4 text-center">
          <p className="text-xs font-bold uppercase tracking-wide text-savings-text">
            Sisa Jatah Masuk ke Tabungan
          </p>
          <p className="mt-1 text-2xl font-extrabold text-savings-text tabular-nums">
            {formatIDR(remainingAllowance)}
          </p>
          <p className="mt-1 text-xs text-savings-text/90">
            {remainingAllowance > 0
              ? 'Nominal ini langsung dipindahkan ke Tabungan secara otomatis.'
              : 'Sisa jatah Rp 0; sesi tetap ditutup rapi tanpa mutasi Rp 0.'}
          </p>
        </div>

        <p className="flex items-start gap-2 text-xs leading-relaxed text-ink-secondary">
          <BiLockAlt className="mt-0.5 h-4 w-4 shrink-0 text-brand" aria-hidden="true" />
          <span>
            Setelah ditutup, sesi hari ini <strong>terkunci total</strong>. Kamu tidak dapat
            mengambil jatah, menyesuaikan jatah, maupun mengubah transaksi lagi hingga pergantian
            hari pukul 00:00.
          </span>
        </p>
      </div>
    </Modal>
  )
}
