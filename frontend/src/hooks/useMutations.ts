import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../api/client'
import { getSavingsLedger, getWalletMutations } from '../api/finance'
import type { SavingsLedgerItem, WalletMutationItem } from '../types/finance'

export type MutationKind = 'saldo' | 'tabungan'

export interface UseMutationsState {
  mainBalance: number
  walletItems: WalletMutationItem[]
  savingsBalance: number
  savingsItems: SavingsLedgerItem[]
  loading: boolean
  error: string | null
  refresh: () => Promise<void>
}

export function useMutations(): UseMutationsState {
  const [mainBalance, setMainBalance] = useState(0)
  const [walletItems, setWalletItems] = useState<WalletMutationItem[]>([])
  const [savingsBalance, setSavingsBalance] = useState(0)
  const [savingsItems, setSavingsItems] = useState<SavingsLedgerItem[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const refresh = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const [walletRes, savingsRes] = await Promise.all([
        getWalletMutations(),
        getSavingsLedger(),
      ])
      setMainBalance(walletRes.main_balance)
      setWalletItems(walletRes.items ?? [])
      setSavingsBalance(savingsRes.savings_balance)
      setSavingsItems(savingsRes.items ?? [])
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message)
      } else {
        setError('Gagal memuat data mutasi. Periksa koneksi ke server.')
      }
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    let active = true
    Promise.all([getWalletMutations(), getSavingsLedger()])
      .then(([walletRes, savingsRes]) => {
        if (!active) return
        setMainBalance(walletRes.main_balance)
        setWalletItems(walletRes.items ?? [])
        setSavingsBalance(savingsRes.savings_balance)
        setSavingsItems(savingsRes.items ?? [])
        setError(null)
      })
      .catch((err: unknown) => {
        if (!active) return
        if (err instanceof ApiError) {
          setError(err.message)
        } else {
          setError('Gagal memuat data mutasi. Periksa koneksi ke server.')
        }
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  return {
    mainBalance,
    walletItems,
    savingsBalance,
    savingsItems,
    loading,
    error,
    refresh,
  }
}
