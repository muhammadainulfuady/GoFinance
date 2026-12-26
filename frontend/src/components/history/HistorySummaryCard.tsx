import { BiCalendar, BiCheckCircle, BiChevronRight, BiTimeFive } from 'react-icons/bi'
import type { HistorySummary, SessionStatus } from '../../types/finance'
import { formatIDR, formatLocalDate } from '../../utils/format'
import { Badge, Button, Card } from '../ui'
import type { BadgeVariant } from '../ui'

export interface HistorySummaryCardProps {
  item: HistorySummary
  onSelectDate: (sessionDate: string) => void
}

function statusBadgeMeta(status: SessionStatus): { label: string; variant: BadgeVariant } {
  switch (status) {
    case 'CLOSED_MANUAL':
      return { label: 'Selesai Manual', variant: 'success' }
    case 'CLOSED_AUTO':
      return { label: 'Auto 00:00', variant: 'warning' }
    default:
      return { label: 'Berjalan', variant: 'info' }
  }
}

export function HistorySummaryCard({ item, onSelectDate }: HistorySummaryCardProps) {
  const statusMeta = statusBadgeMeta(item.status)

  return (
    <Card
      variant="default"
      size="sm"
      className="flex flex-col gap-3.5 md:flex-row md:items-center md:justify-between md:gap-4"
    >
      <div className="flex items-center justify-between gap-2.5 md:min-w-[210px] md:justify-start">
        <div className="flex items-center gap-2.5">
          <span className="clay-btn-secondary pointer-events-none inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-brand">
            <BiCalendar className="h-4 w-4" aria-hidden="true" />
          </span>
          <div>
            <p className="text-sm font-extrabold text-ink sm:text-base">
              {formatLocalDate(item.session_date, item.timezone)}
            </p>
            <div className="mt-0.5 flex items-center gap-2">
              <span className="text-[11px] text-ink-secondary">{item.timezone}</span>
              <span className="hidden md:inline-flex">
                <Badge
                  variant={statusMeta.variant}
                  size="sm"
                  icon={
                    item.status === 'CLOSED_MANUAL' ? (
                      <BiCheckCircle className="h-3.5 w-3.5" />
                    ) : (
                      <BiTimeFive className="h-3.5 w-3.5" />
                    )
                  }
                >
                  {statusMeta.label}
                </Badge>
              </span>
            </div>
          </div>
        </div>

        <span className="md:hidden">
          <Badge
            variant={statusMeta.variant}
            size="sm"
            icon={
              item.status === 'CLOSED_MANUAL' ? (
                <BiCheckCircle className="h-3.5 w-3.5" />
              ) : (
                <BiTimeFive className="h-3.5 w-3.5" />
              )
            }
          >
            {statusMeta.label}
          </Badge>
        </span>
      </div>

      <div className="clay-inset grid flex-1 grid-cols-3 gap-2 rounded-2xl px-3 py-2.5 text-center">
        <div>
          <p className="text-[11px] font-semibold text-ink-secondary">Jatah</p>
          <p className="mt-0.5 text-xs font-extrabold text-ink tabular-nums sm:text-sm">
            {formatIDR(item.total_allowance)}
          </p>
        </div>
        <div>
          <p className="text-[11px] font-semibold text-ink-secondary">Pengeluaran</p>
          <p className="mt-0.5 text-xs font-extrabold text-danger-text tabular-nums sm:text-sm">
            {formatIDR(item.total_expense)}
          </p>
        </div>
        <div>
          <p className="text-[11px] font-semibold text-ink-secondary">Masuk Tabungan</p>
          <p className="mt-0.5 text-xs font-extrabold text-savings-text tabular-nums sm:text-sm">
            {formatIDR(item.total_saved_today)}
          </p>
        </div>
      </div>

      <div className="flex justify-end md:shrink-0">
        <Button
          variant="secondary"
          size="sm"
          onClick={() => onSelectDate(item.session_date)}
          className="px-3.5"
        >
          <span className="inline-flex items-center gap-1 whitespace-nowrap">
            <span>Lihat Detail</span>
            <BiChevronRight className="h-4 w-4 shrink-0" aria-hidden="true" />
          </span>
        </Button>
      </div>
    </Card>
  )
}
