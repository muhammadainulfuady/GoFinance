import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../api/client'
import { getHistory, getHistoryDetail } from '../api/finance'
import type { HistoryDetail, HistorySummary } from '../types/finance'

export function useHistory() {
  const [items, setItems] = useState<HistorySummary[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const refresh = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await getHistory()
      setItems(data.items ?? [])
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message)
      } else {
        setError('Gagal memuat daftar riwayat harian.')
      }
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    let active = true
    const run = async () => {
      try {
        const data = await getHistory()
        if (!active) return
        setItems(data.items ?? [])
      } catch (err) {
        if (!active) return
        if (err instanceof ApiError) {
          setError(err.message)
        } else {
          setError('Gagal memuat daftar riwayat harian.')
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
  }, [])

  return { items, loading, error, refresh }
}

export function useHistoryDetail(sessionDate: string | undefined) {
  const [detail, setDetail] = useState<HistoryDetail | null>(null)
  const [loading, setLoading] = useState(true)
  const [notFound, setNotFound] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const refresh = useCallback(async () => {
    if (!sessionDate) {
      setNotFound(true)
      setLoading(false)
      return
    }
    setLoading(true)
    setNotFound(false)
    setError(null)
    try {
      const data = await getHistoryDetail(sessionDate)
      setDetail(data)
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.code === 404) {
          setNotFound(true)
        } else {
          setError(err.message)
        }
      } else {
        setError('Gagal memuat detail riwayat.')
      }
    } finally {
      setLoading(false)
    }
  }, [sessionDate])

  useEffect(() => {
    let active = true
    const run = async () => {
      if (!sessionDate) {
        if (active) {
          setNotFound(true)
          setLoading(false)
        }
        return
      }
      try {
        const data = await getHistoryDetail(sessionDate)
        if (!active) return
        setDetail(data)
        setNotFound(false)
        setError(null)
      } catch (err) {
        if (!active) return
        if (err instanceof ApiError) {
          if (err.code === 404) {
            setNotFound(true)
          } else {
            setError(err.message)
          }
        } else {
          setError('Gagal memuat detail riwayat.')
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
  }, [sessionDate])

  return { detail, loading, notFound, error, refresh }
}
