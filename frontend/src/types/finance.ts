export type MutationType = 'TOPUP' | 'DEDUCT' | 'ALLOWANCE_OUT' | 'ALLOWANCE_REFUND'
export type AdjustWalletType = 'TOPUP' | 'DEDUCT'
export type SavingsSource = 'MANUAL_SAVING' | 'AUTO_SWEEP' | 'SAVING_EDIT_ADJUSTMENT'
export type SessionStatus = 'OPEN' | 'CLOSED_MANUAL' | 'CLOSED_AUTO'
export type TransactionType = 'EXPENSE' | 'MANUAL_SAVING'

export interface User {
  id_users: number
  name: string
  email: string
  avatar_url: string | null
  timezone: string
}

export interface ProfileData extends User {
  created_at: string
  updated_at: string
}

export interface UpdateProfileRequest {
  name: string
  email: string
}

export interface ChangePasswordRequest {
  current_password: string
  new_password: string
}

export interface AvatarResponseData {
  avatar_url: string | null
}

export interface RegisterRequest {
  name: string
  email: string
  password: string
}

export interface RegisterResponseData extends User {
  created_at: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface LoginResponseData {
  token: string
  token_type: string
  expires_at: string
  user: User
}

export interface WalletSummary {
  main_balance: number
  savings_balance: number
}

export interface AdjustWalletRequest {
  type: AdjustWalletType
  amount: number
  note: string
}

export interface AdjustMutation {
  id_wallet_mutations: number
  type: MutationType
  amount: number
  balance_after: number
  note: string
  occurred_at: string
}

export interface AdjustWalletResponseData {
  main_balance: number
  mutation: AdjustMutation
}

export interface WalletMutationItem {
  id_wallet_mutations: number
  id_daily_sessions: number | null
  type: MutationType
  amount: number
  balance_after: number
  note: string
  occurred_at: string
}

export interface WalletMutationsResponseData {
  main_balance: number
  items: WalletMutationItem[]
}

export interface SavingsLedgerItem {
  id_savings_ledger: number
  id_daily_sessions: number
  id_daily_transactions: number | null
  source: SavingsSource
  amount: number
  balance_after: number
  note: string
  occurred_at: string
}

export interface SavingsLedgerResponseData {
  savings_balance: number
  items: SavingsLedgerItem[]
}

export interface TakeAllowanceRequest {
  amount: number
  note: string
}

export interface AllowanceEntry {
  id_allowance_entries: number
  amount: number
  note: string
  occurred_at: string
}

export interface SessionSummary {
  id_daily_sessions: number
  session_date: string
  status: SessionStatus
  total_allowance: number
  total_expense: number
  total_manual_saving: number
  remaining_allowance: number
}

export interface TakeAllowanceResponseData {
  main_balance: number
  entry: AllowanceEntry
  session: SessionSummary
}

export interface DeleteAllowanceResponseData {
  deleted_id: number
  main_balance: number
  session: SessionSummary
}

export interface CreateTransactionRequest {
  type: TransactionType
  amount: number
  note: string
}

export interface UpdateTransactionRequest {
  amount: number
  note: string
}

export interface DailyTransaction {
  id_daily_transactions: number
  type: TransactionType
  amount: number
  note: string
  occurred_at: string
}

export interface RecordTransactionResponseData {
  savings_balance: number
  transaction: DailyTransaction
  session: SessionSummary
}

export interface DeleteTransactionResponseData {
  deleted_id: number
  savings_balance: number
  session: SessionSummary
}

export interface ClosedSessionDetail {
  id_daily_sessions: number
  session_date: string
  timezone: string
  status: SessionStatus
  total_allowance: number
  total_expense: number
  total_manual_saving: number
  remaining_allowance: number
  swept_to_savings: number
  closed_at: string
}

export interface CloseTodayResponseData {
  savings_balance: number
  session: ClosedSessionDetail
}

export interface AutoClosedNotice {
  session_date: string
  swept_to_savings: number
  closed_at: string
}

export interface DailySession {
  id_daily_sessions: number
  session_date: string
  timezone: string
  status: SessionStatus
  total_allowance: number
  total_expense: number
  total_manual_saving: number
  remaining_allowance: number
  swept_to_savings: number
  closed_at: string | null
  allowance_entries: AllowanceEntry[]
  transactions: DailyTransaction[]
}

export interface DashboardResponseData {
  active_timezone: string
  today_date: string
  server_time_utc: string
  wallet: WalletSummary
  last_auto_closed: AutoClosedNotice | null
  today_session: DailySession | null
}

export interface HistorySummary {
  id_daily_sessions: number
  session_date: string
  timezone: string
  status: SessionStatus
  total_allowance: number
  total_expense: number
  total_manual_saving: number
  swept_to_savings: number
  total_saved_today: number
  closed_at: string | null
}

export interface HistoryListResponseData {
  items: HistorySummary[]
}

export interface HistorySessionDetail {
  id_daily_sessions: number
  session_date: string
  timezone: string
  status: SessionStatus
  total_allowance: number
  total_expense: number
  total_manual_saving: number
  remaining_allowance: number
  swept_to_savings: number
  total_saved_today: number
  closed_at: string | null
}

export interface HistorySavingsLedgerItem {
  id_savings_ledger: number
  source: SavingsSource
  amount: number
  balance_after: number
  note: string
  occurred_at: string
}

export interface HistoryDetail {
  session: HistorySessionDetail
  allowance_entries: AllowanceEntry[]
  transactions: DailyTransaction[]
  savings_ledger: HistorySavingsLedgerItem[]
}
