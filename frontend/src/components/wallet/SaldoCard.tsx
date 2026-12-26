import { BiListUl, BiPlusCircle, BiWallet } from 'react-icons/bi'
import { formatIDR } from '../../utils/format'
import { Button, Card, InfoTooltip } from '../ui'

export interface SaldoCardProps {
  mainBalance: number
  onOpenAdjust: () => void
  onOpenMutations: () => void
}

export function SaldoCard({ mainBalance, onOpenAdjust, onOpenMutations }: SaldoCardProps) {
  return (
    <Card variant="elevated" size="sm" className="flex flex-col justify-between gap-4">
      <div className="space-y-3">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2.5">
            <span className="clay-emblem inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-white">
              <BiWallet className="h-4 w-4" aria-hidden="true" />
            </span>
            <p className="text-xs font-extrabold uppercase tracking-wider text-brand">
              Saldo Utama
            </p>
          </div>

          <InfoTooltip
            size="sm"
            tone="brand"
            title="Saldo Utama"
            label="Info Saldo Utama"
            content="Sumber dana operasional harian. Dapat ditambah atau dikurangi manual, dan otomatis berkurang saat kamu mengambil jatah harian."
          />
        </div>

        <p className="text-2xl font-extrabold tracking-tight text-ink tabular-nums sm:text-3xl">
          {formatIDR(mainBalance)}
        </p>
      </div>

      <div className="flex flex-wrap gap-2">
        <Button
          variant="primary"
          size="sm"
          leftIcon={<BiPlusCircle className="h-4 w-4" />}
          onClick={onOpenAdjust}
          className="flex-1 whitespace-nowrap"
        >
          Sesuaikan
        </Button>
        <Button
          variant="outline"
          size="sm"
          leftIcon={<BiListUl className="h-4 w-4" />}
          onClick={onOpenMutations}
          className="whitespace-nowrap"
        >
          Mutasi
        </Button>
      </div>
    </Card>
  )
}
