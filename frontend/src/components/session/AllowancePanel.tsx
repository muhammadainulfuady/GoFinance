import {
  BiCalendar,
  BiCheckCircle,
  BiLockAlt,
  BiPlus,
  BiSliderAlt,
  BiTimeFive,
  BiWallet,
} from 'react-icons/bi'
import type { DailySession } from '../../types/finance'
import { formatIDR, formatLocalDate, formatLocalTime, getNextLocalDate } from '../../utils/format'
import { formatTimezoneLabel } from '../../utils/timezone'
import { Badge, Button, Card, EmptyState, InfoTooltip, ProgressBar } from '../ui'
import type { ProgressBarTone } from '../ui'

export interface AllowancePanelProps {
  session: DailySession | null
  todayDate: string
  activeTimezone: string
  onTakeAllowance: () => void
  onAdjustAllowance: () => void
  onAddTransaction: () => void
  onRequestCloseDay: () => void
}

export function AllowancePanel({
  session,
  todayDate,
  activeTimezone,
  onTakeAllowance,
  onAdjustAllowance,
  onAddTransaction,
  onRequestCloseDay,
}: AllowancePanelProps) {
  const hasActiveAllowance = Boolean(
    session && session.status === 'OPEN' && session.allowance_entries.length > 0,
  )

  if (!session || (session.status === 'OPEN' && !hasActiveAllowance)) {
    return (
      <Card variant="default" size="sm" className="space-y-3.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <p className="text-xs font-bold uppercase tracking-wide text-brand">Jatah Hari Ini</p>
            <p className="text-sm font-bold text-ink">{formatLocalDate(todayDate, activeTimezone)}</p>
          </div>
          <Badge variant="neutral" size="sm">
            Belum Diambil
          </Badge>
        </div>

        <EmptyState
          size="sm"
          icon={<BiCalendar className="h-5 w-5" />}
          title="Belum ada jatah hari ini"
          description="Ambil jatah harian 1 kali dari Saldo Utama untuk membuka sesi hari ini dan mulai mencatat pengeluaran atau nabung."
          action={
            <Button
              variant="primary"
              size="sm"
              leftIcon={<BiWallet className="h-4 w-4" />}
              onClick={onTakeAllowance}
            >
              Ambil Jatah Hari Ini
            </Button>
          }
        />
      </Card>
    )
  }

  const spent = session.total_expense + session.total_manual_saving
  const usageRatio = session.total_allowance > 0 ? spent / session.total_allowance : 0
  const progressTone: ProgressBarTone =
    usageRatio >= 1 ? 'danger' : usageRatio >= 0.75 ? 'warning' : 'default'

  if (session.status !== 'OPEN') {
    const isAuto = session.status === 'CLOSED_AUTO'
    const tzShort = formatTimezoneLabel(activeTimezone)
    const nextDateLabel = formatLocalDate(getNextLocalDate(session.session_date), activeTimezone)
    return (
      <Card variant="default" size="sm" className="space-y-3.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <p className="text-xs font-bold uppercase tracking-wide text-ink-secondary">
              Jatah Hari Ini
            </p>
            <p className="text-sm font-bold text-ink">
              {formatLocalDate(session.session_date, activeTimezone)}
            </p>
          </div>
          <Badge
            variant={isAuto ? 'warning' : 'success'}
            size="sm"
            icon={<BiLockAlt className="h-3.5 w-3.5" />}
          >
            {isAuto ? 'Selesai Auto 00:00' : 'Selesai Manual'}
          </Badge>
        </div>

        <div className="clay-inset space-y-3 rounded-2xl p-4">
          <div className="flex items-center justify-between gap-2">
            <span className="text-xs font-semibold text-ink-secondary">Sisa Masuk Tabungan</span>
            <span className="text-lg font-extrabold text-savings-text tabular-nums">
              {formatIDR(session.swept_to_savings)}
            </span>
          </div>

          <div className="grid grid-cols-3 gap-2 border-t border-border-subtle pt-3 text-center">
            <div>
              <p className="text-[11px] font-semibold text-ink-secondary">Jatah</p>
              <p className="mt-0.5 text-xs font-extrabold text-ink tabular-nums sm:text-sm">
                {formatIDR(session.total_allowance)}
              </p>
            </div>
            <div>
              <p className="text-[11px] font-semibold text-ink-secondary">Pengeluaran</p>
              <p className="mt-0.5 text-xs font-extrabold text-danger-text tabular-nums sm:text-sm">
                {formatIDR(session.total_expense)}
              </p>
            </div>
            <div>
              <p className="text-[11px] font-semibold text-ink-secondary">Nabung</p>
              <p className="mt-0.5 text-xs font-extrabold text-savings-text tabular-nums sm:text-sm">
                {formatIDR(session.total_manual_saving)}
              </p>
            </div>
          </div>
        </div>

        <p className="flex items-start gap-2 text-xs leading-relaxed text-ink-secondary">
          <BiTimeFive className="mt-0.5 h-4 w-4 shrink-0 text-brand" aria-hidden="true" />
          <span>
            Sesi hari ini terkunci
            {session.closed_at
              ? ` sejak pukul ${formatLocalTime(session.closed_at, activeTimezone)} ${tzShort}`
              : ''}
            . Jatah harian baru bisa diambil lagi besok, {nextDateLabel} pukul 00:00 {tzShort}.
          </span>
        </p>
      </Card>
    )
  }

  return (
    <Card variant="default" size="sm" className="space-y-3.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <p className="text-xs font-bold uppercase tracking-wide text-brand">Jatah Hari Ini</p>
            <p className="text-sm font-bold text-ink">
              {formatLocalDate(session.session_date, activeTimezone)}
            </p>
          </div>
          <div className="flex items-center gap-2">
            <Badge variant="info" size="sm">
              Berjalan
            </Badge>
            <InfoTooltip
              size="sm"
              tone="brand"
              title="Aturan Jatah Harian"
              label="Info Jatah Hari Ini"
              content="Pengeluaran dan Nabung Manual tidak boleh melebihi sisa jatah. Saat ditutup manual atau pukul 00:00, seluruh sisa jatah otomatis masuk ke Tabungan."
            />
          </div>
        </div>

      <div className="space-y-2">
        <p className="text-xs font-semibold text-ink-secondary">Sisa Jatah Tersedia</p>
        <p className="text-2xl font-extrabold tracking-tight text-ink tabular-nums sm:text-3xl">
          {formatIDR(session.remaining_allowance)}
        </p>

        <div className="space-y-1.5 pt-1">
          <div className="flex items-center justify-between text-xs font-semibold text-ink-secondary tabular-nums">
            <span>Terpakai {formatIDR(spent)}</span>
            <span>Total Jatah {formatIDR(session.total_allowance)}</span>
          </div>
          <ProgressBar
            value={spent}
            max={session.total_allowance}
            tone={progressTone}
            size="sm"
            label="Progres pemakaian jatah hari ini"
          />
        </div>
      </div>

      <div className="clay-inset grid grid-cols-3 gap-2 rounded-2xl p-2.5 text-center">
        <div>
          <p className="text-[11px] font-semibold text-ink-secondary">Jatah</p>
          <p className="mt-0.5 text-xs font-extrabold text-ink tabular-nums sm:text-sm">
            {formatIDR(session.total_allowance)}
          </p>
        </div>
        <div>
          <p className="text-[11px] font-semibold text-ink-secondary">Jajan</p>
          <p className="mt-0.5 text-xs font-extrabold text-danger-text tabular-nums sm:text-sm">
            {formatIDR(session.total_expense)}
          </p>
        </div>
        <div>
          <p className="text-[11px] font-semibold text-ink-secondary">Nabung</p>
          <p className="mt-0.5 text-xs font-extrabold text-savings-text tabular-nums sm:text-sm">
            {formatIDR(session.total_manual_saving)}
          </p>
        </div>
      </div>

      <div className="grid gap-2 sm:grid-cols-2">
        <Button
          variant="primary"
          size="sm"
          fullWidth
          leftIcon={<BiPlus className="h-4 w-4" />}
          onClick={onAddTransaction}
        >
          Catat Transaksi
        </Button>

        <Button
          variant="secondary"
          size="sm"
          fullWidth
          leftIcon={<BiSliderAlt className="h-4 w-4" />}
          onClick={onAdjustAllowance}
        >
          Sesuaikan Jatah
        </Button>
      </div>

      <Button
        variant="savings"
        size="sm"
        fullWidth
        leftIcon={<BiCheckCircle className="h-4 w-4" />}
        onClick={onRequestCloseDay}
        className="whitespace-nowrap"
      >
        Selesai Hari Ini
      </Button>
    </Card>
  )
}
