import { useState } from 'react'
import type { FormEvent } from 'react'
import { BiHide, BiLockAlt, BiShieldQuarter, BiShow } from 'react-icons/bi'
import type { ChangePasswordRequest } from '../../types/finance'
import { Alert, Button, Card, InfoTooltip, Input } from '../ui'

export interface PasswordFormCardProps {
  saving: boolean
  fieldErrors: Record<string, string>
  error: string | null
  successMessage: string | null
  onSubmit: (payload: ChangePasswordRequest) => Promise<boolean>
}

export function PasswordFormCard({
  saving,
  fieldErrors,
  error,
  successMessage,
  onSubmit,
}: PasswordFormCardProps) {
  const [currentPassword, setCurrentPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [localError, setLocalError] = useState<string | null>(null)
  const [showCurrent, setShowCurrent] = useState(false)
  const [showNew, setShowNew] = useState(false)

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setLocalError(null)

    if (newPassword !== confirmPassword) {
      setLocalError('Konfirmasi password baru tidak sama.')
      return
    }

    const ok = await onSubmit({
      current_password: currentPassword,
      new_password: newPassword,
    })
    if (ok) {
      setCurrentPassword('')
      setNewPassword('')
      setConfirmPassword('')
    }
  }

  return (
    <Card variant="default" size="sm" className="space-y-3.5">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-base font-extrabold text-ink">Keamanan &amp; Password</h2>
        <InfoTooltip
          size="sm"
          tone="savings"
          title="Ganti Password"
          label="Info Keamanan Password"
          content="Masukkan password lama sebagai verifikasi sebelum menyimpan password baru (minimal 6 karakter)."
        />
      </div>

      <form onSubmit={handleSubmit} className="space-y-4" noValidate>
        {error ? <Alert variant="danger" size="sm" message={error} /> : null}
        {successMessage && !error ? (
          <Alert variant="success" size="sm" message={successMessage} />
        ) : null}

        <Input
          label="Password Lama"
          size="sm"
          type={showCurrent ? 'text' : 'password'}
          autoComplete="current-password"
          placeholder="Masukkan password saat ini"
          value={currentPassword}
          onChange={(e) => setCurrentPassword(e.target.value)}
          error={fieldErrors.current_password}
          disabled={saving}
          leftIcon={<BiLockAlt className="h-4 w-4" />}
          rightSlot={
            <button
              type="button"
              onClick={() => setShowCurrent((prev) => !prev)}
              aria-label={showCurrent ? 'Sembunyikan password lama' : 'Tampilkan password lama'}
              className="inline-flex min-h-9 min-w-9 items-center justify-center rounded-xl text-ink-secondary hover:bg-[#e0f2fe] hover:text-ink"
            >
              {showCurrent ? (
                <BiHide className="h-5 w-5" aria-hidden="true" />
              ) : (
                <BiShow className="h-5 w-5" aria-hidden="true" />
              )}
            </button>
          }
          required
        />

        <Input
          label="Password Baru"
          size="sm"
          type={showNew ? 'text' : 'password'}
          autoComplete="new-password"
          placeholder="Minimal 6 karakter"
          value={newPassword}
          onChange={(e) => {
            setNewPassword(e.target.value)
            setLocalError(null)
          }}
          error={fieldErrors.new_password}
          disabled={saving}
          leftIcon={<BiShieldQuarter className="h-4 w-4" />}
          rightSlot={
            <button
              type="button"
              onClick={() => setShowNew((prev) => !prev)}
              aria-label={showNew ? 'Sembunyikan password baru' : 'Tampilkan password baru'}
              className="inline-flex min-h-9 min-w-9 items-center justify-center rounded-xl text-ink-secondary hover:bg-[#e0f2fe] hover:text-ink"
            >
              {showNew ? (
                <BiHide className="h-5 w-5" aria-hidden="true" />
              ) : (
                <BiShow className="h-5 w-5" aria-hidden="true" />
              )}
            </button>
          }
          required
        />

        <Input
          label="Konfirmasi Password Baru"
          size="sm"
          type={showNew ? 'text' : 'password'}
          autoComplete="new-password"
          placeholder="Ulangi password baru"
          value={confirmPassword}
          onChange={(e) => {
            setConfirmPassword(e.target.value)
            setLocalError(null)
          }}
          error={localError ?? undefined}
          disabled={saving}
          leftIcon={<BiShieldQuarter className="h-4 w-4" />}
          required
        />

        <div className="flex justify-end pt-1">
          <Button
            type="submit"
            variant="savings"
            size="sm"
            leftIcon={<BiShieldQuarter className="h-4 w-4" />}
            loading={saving}
          >
            Perbarui Password
          </Button>
        </div>
      </form>
    </Card>
  )
}
