import type {
  AllowanceBelowSpentDetails,
  ApiErrorCode,
  ApiErrorData,
  ApiResponse,
  InsufficientAllowanceDetails,
  InsufficientMainBalanceDetails,
} from '../types/api'
import { getClientTimezone } from '../utils/timezone'

export const API_BASE_URL = (
  import.meta.env.VITE_API_BASE_URL?.trim() || 'http://localhost:8080/api/v1'
).replace(/\/+$/, '')

export const API_ORIGIN = API_BASE_URL.replace(/\/api\/v1$/, '')

export function resolveAssetUrl(path?: string | null): string | null {
  const trimmed = path?.trim()
  if (!trimmed) {
    return null
  }
  if (/^https?:\/\//i.test(trimmed) || trimmed.startsWith('data:') || trimmed.startsWith('blob:')) {
    return trimmed
  }
  const normalized = trimmed.startsWith('/') ? trimmed : `/${trimmed}`
  return `${API_ORIGIN}${normalized}`
}

export const TOKEN_STORAGE_KEY = 'gofinance_token'
export const USER_STORAGE_KEY = 'gofinance_user'

type UnauthorizedHandler = () => void

let onUnauthorizedCallback: UnauthorizedHandler | null = null

export function registerUnauthorizedHandler(handler: UnauthorizedHandler | null): void {
  onUnauthorizedCallback = handler
}

export function getStoredToken(): string | null {
  try {
    return window.localStorage.getItem(TOKEN_STORAGE_KEY)
  } catch {
    return null
  }
}

export function setStoredToken(token: string): void {
  try {
    window.localStorage.setItem(TOKEN_STORAGE_KEY, token)
  } catch {
    // Ignore storage failures in restricted browser contexts.
  }
}

export function clearStoredAuth(): void {
  try {
    window.localStorage.removeItem(TOKEN_STORAGE_KEY)
    window.localStorage.removeItem(USER_STORAGE_KEY)
  } catch {
    // Ignore storage failures in restricted browser contexts.
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function asNumber(value: unknown): number | null {
  return typeof value === 'number' && Number.isFinite(value) ? value : null
}

function parseApiErrorData(rawData: unknown): {
  errorCode: ApiErrorCode | string | null
  details: Record<string, unknown> | null
} {
  if (!isRecord(rawData)) {
    return { errorCode: null, details: null }
  }
  const errorCode = typeof rawData.error_code === 'string' ? rawData.error_code : null
  const details = isRecord(rawData.details) ? rawData.details : null
  return { errorCode, details }
}

export class ApiError extends Error {
  readonly code: number
  readonly errorCode: ApiErrorCode | string | null
  readonly details: Record<string, unknown> | null
  readonly rawData: unknown

  constructor(code: number, message: string, rawData: unknown = null) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.rawData = rawData
    const parsed = parseApiErrorData(rawData)
    this.errorCode = parsed.errorCode
    this.details = parsed.details
  }

  getInsufficientAllowance(): InsufficientAllowanceDetails | null {
    if (this.errorCode !== 'INSUFFICIENT_ALLOWANCE' || !this.details) {
      return null
    }
    const remaining = asNumber(this.details.remaining_allowance)
    const requested = asNumber(this.details.requested_amount)
    const shortfall = asNumber(this.details.shortfall)
    if (remaining === null || requested === null || shortfall === null) {
      return null
    }
    return {
      remaining_allowance: remaining,
      requested_amount: requested,
      shortfall,
    }
  }

  getInsufficientMainBalance(): InsufficientMainBalanceDetails | null {
    if (this.errorCode !== 'INSUFFICIENT_MAIN_BALANCE' || !this.details) {
      return null
    }
    const mainBalance = asNumber(this.details.main_balance)
    const requested = asNumber(this.details.requested_amount)
    if (mainBalance === null || requested === null) {
      return null
    }
    return {
      main_balance: mainBalance,
      requested_amount: requested,
    }
  }

  getAllowanceBelowSpent(): AllowanceBelowSpentDetails | null {
    if (this.errorCode !== 'ALLOWANCE_BELOW_SPENT' || !this.details) {
      return null
    }
    const totalAllowance = asNumber(this.details.total_allowance)
    const totalSpent = asNumber(this.details.total_spent)
    const requestedTotal = asNumber(this.details.requested_total_allowance)
    if (totalAllowance === null || totalSpent === null || requestedTotal === null) {
      return null
    }
    return {
      total_allowance: totalAllowance,
      total_spent: totalSpent,
      requested_total_allowance: requestedTotal,
    }
  }

  getFieldErrors(): Record<string, string> {
    if (this.errorCode !== 'VALIDATION_ERROR' || !this.details) {
      return {}
    }
    const result: Record<string, string> = {}
    for (const [key, val] of Object.entries(this.details)) {
      if (typeof val === 'string' && val.trim()) {
        result[key] = val
      }
    }
    return result
  }
}

export interface ApiRequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
  token?: string | null
  skipAuth?: boolean
  skipUnauthorizedRedirect?: boolean
  headers?: Record<string, string>
  signal?: AbortSignal
}

export async function apiFetch<T>(path: string, options: ApiRequestOptions = {}): Promise<T> {
  const normalizedPath = path.startsWith('/') ? path : `/${path}`
  const url = `${API_BASE_URL}${normalizedPath}`

  const headers: Record<string, string> = {
    Accept: 'application/json',
    'X-Timezone': getClientTimezone(),
    ...options.headers,
  }

  let bodyPayload: BodyInit | undefined
  if (options.body !== undefined) {
    if (options.body instanceof FormData) {
      bodyPayload = options.body
    } else {
      if (!headers['Content-Type']) {
        headers['Content-Type'] = 'application/json'
      }
      bodyPayload = typeof options.body === 'string' ? options.body : JSON.stringify(options.body)
    }
  }

  if (!options.skipAuth) {
    const token = options.token ?? getStoredToken()
    if (token) {
      headers.Authorization = `Bearer ${token}`
    }
  }

  let response: Response
  try {
    response = await fetch(url, {
      method: options.method ?? 'GET',
      headers,
      body: bodyPayload,
      signal: options.signal,
    })
  } catch {
    throw new ApiError(0, 'Tidak dapat terhubung ke server backend. Pastikan server sedang berjalan.')
  }

  let parsedEnvelope: ApiResponse<T | ApiErrorData> | null = null
  try {
    parsedEnvelope = (await response.json()) as ApiResponse<T | ApiErrorData>
  } catch {
    if (!response.ok) {
      throw new ApiError(response.status, `Permintaan gagal (${response.status}).`)
    }
    throw new ApiError(response.status, 'Respons server tidak valid.')
  }

  if (!response.ok || parsedEnvelope.status === 'error') {
    if (response.status === 401 && !options.skipUnauthorizedRedirect) {
      clearStoredAuth()
      if (onUnauthorizedCallback) {
        onUnauthorizedCallback()
      } else if (typeof window !== 'undefined' && window.location.pathname !== '/login') {
        window.location.assign('/login')
      }
    }

    throw new ApiError(
      parsedEnvelope.code ?? response.status,
      parsedEnvelope.message || 'Permintaan gagal diproses.',
      parsedEnvelope.data ?? null,
    )
  }

  return parsedEnvelope.data as T
}
