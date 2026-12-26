import { BiListUl, BiPlusCircle, BiWallet } from 'react-icons/bi'
import { formatIDR } from '../../utils/format'
import { Badge, Button, Card } from '../ui'

export interface SaldoCardProps {
  mainBalance: number
  onOpenAdjust: () => void
  onOpenMutations: () => void
}

export function SaldoCard({ mainBalance, onOpenAdjust, onOpenMutations }: SaldoCardProps) {
  return (
    <Card variant="elevated" size="md" className="flex flex-col justify-between gap-4">
      <div className="space-y-3">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2.5">
            <span className="clay-emblem inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl text-white">
              <BiWallet className="h-5 w-5" aria-hidden="true" />
            </span>
            <div>
              <p className="text-xs font-bold uppercase tracking-wide text-brand">Saldo Utama</p>
              <p className="text-xs text-ink-secondary">Sumber jatah harian</p>
            </div>
          </div>

          <Badge variant="info" size="sm">
            Operasional
          </Badge>
        </div>

        <div>
          <p className="text-2xl font-extrabold tracking-tight text-ink tabular-nums sm:text-3xl">
            {formatIDR(mainBalance)}
          </p>
          <p className="mt-1 text-xs text-ink-secondary">
            Dapat ditambah atau dikurangi manual, dan berkurang saat mengambil jatah harian.
          </p>
        </div>
      </div>

      <div className="flex flex-wrap gap-2.5 pt-1">
        <Button
          variant="primary"
          size="md"
          leftIcon={<BiPlusCircle className="h-4 w-4" />}
          onClick={onOpenAdjust}
          className="flex-1"
        >
          Sesuaikan Saldo
        </Button>
        <Button
          variant="outline"
          size="md"
          leftIcon={<BiListUl className="h-4 w-4" />}
          onClick={onOpenMutations}
        >
          Mutasi
        </Button>
      </div>
    </Card>
  )
}
