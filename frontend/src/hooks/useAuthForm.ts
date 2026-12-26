import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { login as loginApi, register as registerApi } from '../api/auth'
import { ApiError } from '../api/client'
import { useAuth } from './useAuth'
import type { LoginRequest, RegisterRequest } from '../types/finance'

export interface AuthFormState {
  loading: boolean
  error: string | null
  fieldErrors: Record<string, string>
  clearErrors: () => void
}

export interface UseRegisterFormResult extends AuthFormState {
  submitRegister: (payload: RegisterRequest) => Promise<void>
}

export interface UseLoginFormResult extends AuthFormState {
  submitLogin: (payload: LoginRequest, redirectTo?: string) => Promise<void>
}

export function useRegisterForm(): UseRegisterFormResult {
  const navigate = useNavigate()
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})

  const clearErrors = () => {
    setError(null)
    setFieldErrors({})
  }

  const submitRegister = async (payload: RegisterRequest) => {
    clearErrors()

    const localErrors: Record<string, string> = {}
    if (payload.name.trim().length < 2) {
      localErrors.name = 'Nama minimal 2 karakter.'
    }
    if (!payload.email.trim() || !payload.email.includes('@')) {
      localErrors.email = 'Masukkan alamat email yang valid.'
    }
    if (payload.password.length < 6) {
      localErrors.password = 'Password minimal 6 karakter.'
    }
    if (Object.keys(localErrors).length > 0) {
      setFieldErrors(localErrors)
      return
    }

    setLoading(true)
    try {
      await registerApi({
        name: payload.name.trim(),
        email: payload.email.trim(),
        password: payload.password,
      })
      navigate('/login', {
        replace: true,
        state: {
          registeredEmail: payload.email.trim(),
          successMessage: 'Akun berhasil dibuat. Silakan masuk dengan email dan password kamu.',
        },
      })
    } catch (err) {
      if (err instanceof ApiError) {
        const apiFieldErrors = err.getFieldErrors()
        if (Object.keys(apiFieldErrors).length > 0) {
          setFieldErrors(apiFieldErrors)
        }
        setError(err.message)
      } else {
        setError('Gagal mendaftarkan akun. Coba beberapa saat lagi.')
      }
    } finally {
      setLoading(false)
    }
  }

  return { loading, error, fieldErrors, clearErrors, submitRegister }
}

export function useLoginForm(): UseLoginFormResult {
  const navigate = useNavigate()
  const auth = useAuth()
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})

  const clearErrors = () => {
    setError(null)
    setFieldErrors({})
  }

  const submitLogin = async (payload: LoginRequest, redirectTo = '/') => {
    clearErrors()

    const localErrors: Record<string, string> = {}
    if (!payload.email.trim() || !payload.email.includes('@')) {
      localErrors.email = 'Masukkan alamat email yang valid.'
    }
    if (!payload.password) {
      localErrors.password = 'Password wajib diisi.'
    }
    if (Object.keys(localErrors).length > 0) {
      setFieldErrors(localErrors)
      return
    }

    setLoading(true)
    try {
      const data = await loginApi({
        email: payload.email.trim(),
        password: payload.password,
      })
      auth.login(data.token, data.user)
      navigate(redirectTo || '/', { replace: true })
    } catch (err) {
      if (err instanceof ApiError) {
        const apiFieldErrors = err.getFieldErrors()
        if (Object.keys(apiFieldErrors).length > 0) {
          setFieldErrors(apiFieldErrors)
        }
        setError(err.message)
      } else {
        setError('Gagal masuk ke akun. Coba beberapa saat lagi.')
      }
    } finally {
      setLoading(false)
    }
  }

  return { loading, error, fieldErrors, clearErrors, submitLogin }
}
