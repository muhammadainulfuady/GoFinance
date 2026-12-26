import { useCallback, useState } from 'react'
import { ApiError } from '../api/client'
import { closeToday } from '../api/finance'

export interface UseCloseSessionOptions {
  onSuccess?: () => void | Promise<void>
}

export function useCloseSession(options: UseCloseSessionOptions = {}) {
  const { onSuccess } = options
  const [closing, setClosing] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const clearError = useCallback(() => {
    setError(null)
  }, [])

  const submitCloseToday = useCallback(async (): Promise<boolean> => {
    setError(null)
    setClosing(true)
    try {
      await closeToday()
      if (onSuccess) {
        await onSuccess()
      }
      return true
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message)
      } else {
        setError('Gagal menutup sesi hari ini.')
      }
      return false
    } finally {
      setClosing(false)
    }
  }, [onSuccess])

  return {
    closing,
    error,
    clearError,
    submitCloseToday,
  }
}
