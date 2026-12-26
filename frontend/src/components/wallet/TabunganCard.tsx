import { BiCoinStack, BiHistory } from 'react-icons/bi'
import { formatIDR } from '../../utils/format'
import { Button, Card, InfoTooltip } from '../ui'

export interface TabunganCardProps {
  savingsBalance: number
  onOpenLedger: () => void
}

export function TabunganCard({ savingsBalance, onOpenLedger }: TabunganCardProps) {
  return (
    <Card variant="savings" size="sm" className="flex flex-col justify-between gap-4">
      <div className="space-y-3">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2.5">
            <span className="clay-btn-savings pointer-events-none inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-white">
              <BiCoinStack className="h-4 w-4" aria-hidden="true" />
            </span>
            <p className="text-xs font-extrabold uppercase tracking-wider text-savings-text">
              Tabungan
            </p>
          </div>

          <InfoTooltip
            size="sm"
            tone="savings"
            title="Tabungan Terlindungi"
            label="Info Tabungan"
            content="Terpisah penuh dari Saldo Utama dan tidak bisa ditarik manual. Bertambah dari Nabung Manual serta sisa jatah harian saat hari ditutup."
          />
        </div>

        <p className="text-2xl font-extrabold tracking-tight text-savings-text tabular-nums sm:text-3xl">
          {formatIDR(savingsBalance)}
        </p>
      </div>

      <Button
        variant="savings"
        size="sm"
        fullWidth
        leftIcon={<BiHistory className="h-4 w-4" />}
        onClick={onOpenLedger}
        className="whitespace-nowrap"
      >
        Riwayat Masuk
      </Button>
    </Card>
  )
}
