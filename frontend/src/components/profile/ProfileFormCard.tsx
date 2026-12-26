import { useState } from 'react'
import type { FormEvent } from 'react'
import { BiEnvelope, BiSave, BiUser } from 'react-icons/bi'
import type { UpdateProfileRequest } from '../../types/finance'
import { Alert, Button, Card, InfoTooltip, Input } from '../ui'

export interface ProfileFormCardProps {
  initialName: string
  initialEmail: string
  saving: boolean
  fieldErrors: Record<string, string>
  error: string | null
  successMessage: string | null
  onSubmit: (payload: UpdateProfileRequest) => Promise<void>
}

export function ProfileFormCard({
  initialName,
  initialEmail,
  saving,
  fieldErrors,
  error,
  successMessage,
  onSubmit,
}: ProfileFormCardProps) {
  const [name, setName] = useState(initialName)
  const [email, setEmail] = useState(initialEmail)

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    void onSubmit({ name, email })
  }

  return (
    <Card variant="default" size="sm" className="space-y-3.5">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-base font-extrabold text-ink">Informasi Akun</h2>
        <InfoTooltip
          size="sm"
          tone="brand"
          title="Informasi Akun"
          label="Info Informasi Akun"
          content="Perbarui nama tampilan dan alamat email yang digunakan untuk masuk ke akun GoFinance kamu."
        />
      </div>

      <form onSubmit={handleSubmit} className="space-y-4" noValidate>
        {error ? <Alert variant="danger" size="sm" message={error} /> : null}
        {successMessage && !error ? (
          <Alert variant="success" size="sm" message={successMessage} />
        ) : null}

        <Input
          label="Nama Lengkap"
          size="sm"
          value={name}
          onChange={(e) => setName(e.target.value)}
          error={fieldErrors.name}
          disabled={saving}
          leftIcon={<BiUser className="h-4 w-4" />}
          required
        />

        <Input
          label="Alamat Email"
          type="email"
          size="sm"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          error={fieldErrors.email}
          disabled={saving}
          leftIcon={<BiEnvelope className="h-4 w-4" />}
          required
        />

        <div className="flex justify-end pt-1">
          <Button
            type="submit"
            variant="primary"
            size="sm"
            leftIcon={<BiSave className="h-4 w-4" />}
            loading={saving}
          >
            Simpan Profil
          </Button>
        </div>
      </form>
    </Card>
  )
}
