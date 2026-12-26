import { useCallback, useState } from 'react'
import { ApiError } from '../api/client'
import { adjustWallet, getSavingsLedger, getWalletMutations } from '../api/finance'
import type {
  AdjustWalletRequest,
  SavingsLedgerItem,
  WalletMutationItem,
} from '../types/finance'

export interface UseWalletActionsOptions {
  onSuccess?: () => void | Promise<void>
}

export function useWalletActions(options: UseWalletActionsOptions = {}) {
  const { onSuccess } = options

  const [adjusting, setAdjusting] = useState(false)
  const [adjustError, setAdjustError] = useState<string | null>(null)

  const [mutations, setMutations] = useState<WalletMutationItem[]>([])
  const [mutationsLoading, setMutationsLoading] = useState(false)
  const [mutationsError, setMutationsError] = useState<string | null>(null)

  const [savingsItems, setSavingsItems] = useState<SavingsLedgerItem[]>([])
  const [savingsLoading, setSavingsLoading] = useState(false)
  const [savingsError, setSavingsError] = useState<string | null>(null)

  const clearAdjustError = useCallback(() => {
    setAdjustError(null)
  }, [])

  const submitAdjust = useCallback(
    async (payload: AdjustWalletRequest): Promise<boolean> => {
      setAdjustError(null)
      setAdjusting(true)
      try {
        await adjustWallet({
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
          setAdjustError(err.message)
        } else {
          setAdjustError('Gagal memperbarui Saldo Utama. Coba lagi.')
        }
        return false
      } finally {
        setAdjusting(false)
      }
    },
    [onSuccess],
  )

  const loadMutations = useCallback(async () => {
    setMutationsLoading(true)
    setMutationsError(null)
    try {
      const data = await getWalletMutations()
      setMutations(data.items ?? [])
    } catch (err) {
      if (err instanceof ApiError) {
        setMutationsError(err.message)
      } else {
        setMutationsError('Gagal memuat riwayat mutasi Saldo Utama.')
      }
    } finally {
      setMutationsLoading(false)
    }
  }, [])

  const loadSavingsLedger = useCallback(async () => {
    setSavingsLoading(true)
    setSavingsError(null)
    try {
      const data = await getSavingsLedger()
      setSavingsItems(data.items ?? [])
    } catch (err) {
      if (err instanceof ApiError) {
        setSavingsError(err.message)
      } else {
        setSavingsError('Gagal memuat riwayat dana masuk Tabungan.')
      }
    } finally {
      setSavingsLoading(false)
    }
  }, [])

  return {
    adjusting,
    adjustError,
    clearAdjustError,
    submitAdjust,
    mutations,
    mutationsLoading,
    mutationsError,
    loadMutations,
    savingsItems,
    savingsLoading,
    savingsError,
    loadSavingsLedger,
  }
}
