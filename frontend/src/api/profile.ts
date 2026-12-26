import type {
  AvatarResponseData,
  ChangePasswordRequest,
  ProfileData,
  UpdateProfileRequest,
} from '../types/finance'
import { apiFetch } from './client'

export function getProfile(): Promise<ProfileData> {
  return apiFetch<ProfileData>('/profile')
}

export function updateProfile(payload: UpdateProfileRequest): Promise<ProfileData> {
  return apiFetch<ProfileData>('/profile', {
    method: 'PUT',
    body: payload,
  })
}

export function changePassword(payload: ChangePasswordRequest): Promise<null> {
  return apiFetch<null>('/profile/password', {
    method: 'PUT',
    body: payload,
  })
}

export function uploadAvatar(file: File): Promise<AvatarResponseData> {
  const form = new FormData()
  form.append('avatar', file)
  return apiFetch<AvatarResponseData>('/profile/avatar', {
    method: 'POST',
    body: form,
  })
}

export function deleteAvatar(): Promise<AvatarResponseData> {
  return apiFetch<AvatarResponseData>('/profile/avatar', {
    method: 'DELETE',
  })
}
