import type { HealthResponseData } from '../types/api'
import type {
  AdjustWalletRequest,
  AdjustWalletResponseData,
  CloseTodayResponseData,
  CreateTransactionRequest,
  DashboardResponseData,
  DeleteAllowanceResponseData,
  DeleteTransactionResponseData,
  HistoryDetail,
  HistoryListResponseData,
  RecordTransactionResponseData,
  SavingsLedgerResponseData,
  TakeAllowanceRequest,
  TakeAllowanceResponseData,
  UpdateTransactionRequest,
  WalletMutationsResponseData,
} from '../types/finance'
import { apiFetch } from './client'

export function getHealth(): Promise<HealthResponseData> {
  return apiFetch<HealthResponseData>('/health', {
    skipAuth: true,
    skipUnauthorizedRedirect: true,
  })
}

export function getDashboard(): Promise<DashboardResponseData> {
  return apiFetch<DashboardResponseData>('/dashboard')
}

export function adjustWallet(payload: AdjustWalletRequest): Promise<AdjustWalletResponseData> {
  return apiFetch<AdjustWalletResponseData>('/wallet/adjust', {
    method: 'POST',
    body: payload,
  })
}

export function getWalletMutations(): Promise<WalletMutationsResponseData> {
  return apiFetch<WalletMutationsResponseData>('/wallet/mutations')
}

export function getSavingsLedger(): Promise<SavingsLedgerResponseData> {
  return apiFetch<SavingsLedgerResponseData>('/savings/ledger')
}

export function takeAllowance(payload: TakeAllowanceRequest): Promise<TakeAllowanceResponseData> {
  return apiFetch<TakeAllowanceResponseData>('/sessions/today/allowance', {
    method: 'POST',
    body: payload,
  })
}

export function updateAllowance(
  idEntry: number,
  payload: TakeAllowanceRequest,
): Promise<TakeAllowanceResponseData> {
  return apiFetch<TakeAllowanceResponseData>(`/sessions/today/allowance/${idEntry}`, {
    method: 'PUT',
    body: payload,
  })
}

export function deleteAllowance(idEntry: number): Promise<DeleteAllowanceResponseData> {
  return apiFetch<DeleteAllowanceResponseData>(`/sessions/today/allowance/${idEntry}`, {
    method: 'DELETE',
  })
}

export function createTransaction(
  payload: CreateTransactionRequest,
): Promise<RecordTransactionResponseData> {
  return apiFetch<RecordTransactionResponseData>('/sessions/today/transactions', {
    method: 'POST',
    body: payload,
  })
}

export function updateTransaction(
  idTransaction: number,
  payload: UpdateTransactionRequest,
): Promise<RecordTransactionResponseData> {
  return apiFetch<RecordTransactionResponseData>(`/sessions/today/transactions/${idTransaction}`, {
    method: 'PUT',
    body: payload,
  })
}

export function deleteTransaction(idTransaction: number): Promise<DeleteTransactionResponseData> {
  return apiFetch<DeleteTransactionResponseData>(`/sessions/today/transactions/${idTransaction}`, {
    method: 'DELETE',
  })
}

export function closeToday(): Promise<CloseTodayResponseData> {
  return apiFetch<CloseTodayResponseData>('/sessions/today/close', {
    method: 'POST',
  })
}

export function getHistory(): Promise<HistoryListResponseData> {
  return apiFetch<HistoryListResponseData>('/history')
}

export function getHistoryDetail(sessionDate: string): Promise<HistoryDetail> {
  return apiFetch<HistoryDetail>(`/history/${encodeURIComponent(sessionDate)}`)
}
