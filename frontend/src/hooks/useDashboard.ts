import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../api/client'
import { getDashboard } from '../api/finance'
import type { AutoClosedNotice, DashboardResponseData } from '../types/finance'

export function useDashboard() {
  const [data, setData] = useState<DashboardResponseData | null>(null)
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [autoClosedNotice, setAutoClosedNotice] = useState<AutoClosedNotice | null>(null)

  const fetchDashboard = useCallback(async (silent = false) => {
    if (silent) {
      setRefreshing(true)
    } else {
      setLoading(true)
    }
    setError(null)
    try {
      const res = await getDashboard()
      setData(res)
      if (res.last_auto_closed) {
        setAutoClosedNotice(res.last_auto_closed)
      }
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message)
      } else {
        setError('Gagal memuat data dashboard. Periksa koneksi ke backend.')
      }
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }, [])

  useEffect(() => {
    let active = true
    const run = async () => {
      try {
        const res = await getDashboard()
        if (!active) return
        setData(res)
        if (res.last_auto_closed) {
          setAutoClosedNotice(res.last_auto_closed)
        }
      } catch (err) {
        if (!active) return
        if (err instanceof ApiError) {
          setError(err.message)
        } else {
          setError('Gagal memuat data dashboard. Periksa koneksi ke backend.')
        }
      } finally {
        if (active) {
          setLoading(false)
        }
      }
    }
    void run()

    const handleVisibility = () => {
      if (document.visibilityState === 'visible') {
        void fetchDashboard(true)
      }
    }
    document.addEventListener('visibilitychange', handleVisibility)

    return () => {
      active = false
      document.removeEventListener('visibilitychange', handleVisibility)
    }
  }, [fetchDashboard])

  const refresh = useCallback(() => fetchDashboard(true), [fetchDashboard])

  const dismissAutoClosedNotice = useCallback(() => {
    setAutoClosedNotice(null)
  }, [])

  return {
    data,
    loading,
    refreshing,
    error,
    autoClosedNotice,
    dismissAutoClosedNotice,
    refresh,
  }
}
