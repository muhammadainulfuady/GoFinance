import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { BiRefresh } from 'react-icons/bi'
import { AllowanceModal } from '../components/session/AllowanceModal'
import { AllowancePanel } from '../components/session/AllowancePanel'
import { CloseDayConfirmModal } from '../components/session/CloseDayConfirmModal'
import { TimelineList } from '../components/session/TimelineList'
import { TransactionModal } from '../components/session/TransactionModal'
import { Alert, Button, Card, ConfirmDialog } from '../components/ui'
import { AdjustSaldoModal } from '../components/wallet/AdjustSaldoModal'
import { SaldoCard } from '../components/wallet/SaldoCard'
import { TabunganCard } from '../components/wallet/TabunganCard'
import { useAllowanceActions } from '../hooks/useAllowanceActions'
import { useCloseSession } from '../hooks/useCloseSession'
import { useDashboard } from '../hooks/useDashboard'
import { useTransactionActions } from '../hooks/useTransactionActions'
import { useWalletActions } from '../hooks/useWalletActions'
import type { AllowanceEntry, DailyTransaction } from '../types/finance'
import { formatIDR, formatLocalDate } from '../utils/format'

type DeleteTarget =
  | { kind: 'ALLOWANCE'; entry: AllowanceEntry }
  | { kind: 'TRANSACTION'; tx: DailyTransaction }
  | null

