import { BiCheckShield, BiCoinStack, BiHistory, BiLockAlt } from 'react-icons/bi'
import { formatIDR } from '../../utils/format'
import { Badge, Button, Card } from '../ui'

export interface TabunganCardProps {
  savingsBalance: number
  onOpenLedger: () => void
}

export function TabunganCard({ savingsBalance, onOpenLedger }: TabunganCardProps) {
  return (
    <Card variant="savings" size="md" className="flex flex-col justify-between gap-4">
      <div className="space-y-3">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2.5">
            <span className="clay-btn-savings pointer-events-none inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl text-white">
              <BiCoinStack className="h-5 w-5" aria-hidden="true" />
            </span>
            <div>
              <p className="text-xs font-bold uppercase tracking-wide text-savings-text">
                Tabungan
              </p>
              <p className="text-xs text-savings-text/85">Kantong terpisah</p>
            </div>
          </div>

          <Badge variant="success" size="sm" icon={<BiLockAlt className="h-3.5 w-3.5" />}>
            Terlindungi
          </Badge>
        </div>

        <div>
          <p className="text-2xl font-extrabold tracking-tight text-savings-text tabular-nums sm:text-3xl">
            {formatIDR(savingsBalance)}
          </p>
          <p className="mt-1 flex items-start gap-1.5 text-xs text-savings-text/90">
            <BiCheckShield className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
            <span>
              Terpisah penuh dari Saldo Utama. Bertambah dari Nabung Manual dan sisa jatah harian.
            </span>
          </p>
        </div>
      </div>

      <div className="pt-1">
        <Button
          variant="savings"
          size="md"
          fullWidth
          leftIcon={<BiHistory className="h-4 w-4" />}
          onClick={onOpenLedger}
        >
          Lihat Riwayat Dana Masuk
        </Button>
      </div>
    </Card>
  )
}
