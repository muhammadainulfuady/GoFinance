import { useCallback, useState } from 'react'
import { ApiError } from '../api/client'
import { createTransaction, deleteTransaction, updateTransaction } from '../api/finance'
import type { InsufficientAllowanceDetails } from '../types/api'
import type { CreateTransactionRequest, UpdateTransactionRequest } from '../types/finance'

export interface UseTransactionActionsOptions {
  onSuccess?: () => void | Promise<void>
}

export function useTransactionActions(options: UseTransactionActionsOptions = {}) {
  const { onSuccess } = options
  const [submitting, setSubmitting] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [shortfallInfo, setShortfallInfo] = useState<InsufficientAllowanceDetails | null>(null)

  const clearError = useCallback(() => {
    setError(null)
    setShortfallInfo(null)
  }, [])

  const submitCreateTransaction = useCallback(
    async (payload: CreateTransactionRequest): Promise<boolean> => {
      setError(null)
      setShortfallInfo(null)
      setSubmitting(true)
      try {
        await createTransaction({
          type: payload.type,
          amount: payload.amount,
          note: payload.note.trim(),
        })
        if (onSuccess) {
          await onSuccess()
        }
        return true
      } catch (err) {
        if (err instanceof ApiError) {
          const shortfall = err.getInsufficientAllowance()
          if (shortfall) {
            setShortfallInfo(shortfall)
          }
          setError(err.message)
        } else {
          setError('Gagal mencatat transaksi harian.')
        }
        return false
      } finally {
        setSubmitting(false)
      }
    },
    [onSuccess],
  )

  const submitUpdateTransaction = useCallback(
    async (idTx: number, payload: UpdateTransactionRequest): Promise<boolean> => {
      setError(null)
      setShortfallInfo(null)
      setSubmitting(true)
      try {
        await updateTransaction(idTx, {
          amount: payload.amount,
          note: payload.note.trim(),
        })
        if (onSuccess) {
          await onSuccess()
        }
        return true
      } catch (err) {
        if (err instanceof ApiError) {
          const shortfall = err.getInsufficientAllowance()
          if (shortfall) {
            setShortfallInfo(shortfall)
          }
          setError(err.message)
        } else {
          setError('Gagal memperbarui transaksi.')
        }
        return false
      } finally {
        setSubmitting(false)
      }
    },
    [onSuccess],
  )

  const submitDeleteTransaction = useCallback(
    async (idTx: number): Promise<boolean> => {
      setError(null)
      setDeleting(true)
      try {
        await deleteTransaction(idTx)
        if (onSuccess) {
          await onSuccess()
        }
        return true
      } catch (err) {
        if (err instanceof ApiError) {
          setError(err.message)
        } else {
          setError('Gagal menghapus transaksi.')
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
    shortfallInfo,
    clearError,
    submitCreateTransaction,
    submitUpdateTransaction,
    submitDeleteTransaction,
  }
}
