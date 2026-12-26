import { useRef } from 'react'
import type { ChangeEvent } from 'react'
import { BiCamera, BiTrash } from 'react-icons/bi'
import { Alert, Avatar, Button, Card, InfoTooltip } from '../ui'

export interface AvatarUploadCardProps {
  name: string
  avatarUrl: string | null
  uploading: boolean
  deleting: boolean
  error: string | null
  successMessage: string | null
  onUploadFile: (file: File) => Promise<void>
  onDeleteAvatar: () => Promise<void>
}

export function AvatarUploadCard({
  name,
  avatarUrl,
  uploading,
  deleting,
  error,
  successMessage,
  onUploadFile,
  onDeleteAvatar,
}: AvatarUploadCardProps) {
  const inputRef = useRef<HTMLInputElement | null>(null)
  const busy = uploading || deleting

  const handleFileChange = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (file) {
      void onUploadFile(file)
    }
  }

  return (
    <Card variant="elevated" size="sm" className="space-y-3.5">
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-3">
          <Avatar name={name} src={avatarUrl} size="md" variant="brand" />
          <h2 className="text-base font-extrabold text-ink">Foto Profil</h2>
        </div>

        <InfoTooltip
          size="sm"
          tone="brand"
          title="Ketentuan Foto"
          label="Info Foto Profil"
          content="Format gambar JPEG, PNG, atau WebP (maksimal 2 MB). Jika dihapus, sistem menampilkan avatar inisial otomatis."
        />
      </div>

      {error ? <Alert variant="danger" size="sm" message={error} /> : null}
      {successMessage && !error ? <Alert variant="success" size="sm" message={successMessage} /> : null}

      <input
        ref={inputRef}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        onChange={handleFileChange}
        className="sr-only"
        aria-label="Pilih file foto profil"
      />

      <div className="flex flex-wrap gap-2">
        <Button
          variant="primary"
          size="sm"
          leftIcon={<BiCamera className="h-4 w-4" />}
          loading={uploading}
          disabled={busy}
          onClick={() => inputRef.current?.click()}
        >
          {avatarUrl ? 'Ganti Foto' : 'Unggah Foto'}
        </Button>

        {avatarUrl ? (
          <Button
            variant="outline"
            size="sm"
            leftIcon={<BiTrash className="h-4 w-4" />}
            loading={deleting}
            disabled={busy}
            onClick={() => void onDeleteAvatar()}
          >
            Hapus Foto
          </Button>
        ) : null}
      </div>
    </Card>
  )
}
