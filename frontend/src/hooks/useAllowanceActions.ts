import { useCallback, useState } from 'react'
import { ApiError } from '../api/client'
import { deleteAllowance, takeAllowance, updateAllowance } from '../api/finance'
import type { TakeAllowanceRequest } from '../types/finance'

export interface UseAllowanceActionsOptions {
  onSuccess?: () => void | Promise<void>
}

export function useAllowanceActions(options: UseAllowanceActionsOptions = {}) {
  const { onSuccess } = options
  const [submitting, setSubmitting] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const clearError = useCallback(() => {
    setError(null)
  }, [])

  const submitTakeAllowance = useCallback(
    async (payload: TakeAllowanceRequest): Promise<boolean> => {
      setError(null)
      setSubmitting(true)
      try {
        await takeAllowance({
          amount: payload.amount,
          note: payload.note.trim(),
        })
        if (onSuccess) {
          await onSuccess()
        }
        return true
      } catch (err) {
        if (err instanceof ApiError) {
          setError(err.message)
        } else {
          setError('Gagal mengambil jatah hari ini.')
        }
        return false
      } finally {
        setSubmitting(false)
      }
    },
    [onSuccess],
  )

  const submitUpdateAllowance = useCallback(
    async (idEntry: number, payload: TakeAllowanceRequest): Promise<boolean> => {
      setError(null)
      setSubmitting(true)
      try {
        await updateAllowance(idEntry, {
          amount: payload.amount,
          note: payload.note.trim(),
        })
        if (onSuccess) {
          await onSuccess()
        }
        return true
      } catch (err) {
        if (err instanceof ApiError) {
          setError(err.message)
        } else {
          setError('Gagal menyesuaikan jatah hari ini.')
        }
        return false
      } finally {
        setSubmitting(false)
      }
    },
    [onSuccess],
  )

  const submitDeleteAllowance = useCallback(
    async (idEntry: number): Promise<boolean> => {
      setError(null)
      setDeleting(true)
      try {
        await deleteAllowance(idEntry)
        if (onSuccess) {
          await onSuccess()
        }
        return true
      } catch (err) {
        if (err instanceof ApiError) {
          setError(err.message)
        } else {
          setError('Gagal menghapus entri jatah.')
        }
        return false
      } finally {
        setDeleting(false)
      }
    },
    [onSuccess],
  )

  return {
    submitting,
    deleting,
    error,
    clearError,
    submitTakeAllowance,
    submitUpdateAllowance,
    submitDeleteAllowance,
  }
}
