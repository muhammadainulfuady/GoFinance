import { BiRefresh } from 'react-icons/bi'
import { resolveAssetUrl } from '../api/client'
import { AvatarUploadCard } from '../components/profile/AvatarUploadCard'
import { PasswordFormCard } from '../components/profile/PasswordFormCard'
import { ProfileFormCard } from '../components/profile/ProfileFormCard'
import { Alert, Button, Card } from '../components/ui'
import { useProfile } from '../hooks/useProfile'

export function ProfilePage() {
  const {
    profile,
    loading,
    loadError,
    refreshProfile,
    savingProfile,
    profileError,
    profileFieldErrors,
    profileSuccess,
    submitUpdateProfile,
    savingPassword,
    passwordError,
    passwordFieldErrors,
    passwordSuccess,
    submitChangePassword,
    uploadingAvatar,
    deletingAvatar,
    avatarError,
    avatarSuccess,
    submitUploadAvatar,
    submitDeleteAvatar,
  } = useProfile()

  return (
    <div className="space-y-5">
      <header className="space-y-1">
        <h1 className="text-2xl font-extrabold tracking-tight text-ink sm:text-3xl">
          Profil Pengguna
        </h1>
        <p className="text-xs font-medium text-ink-secondary sm:text-sm">
          Kelola foto profil, nama tampilan, alamat email, dan password akun GoFinance kamu.
        </p>
      </header>

      {loading && !profile ? (
        <Card variant="default" size="sm" className="py-8 text-center" aria-busy="true">
          <p className="text-sm font-semibold text-ink-secondary">Memuat data profil...</p>
        </Card>
      ) : loadError && !profile ? (
        <Alert
          variant="danger"
          size="sm"
          title="Gagal Memuat Profil"
          message={loadError}
          action={
            <Button
              size="sm"
              variant="outline"
              leftIcon={<BiRefresh className="h-4 w-4" />}
              onClick={() => void refreshProfile()}
            >
              Coba Lagi
            </Button>
          }
        />
      ) : profile ? (
        <div className="space-y-5">
          <AvatarUploadCard
            name={profile.name}
            avatarUrl={resolveAssetUrl(profile.avatar_url)}
            uploading={uploadingAvatar}
            deleting={deletingAvatar}
            error={avatarError}
            successMessage={avatarSuccess}
            onUploadFile={submitUploadAvatar}
            onDeleteAvatar={submitDeleteAvatar}
          />

          <div className="grid gap-5 lg:grid-cols-2 lg:items-start">
            <ProfileFormCard
              key={`${profile.id_users}-${profile.updated_at}`}
              initialName={profile.name}
              initialEmail={profile.email}
              saving={savingProfile}
              fieldErrors={profileFieldErrors}
              error={profileError}
              successMessage={profileSuccess}
              onSubmit={submitUpdateProfile}
            />

            <PasswordFormCard
              saving={savingPassword}
              fieldErrors={passwordFieldErrors}
              error={passwordError}
              successMessage={passwordSuccess}
              onSubmit={submitChangePassword}
            />
          </div>
        </div>
      ) : null}
    </div>
  )
}
