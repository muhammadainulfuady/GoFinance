import { Button } from './Button'
import { Modal } from './Modal'
import type { ModalSize } from './Modal'

export interface ConfirmDialogProps {
  open: boolean
  onClose: () => void
  onConfirm: () => void
  title: string
  message: string
  size?: ModalSize
  confirmLabel?: string
  cancelLabel?: string
  variant?: 'primary' | 'danger' | 'savings'
  loading?: boolean
}

export function ConfirmDialog({
  open,
  onClose,
  onConfirm,
  title,
  message,
  size = 'sm',
  confirmLabel = 'Konfirmasi',
  cancelLabel = 'Batal',
  variant = 'primary',
  loading = false,
}: ConfirmDialogProps) {
  return (
    <Modal
      open={open}
      onClose={onClose}
      title={title}
      size={size}
      footer={
        <>
          <Button size={size} variant="outline" onClick={onClose} disabled={loading}>
            {cancelLabel}
          </Button>
          <Button size={size} variant={variant} onClick={onConfirm} loading={loading}>
            {confirmLabel}
          </Button>
        </>
      }
    >
      <p className="text-sm leading-relaxed text-ink-secondary">{message}</p>
    </Modal>
  )
}
