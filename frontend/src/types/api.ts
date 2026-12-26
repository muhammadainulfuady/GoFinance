export interface ApiResponse<T> {
  code: number
  status: 'OK' | 'error'
  message: string
  data: T | null
}

export type ApiErrorCode =
  | 'INVALID_JSON'
  | 'UNAUTHORIZED'
  | 'INVALID_CREDENTIALS'
  | 'NOT_FOUND'
  | 'EMAIL_ALREADY_EXISTS'
  | 'NO_ACTIVE_SESSION'
  | 'ALLOWANCE_ALREADY_TAKEN'
  | 'SESSION_ALREADY_CLOSED'
  | 'VALIDATION_ERROR'
  | 'INSUFFICIENT_MAIN_BALANCE'
  | 'INSUFFICIENT_ALLOWANCE'
  | 'ALLOWANCE_BELOW_SPENT'

export interface InsufficientAllowanceDetails {
  remaining_allowance: number
  requested_amount: number
  shortfall: number
}

export interface InsufficientMainBalanceDetails {
  main_balance: number
  requested_amount: number
}

export interface AllowanceBelowSpentDetails {
  total_allowance: number
  total_spent: number
  requested_total_allowance: number
}

export interface ApiErrorData {
  error_code: ApiErrorCode | string
  details?: Record<string, unknown>
}

export interface HealthResponseData {
  database: string
  service: string
}