export function DashboardPage() {
  const navigate = useNavigate()
  const {
    data,
    loading,
    error,
    autoClosedNotice,
    dismissAutoClosedNotice,
    refresh,
  } = useDashboard()

  const walletActions = useWalletActions({ onSuccess: refresh })
  const allowanceActions = useAllowanceActions({ onSuccess: refresh })
  const txActions = useTransactionActions({ onSuccess: refresh })
  const closeActions = useCloseSession({ onSuccess: refresh })

  const [adjustModalOpen, setAdjustModalOpen] = useState(false)

  const [allowanceModal, setAllowanceModal] = useState<{
    open: boolean
    mode: 'take' | 'adjust'
    entryId: number | null
    initialAmount: number
    initialNote: string
    nonce: number
  }>({
    open: false,
    mode: 'take',
    entryId: null,
    initialAmount: 0,
    initialNote: '',
    nonce: 0,
  })

  const [txModal, setTxModal] = useState<{
    open: boolean
    mode: 'create' | 'edit'
    tx: DailyTransaction | null
    nonce: number
  }>({
    open: false,
    mode: 'create',
    tx: null,
    nonce: 0,
  })

  const [closeModalOpen, setCloseModalOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<DeleteTarget>(null)

  if (loading && !data) {
    return (
      <div className="space-y-4" aria-busy="true">
        <Card variant="default" size="sm" className="py-8 text-center">
          <p className="text-sm font-semibold text-ink-secondary">
            Memuat Saldo Utama, Tabungan, dan sesi hari ini...
          </p>
        </Card>
      </div>
    )
  }

  if (error && !data) {
    return (
      <Alert
        variant="danger"
        size="sm"
        title="Gagal Memuat Beranda"
        message={error}
        action={
          <Button
            size="sm"
            variant="outline"
            leftIcon={<BiRefresh className="h-4 w-4" />}
            onClick={() => void refresh()}
          >
            Muat Ulang
          </Button>
        }
      />
    )
  }

  if (!data) {
    return null
  }

  const session = data.today_session
  const isSessionOpen = Boolean(session && session.status === 'OPEN')
  const primaryAllowanceEntry = session?.allowance_entries?.[0] ?? null

  const openTakeAllowance = () => {
    allowanceActions.clearError()
    setAllowanceModal((prev) => ({
      open: true,
      mode: 'take',
      entryId: null,
      initialAmount: 0,
      initialNote: '',
      nonce: prev.nonce + 1,
    }))
  }

  const openAdjustAllowance = (entry: AllowanceEntry | null, recommendedAmount?: number) => {
    if (!entry) {
      openTakeAllowance()
      return
    }
    allowanceActions.clearError()
    setAllowanceModal((prev) => ({
      open: true,
      mode: 'adjust',
      entryId: entry.id_allowance_entries,
      initialAmount: recommendedAmount ?? entry.amount,
      initialNote: entry.note,
      nonce: prev.nonce + 1,
    }))
  }

  const openCreateTx = () => {
    txActions.clearError()
    setTxModal((prev) => ({
      open: true,
      mode: 'create',
      tx: null,
      nonce: prev.nonce + 1,
    }))
  }

  const openEditTx = (tx: DailyTransaction) => {
    txActions.clearError()
    setTxModal((prev) => ({
      open: true,
      mode: 'edit',
      tx,
      nonce: prev.nonce + 1,
    }))
  }

  const handleShortcutAdjust = (recommendedTotal: number) => {
    setTxModal((prev) => ({ ...prev, open: false }))
    txActions.clearError()
    openAdjustAllowance(primaryAllowanceEntry, recommendedTotal)
  }

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return
    const ok =
      deleteTarget.kind === 'ALLOWANCE'
        ? await allowanceActions.submitDeleteAllowance(deleteTarget.entry.id_allowance_entries)
        : await txActions.submitDeleteTransaction(deleteTarget.tx.id_daily_transactions)

    if (ok) {
      setDeleteTarget(null)
    }
  }

  const deleteError =
    deleteTarget?.kind === 'ALLOWANCE' ? allowanceActions.error : txActions.error

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-2">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight text-ink sm:text-3xl">Hari Ini</h1>
          <p className="text-xs font-medium text-ink-secondary sm:text-sm">
            {formatLocalDate(data.today_date, data.active_timezone)} ({data.active_timezone})
          </p>
        </div>
      </div>

      {autoClosedNotice ? (
        <Alert
          variant="info"
          size="sm"
          title="Penutupan Otomatis 00:00 Dijalankan"
          message={`Sesi tanggal ${formatLocalDate(autoClosedNotice.session_date, data.active_timezone)} telah ditutup otomatis pukul 00:00 dan sisa jatah ${formatIDR(autoClosedNotice.swept_to_savings)} dipindahkan ke Tabungan.`}
          action={
            <Button size="sm" variant="outline" onClick={dismissAutoClosedNotice}>
              Mengerti
            </Button>
          }
        />
      ) : null}

      {error ? (
        <Alert
          variant="warning"
          size="sm"
          message={error}
          action={
            <Button size="sm" variant="outline" onClick={() => void refresh()}>
              Segarkan Data
            </Button>
          }
        />
      ) : null}

      <div className="grid gap-5 lg:grid-cols-[minmax(0,1.08fr)_minmax(0,0.92fr)] lg:items-start">
        <div className="min-w-0 space-y-5">
          <div className="grid gap-4 sm:grid-cols-2">
            <SaldoCard
              mainBalance={data.wallet.main_balance}
              onOpenAdjust={() => {
                walletActions.clearAdjustError()
                setAdjustModalOpen(true)
              }}
              onOpenMutations={() => navigate('/mutasi?tab=saldo')}
            />

            <TabunganCard
              savingsBalance={data.wallet.savings_balance}
              onOpenLedger={() => navigate('/mutasi?tab=tabungan')}
            />
          </div>

          <AllowancePanel
            session={session}
            todayDate={data.today_date}
            activeTimezone={data.active_timezone}
            onTakeAllowance={openTakeAllowance}
            onAdjustAllowance={() => openAdjustAllowance(primaryAllowanceEntry)}
            onAddTransaction={openCreateTx}
            onRequestCloseDay={() => {
              closeActions.clearError()
              setCloseModalOpen(true)
            }}
          />
        </div>

        <div className="min-w-0">
          <TimelineList
            allowanceEntries={session?.allowance_entries ?? []}
            transactions={session?.transactions ?? []}
            isSessionOpen={isSessionOpen}
            activeTimezone={data.active_timezone}
            onEditAllowance={(entry) => openAdjustAllowance(entry)}
            onDeleteAllowance={(entry) => {
              allowanceActions.clearError()
              setDeleteTarget({ kind: 'ALLOWANCE', entry })
            }}
            onEditTransaction={openEditTx}
            onDeleteTransaction={(tx) => {
              txActions.clearError()
              setDeleteTarget({ kind: 'TRANSACTION', tx })
            }}
          />
        </div>
      </div>

      <AdjustSaldoModal
        open={adjustModalOpen}
        mainBalance={data.wallet.main_balance}
        loading={walletActions.adjusting}
        error={walletActions.adjustError}
        onSubmit={walletActions.submitAdjust}
        onClose={() => setAdjustModalOpen(false)}
      />

      <AllowanceModal
        key={`allow-modal-${allowanceModal.nonce}`}
        open={allowanceModal.open}
        mode={allowanceModal.mode}
        mainBalance={data.wallet.main_balance}
        currentAllowance={session?.total_allowance ?? 0}
        initialAmount={allowanceModal.initialAmount}
        initialNote={allowanceModal.initialNote}
        loading={allowanceActions.submitting}
        error={allowanceActions.error}
        onSubmit={(payload) =>
          allowanceModal.mode === 'take' || !allowanceModal.entryId
            ? allowanceActions.submitTakeAllowance(payload)
            : allowanceActions.submitUpdateAllowance(allowanceModal.entryId, payload)
        }
        onClose={() => setAllowanceModal((prev) => ({ ...prev, open: false }))}
      />

      <TransactionModal
        key={`tx-modal-${txModal.nonce}`}
        open={txModal.open}
        mode={txModal.mode}
        remainingAllowance={session?.remaining_allowance ?? 0}
        totalAllowance={session?.total_allowance ?? 0}
        initialType={txModal.tx?.type ?? 'EXPENSE'}
        initialAmount={txModal.tx?.amount ?? 0}
        initialNote={txModal.tx?.note ?? ''}
        loading={txActions.submitting}
        error={txActions.error}
        shortfallInfo={txActions.shortfallInfo}
        onShortcutAdjustAllowance={handleShortcutAdjust}
        onSubmitCreate={txActions.submitCreateTransaction}
        onSubmitUpdate={(payload) =>
          txModal.tx
            ? txActions.submitUpdateTransaction(txModal.tx.id_daily_transactions, payload)
            : Promise.resolve(false)
        }
        onClose={() => setTxModal((prev) => ({ ...prev, open: false }))}
      />

      <CloseDayConfirmModal
        open={closeModalOpen}
        remainingAllowance={session?.remaining_allowance ?? 0}
        loading={closeActions.closing}
        error={closeActions.error}
        onConfirm={async () => {
          const ok = await closeActions.submitCloseToday()
          if (ok) {
            setCloseModalOpen(false)
          }
        }}
        onClose={() => setCloseModalOpen(false)}
      />

      <ConfirmDialog
        open={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        onConfirm={() => void handleConfirmDelete()}
        variant="danger"
        loading={allowanceActions.deleting || txActions.deleting}
        title={deleteTarget?.kind === 'ALLOWANCE' ? 'Hapus Jatah Harian?' : 'Hapus Transaksi?'}
        message={
          deleteError
            ? deleteError
            : deleteTarget?.kind === 'ALLOWANCE'
              ? `Jatah sebesar ${formatIDR(deleteTarget.entry.amount)} akan dihapus dan dikembalikan ke Saldo Utama (hanya bila belum terpakai oleh transaksi).`
              : deleteTarget
                ? `Item "${deleteTarget.tx.note || (deleteTarget.tx.type === 'MANUAL_SAVING' ? 'Nabung manual' : 'Pengeluaran')}" sebesar ${formatIDR(deleteTarget.tx.amount)} akan dihapus dan saldo disinkronkan ulang.`
                : ''
        }
        confirmLabel="Ya, Hapus"
      />
    </div>
  )
}
