import { BiChevronRight, BiCoinStack, BiWallet } from 'react-icons/bi'
import type { SavingsLedgerItem, WalletMutationItem } from '../../types/finance'
import { formatIDR, formatLocalDateTime } from '../../utils/format'
import { getSavingsLedgerMeta, getWalletMutationMeta } from '../../utils/mutations'
import { Badge, Button, Card } from '../ui'

export type MutationSummaryCardProps =
  | {
      kind: 'saldo'
      item: WalletMutationItem
      activeTimezone: string
      onSelectDetail: () => void
    }
  | {
      kind: 'tabungan'
      item: SavingsLedgerItem
      activeTimezone: string
      onSelectDetail: () => void
    }

export function MutationSummaryCard(props: MutationSummaryCardProps) {
  const { kind, activeTimezone, onSelectDetail } = props
  const isSaldo = kind === 'saldo'

  const badgeLabel = isSaldo
    ? getWalletMutationMeta(props.item.type).label
    : getSavingsLedgerMeta(props.item.source).label
  const badgeVariant = isSaldo
    ? getWalletMutationMeta(props.item.type).badge
    : getSavingsLedgerMeta(props.item.source).badge
  const isPositive = isSaldo
    ? getWalletMutationMeta(props.item.type).isPositive
    : props.item.amount >= 0
  const displayAmount = Math.abs(props.item.amount)
  const balanceLabel = isSaldo ? 'Saldo' : 'Tabungan'

  return (
    <Card
      variant="default"
      size="sm"
      className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between md:gap-4"
    >
      <div className="flex min-w-0 flex-1 items-start gap-3.5">
        <span
          className={[
            'inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-white',
            isSaldo ? 'clay-emblem' : 'clay-btn-savings pointer-events-none',
          ].join(' ')}
        >
          {isSaldo ? (
            <BiWallet className="h-4 w-4" aria-hidden="true" />
          ) : (
            <BiCoinStack className="h-4 w-4" aria-hidden="true" />
          )}
        </span>

        <div className="min-w-0 flex-1 space-y-1">
          <div className="flex flex-wrap items-center gap-2">
            <span className="text-xs font-bold text-ink-secondary tabular-nums">
              {formatLocalDateTime(props.item.occurred_at, activeTimezone)}
            </span>
            <Badge variant={badgeVariant} size="sm">
              {badgeLabel}
            </Badge>
          </div>
          <p className="truncate text-sm font-bold text-ink">
            {props.item.note || badgeLabel}
          </p>
        </div>
      </div>

      <div className="flex items-center justify-between gap-3 border-t border-border-subtle pt-2.5 md:shrink-0 md:justify-end md:border-t-0 md:pt-0">
        <div className="text-left tabular-nums md:text-right">
          <p
            className={[
              'text-sm font-extrabold sm:text-base',
              isPositive ? 'text-savings-text' : 'text-danger-text',
            ].join(' ')}
          >
            {isPositive ? '+' : '-'}
            {formatIDR(displayAmount)}
          </p>
          <p className="text-xs text-ink-secondary">
            {balanceLabel}: {formatIDR(props.item.balance_after)}
          </p>
        </div>

        <Button variant="secondary" size="sm" onClick={onSelectDetail} className="px-3.5">
          <span className="inline-flex items-center gap-1 whitespace-nowrap">
            <span>Lihat Detail</span>
            <BiChevronRight className="h-4 w-4 shrink-0" aria-hidden="true" />
          </span>
        </Button>
      </div>
    </Card>
  )
}
