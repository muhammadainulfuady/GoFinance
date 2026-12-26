import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../api/client'
import {
  changePassword as changePasswordApi,
  deleteAvatar as deleteAvatarApi,
  getProfile as getProfileApi,
  updateProfile as updateProfileApi,
  uploadAvatar as uploadAvatarApi,
} from '../api/profile'
import type { ChangePasswordRequest, ProfileData, UpdateProfileRequest } from '../types/finance'
import { useAuth } from './useAuth'

const MAX_AVATAR_BYTES = 2 * 1024 * 1024
const ALLOWED_MIME = new Set(['image/jpeg', 'image/png', 'image/webp'])

export function useProfile() {
  const { user, updateUser } = useAuth()

  const [profile, setProfile] = useState<ProfileData | null>(null)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)

  const [savingProfile, setSavingProfile] = useState(false)
  const [profileError, setProfileError] = useState<string | null>(null)
  const [profileFieldErrors, setProfileFieldErrors] = useState<Record<string, string>>({})
  const [profileSuccess, setProfileSuccess] = useState<string | null>(null)

  const [savingPassword, setSavingPassword] = useState(false)
  const [passwordError, setPasswordError] = useState<string | null>(null)
  const [passwordFieldErrors, setPasswordFieldErrors] = useState<Record<string, string>>({})
  const [passwordSuccess, setPasswordSuccess] = useState<string | null>(null)

  const [uploadingAvatar, setUploadingAvatar] = useState(false)
  const [deletingAvatar, setDeletingAvatar] = useState(false)
  const [avatarError, setAvatarError] = useState<string | null>(null)
  const [avatarSuccess, setAvatarSuccess] = useState<string | null>(null)

  const refreshProfile = useCallback(async () => {
    setLoading(true)
    setLoadError(null)
    try {
      const data = await getProfileApi()
      setProfile(data)
      updateUser({
        id_users: data.id_users,
        name: data.name,
        email: data.email,
        avatar_url: data.avatar_url,
        timezone: data.timezone,
      })
    } catch (err) {
      if (err instanceof ApiError) {
        setLoadError(err.message)
      } else {
        setLoadError('Gagal memuat profil pengguna.')
      }
    } finally {
      setLoading(false)
    }
  }, [updateUser])

  useEffect(() => {
    let active = true
    const run = async () => {
      try {
        const data = await getProfileApi()
        if (!active) return
        setProfile(data)
        updateUser({
          id_users: data.id_users,
          name: data.name,
          email: data.email,
          avatar_url: data.avatar_url,
          timezone: data.timezone,
        })
      } catch (err) {
        if (!active) return
        if (err instanceof ApiError) {
          setLoadError(err.message)
        } else {
          setLoadError('Gagal memuat profil pengguna.')
        }
      } finally {
        if (active) {
          setLoading(false)
        }
      }
    }
    void run()
    return () => {
      active = false
    }
  }, [updateUser])

  const submitUpdateProfile = useCallback(
    async (payload: UpdateProfileRequest) => {
      setProfileError(null)
      setProfileFieldErrors({})
      setProfileSuccess(null)

      const localErrors: Record<string, string> = {}
      if (payload.name.trim().length < 2) {
        localErrors.name = 'Nama minimal 2 karakter.'
      }
      if (!payload.email.trim() || !payload.email.includes('@')) {
        localErrors.email = 'Masukkan alamat email yang valid.'
      }
      if (Object.keys(localErrors).length > 0) {
        setProfileFieldErrors(localErrors)
        return
      }

      setSavingProfile(true)
      try {
        const updated = await updateProfileApi({
          name: payload.name.trim(),
          email: payload.email.trim(),
        })
        setProfile(updated)
        updateUser({
          id_users: updated.id_users,
          name: updated.name,
          email: updated.email,
          avatar_url: updated.avatar_url,
          timezone: updated.timezone,
        })
        setProfileSuccess('Profil berhasil diperbarui.')
      } catch (err) {
        if (err instanceof ApiError) {
          const fields = err.getFieldErrors()
          if (Object.keys(fields).length > 0) {
            setProfileFieldErrors(fields)
          }
          setProfileError(err.message)
        } else {
          setProfileError('Gagal memperbarui profil.')
        }
      } finally {
        setSavingProfile(false)
      }
    },
    [updateUser],
  )

  const submitChangePassword = useCallback(
    async (payload: ChangePasswordRequest): Promise<boolean> => {
      setPasswordError(null)
      setPasswordFieldErrors({})
      setPasswordSuccess(null)

      const localErrors: Record<string, string> = {}
      if (!payload.current_password) {
        localErrors.current_password = 'Password lama wajib diisi.'
      }
      if (payload.new_password.length < 6) {
        localErrors.new_password = 'Password baru minimal 6 karakter.'
      }
      if (Object.keys(localErrors).length > 0) {
        setPasswordFieldErrors(localErrors)
        return false
      }

      setSavingPassword(true)
      try {
        await changePasswordApi(payload)
        setPasswordSuccess('Password berhasil diperbarui.')
        return true
      } catch (err) {
        if (err instanceof ApiError) {
          if (err.errorCode === 'INVALID_CURRENT_PASSWORD') {
            setPasswordFieldErrors({ current_password: 'Password lama tidak sesuai.' })
          } else {
            const fields = err.getFieldErrors()
            if (Object.keys(fields).length > 0) {
              setPasswordFieldErrors(fields)
            }
          }
          setPasswordError(err.message)
        } else {
          setPasswordError('Gagal mengganti password.')
        }
        return false
      } finally {
        setSavingPassword(false)
      }
    },
    [],
  )

  const submitUploadAvatar = useCallback(
    async (file: File) => {
      setAvatarError(null)
      setAvatarSuccess(null)

      if (!ALLOWED_MIME.has(file.type)) {
        setAvatarError('Format foto harus berupa JPEG, PNG, atau WebP.')
        return
      }
      if (file.size > MAX_AVATAR_BYTES) {
        setAvatarError('Ukuran foto maksimal 2 MB.')
        return
      }

      setUploadingAvatar(true)
      try {
        const res = await uploadAvatarApi(file)
        setProfile((prev) => (prev ? { ...prev, avatar_url: res.avatar_url } : prev))
        if (user) {
          updateUser({ ...user, avatar_url: res.avatar_url })
        }
        setAvatarSuccess('Foto profil berhasil diperbarui.')
      } catch (err) {
        if (err instanceof ApiError) {
          setAvatarError(err.message)
        } else {
          setAvatarError('Gagal mengunggah foto profil.')
        }
      } finally {
        setUploadingAvatar(false)
      }
    },
    [user, updateUser],
  )

  const submitDeleteAvatar = useCallback(async () => {
    setAvatarError(null)
    setAvatarSuccess(null)
    setDeletingAvatar(true)
    try {
      const res = await deleteAvatarApi()
      setProfile((prev) => (prev ? { ...prev, avatar_url: res.avatar_url } : prev))
      if (user) {
        updateUser({ ...user, avatar_url: res.avatar_url })
      }
      setAvatarSuccess('Foto profil dihapus. Kembali ke avatar inisial.')
    } catch (err) {
      if (err instanceof ApiError) {
        setAvatarError(err.message)
      } else {
        setAvatarError('Gagal menghapus foto profil.')
      }
    } finally {
      setDeletingAvatar(false)
    }
  }, [user, updateUser])

  return {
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
  }
}
