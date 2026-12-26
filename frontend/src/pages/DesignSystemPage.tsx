import { useEffect, useMemo, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import {
  BiCalendar,
  BiCheck,
  BiCheckCircle,
  BiChevronLeft,
  BiChevronRight,
  BiCodeAlt,
  BiCoinStack,
  BiCopy,
  BiHide,
  BiLockAlt,
  BiMenu,
  BiPlus,
  BiReceipt,
  BiSearch,
  BiShow,
  BiTimeFive,
  BiTrash,
  BiWallet,
  BiX,
} from 'react-icons/bi'
import {
  Alert,
  Avatar,
  Badge,
  Button,
  Card,
  ConfirmDialog,
  EmptyState,
  InfoTooltip,
  Input,
  Modal,
  NominalInput,
  ProfileChip,
  ProgressBar,
} from '../components/ui'
import type { ProgressBarTone } from '../components/ui'
import { HistorySummaryCard } from '../components/history/HistorySummaryCard'
import { AllowancePanel } from '../components/session/AllowancePanel'
import { TimelineList } from '../components/session/TimelineList'
import { SaldoCard } from '../components/wallet/SaldoCard'
import { TabunganCard } from '../components/wallet/TabunganCard'
import type { DailySession, HistorySummary } from '../types/finance'
import { formatIDR } from '../utils/format'
import {
  COMPONENT_CATALOG,
  COMPONENT_CATEGORY_ORDER,
} from '../components/docs/ComponentCatalogData'
import type { ComponentCatalogItem } from '../components/docs/ComponentCatalogData'
import { PropsTable } from '../components/docs/PropsTable'

type PreviewSize = 'sm' | 'md' | 'lg'

function SizeControlBar({
  size,
  onChangeSize,
  extraControls,
}: {
  size: PreviewSize
  onChangeSize: (size: PreviewSize) => void
  extraControls?: ReactNode
}) {
  return (
    <div className="flex flex-wrap items-center gap-2 border-b border-border-subtle pb-4">
      <span className="text-xs font-bold uppercase tracking-wide text-ink-secondary">
        Ukuran:
      </span>
      {(['sm', 'md', 'lg'] as const).map((sz) => (
        <Button
          key={sz}
          size="sm"
          variant={size === sz ? 'primary' : 'outline'}
          onClick={() => onChangeSize(sz)}
        >
          {sz}
        </Button>
      ))}
      {extraControls ? <div className="flex flex-wrap items-center gap-2">{extraControls}</div> : null}
    </div>
  )
}

function CodeSnippetCard({ code }: { code: string }) {
  const [copiedCode, setCopiedCode] = useState<string | null>(null)
  const copied = copiedCode === code

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(code)
      setCopiedCode(code)
      window.setTimeout(() => {
        setCopiedCode((prev) => (prev === code ? null : prev))
      }, 2000)
    } catch {
      setCopiedCode(null)
    }
  }

  return (
    <div className="overflow-hidden rounded-[24px] border border-white/25 bg-[#082f49] shadow-[0_16px_34px_-12px_rgba(8,47,73,0.45)]">
      <div className="flex items-center justify-between gap-3 border-b border-white/15 bg-[#0c4163] px-4 py-3 sm:px-5">
        <span className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-wide text-[#e0f2fe]">
          <BiCodeAlt className="h-4 w-4 text-[#6ee7b7]" aria-hidden="true" />
          Kode Penggunaan (TSX)
        </span>
        <button
          type="button"
          onClick={handleCopy}
          className="inline-flex min-h-9 items-center gap-1.5 rounded-xl border border-white/25 bg-white/10 px-3 py-1.5 text-xs font-semibold text-white transition-colors hover:bg-white/20"
        >
          {copied ? (
            <>
              <BiCheck className="h-4 w-4 text-[#6ee7b7]" aria-hidden="true" />
              <span>Tersalin</span>
            </>
          ) : (
            <>
              <BiCopy className="h-4 w-4" aria-hidden="true" />
              <span>Salin Kode</span>
            </>
          )}
        </button>
      </div>
      <pre className="overflow-x-auto p-4 font-mono text-xs leading-relaxed text-[#e0f2fe] sm:p-5 sm:text-sm">
        <code>{code}</code>
      </pre>
    </div>
  )
}

interface PreviewAndCodeState {
  preview: ReactNode
  code: string
}

function useComponentPreviewAndCode(componentId: string): PreviewAndCodeState {
  const [size, setSize] = useState<PreviewSize>('md')
  const [btnLoading, setBtnLoading] = useState(false)
  const [btnDisabled, setBtnDisabled] = useState(false)
  const [btnClicks, setBtnClicks] = useState(0)

  const [sampleName, setSampleName] = useState('')
  const [samplePassword, setSamplePassword] = useState('rahasia123')
  const [showPassword, setShowPassword] = useState(false)
  const [showInputError, setShowInputError] = useState(false)

  const [nominalValue, setNominalValue] = useState(20000)

  const [modalOpen, setModalOpen] = useState(false)

  const [confirmKind, setConfirmKind] = useState<'close' | 'delete' | null>(null)
  const [confirmStatus, setConfirmStatus] = useState<string | null>(null)

  const [shortcutTriggered, setShortcutTriggered] = useState(false)
  const [progressSpent, setProgressSpent] = useState(15000)
  const [profileName, setProfileName] = useState('Budi Santoso')
  const [profileClicks, setProfileClicks] = useState(0)
  const [domainSessionMode, setDomainSessionMode] = useState<'NONE' | 'OPEN' | 'CLOSED_MANUAL'>('OPEN')
  const [domainFeedback, setDomainFeedback] = useState<string | null>(null)

  switch (componentId) {
    case 'button': {
      const extraProps = [
        btnLoading ? 'loading' : null,
        btnDisabled ? 'disabled' : null,
      ]
        .filter(Boolean)
        .join(' ')
      const suffix = extraProps ? ` ${extraProps}` : ''

      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar
              size={size}
              onChangeSize={setSize}
              extraControls={
                <>
                  <Button
                    size="sm"
                    variant={btnLoading ? 'secondary' : 'outline'}
                    onClick={() => setBtnLoading((prev) => !prev)}
                  >
                    loading: {String(btnLoading)}
                  </Button>
                  <Button
                    size="sm"
                    variant={btnDisabled ? 'secondary' : 'outline'}
                    onClick={() => setBtnDisabled((prev) => !prev)}
                  >
                    disabled: {String(btnDisabled)}
                  </Button>
                </>
              }
            />

            <div className="flex flex-wrap items-center gap-3">
              <Button
                size={size}
                variant="primary"
                loading={btnLoading}
                disabled={btnDisabled}
                leftIcon={<BiWallet className="h-4 w-4" />}
                onClick={() => setBtnClicks((c) => c + 1)}
              >
                Ambil Jatah
              </Button>
              <Button
                size={size}
                variant="savings"
                loading={btnLoading}
                disabled={btnDisabled}
                leftIcon={<BiCoinStack className="h-4 w-4" />}
                onClick={() => setBtnClicks((c) => c + 1)}
              >
                Nabung Manual
              </Button>
              <Button
                size={size}
                variant="secondary"
                loading={btnLoading}
                disabled={btnDisabled}
                onClick={() => setBtnClicks((c) => c + 1)}
              >
                Sesuaikan Jatah
              </Button>
              <Button
                size={size}
                variant="outline"
                loading={btnLoading}
                disabled={btnDisabled}
                onClick={() => setBtnClicks((c) => c + 1)}
              >
                Batal
              </Button>
              <Button
                size={size}
                variant="ghost"
                loading={btnLoading}
                disabled={btnDisabled}
                onClick={() => setBtnClicks((c) => c + 1)}
              >
                Lihat Detail
              </Button>
              <Button
                size={size}
                variant="danger"
                loading={btnLoading}
                disabled={btnDisabled}
                leftIcon={<BiTrash className="h-4 w-4" />}
                onClick={() => setBtnClicks((c) => c + 1)}
              >
                Hapus
              </Button>
            </div>

            <p className="text-xs text-ink-secondary">
              Total klik terdeteksi: <strong className="tabular-nums text-ink">{btnClicks}</strong>
            </p>
          </div>
        ),
        code: `import { BiWallet, BiCoinStack, BiTrash } from 'react-icons/bi'
import { Button } from '../components/ui'

<Button variant="primary" size="${size}"${suffix} leftIcon={<BiWallet />}>
  Ambil Jatah
</Button>
<Button variant="savings" size="${size}"${suffix} leftIcon={<BiCoinStack />}>
  Nabung Manual
</Button>
<Button variant="secondary" size="${size}"${suffix}>Sesuaikan Jatah</Button>
<Button variant="outline" size="${size}"${suffix}>Batal</Button>
<Button variant="ghost" size="${size}"${suffix}>Lihat Detail</Button>
<Button variant="danger" size="${size}"${suffix} leftIcon={<BiTrash />}>
  Hapus
</Button>`,
      }
    }

    case 'input':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar
              size={size}
              onChangeSize={setSize}
              extraControls={
                <Button
                  size="sm"
                  variant={showInputError ? 'danger' : 'outline'}
                  onClick={() => setShowInputError((prev) => !prev)}
                >
                  {showInputError ? 'Sembunyikan Error' : 'Simulasikan Error'}
                </Button>
              }
            />

            <div className="grid gap-4 sm:grid-cols-2">
              <Input
                label="Keterangan Transaksi"
                size={size}
                placeholder="Misal: Makan siang"
                value={sampleName}
                onChange={(e) => setSampleName(e.target.value)}
                description="Catatan singkat memudahkan audit di timeline harian."
                error={showInputError ? 'Keterangan maksimal 255 karakter.' : undefined}
                leftIcon={<BiReceipt className="h-4 w-4" />}
              />

              <Input
                label="Password Akun"
                size={size}
                type={showPassword ? 'text' : 'password'}
                variant="inset"
                value={samplePassword}
                onChange={(e) => setSamplePassword(e.target.value)}
                error={showInputError ? 'Password minimal 6 karakter.' : undefined}
                rightSlot={
                  <button
                    type="button"
                    onClick={() => setShowPassword((prev) => !prev)}
                    aria-label={showPassword ? 'Sembunyikan password' : 'Tampilkan password'}
                    className="inline-flex min-h-9 min-w-9 items-center justify-center rounded-lg text-ink-secondary hover:bg-[#e0f2fe] hover:text-ink"
                  >
                    {showPassword ? (
                      <BiHide className="h-5 w-5" aria-hidden="true" />
                    ) : (
                      <BiShow className="h-5 w-5" aria-hidden="true" />
                    )}
                  </button>
                }
              />
            </div>
          </div>
        ),
        code: `import { BiReceipt } from 'react-icons/bi'
import { Input } from '../components/ui'

<Input
  label="Keterangan Transaksi"
  size="${size}"
  variant="outline"
  placeholder="Misal: Makan siang"
  description="Catatan singkat memudahkan audit di timeline harian."${
    showInputError ? `\n  error="Keterangan maksimal 255 karakter."` : ''
  }
  leftIcon={<BiReceipt className="h-4 w-4" />}
/>`,
      }

    case 'nominal-input':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <div className="max-w-md space-y-3">
              <NominalInput
                label="Nominal Jatah Hari Ini"
                size={size}
                value={nominalValue}
                onChange={setNominalValue}
                presets={[10000, 20000, 50000, 100000]}
                helperText="Saldo Utama tersedia: Rp 980.000"
                error={nominalValue <= 0 ? 'Nominal wajib lebih besar dari Rp 0.' : undefined}
              />
              <p className="text-xs text-ink-secondary">
                Nilai integer tersimpan:{' '}
                <strong className="font-mono text-ink tabular-nums">{nominalValue}</strong> (
                {formatIDR(nominalValue)})
              </p>
            </div>
          </div>
        ),
        code: `import { useState } from 'react'
import { NominalInput } from '../components/ui'

const [amount, setAmount] = useState(${nominalValue})

<NominalInput
  label="Nominal Jatah Hari Ini"
  size="${size}"
  value={amount}
  onChange={setAmount}
  presets={[10000, 20000, 50000, 100000]}
  helperText="Saldo Utama tersedia: Rp 980.000"
/>`,
      }

    case 'card':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <div className="grid gap-4 sm:grid-cols-2">
              <Card variant="elevated" size={size}>
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-bold uppercase tracking-wide text-brand">
                    Saldo Utama (elevated)
                  </span>
                  <Badge variant="info" size="sm">
                    Operasional
                  </Badge>
                </div>
                <p className="mt-2 text-2xl font-extrabold text-ink tabular-nums">Rp 980.000</p>
                <p className="mt-1.5 text-xs text-ink-secondary">
                  Gradasi putih ke biru langit menegaskan sumber dana harian yang fleksibel.
                </p>
              </Card>

              <Card variant="savings" size={size}>
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-bold uppercase tracking-wide text-savings-text">
                    Tabungan (savings)
                  </span>
                  <Badge variant="success" size="sm" icon={<BiLockAlt className="h-3.5 w-3.5" />}>
                    Terlindungi
                  </Badge>
                </div>
                <p className="mt-2 text-2xl font-extrabold text-savings-text tabular-nums">
                  Rp 10.000
                </p>
                <p className="mt-1.5 text-xs text-savings-text">
                  Gradasi putih ke hijau mint memisahkan Tabungan secara kontras dari Saldo Utama.
                </p>
              </Card>

              <Card variant="default" size={size}>
                <p className="text-xs font-bold uppercase tracking-wide text-ink-secondary">
                  variant=&quot;default&quot;
                </p>
                <p className="mt-1 text-ink-secondary">
                  Kartu putih bersih dengan sentuhan gradasi mint tipis untuk panel dan daftar
                  aktivitas.
                </p>
              </Card>

              <Card variant="inset" size={size}>
                <p className="text-xs font-bold uppercase tracking-wide text-ink-secondary">
                  variant=&quot;inset&quot;
                </p>
                <p className="mt-1 text-ink-secondary">
                  Permukaan recessed halus untuk blok ringkasan sekunder di dalam kartu atau modal.
                </p>
              </Card>
            </div>
          </div>
        ),
        code: `import { Card } from '../components/ui'

<Card variant="elevated" size="${size}">
  {/* Saldo Utama */}
</Card>

<Card variant="savings" size="${size}">
  {/* Tabungan Terkunci */}
</Card>

<Card variant="default" size="${size}">...</Card>
<Card variant="inset" size="${size}">...</Card>`,
      }

    case 'modal':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <Button leftIcon={<BiPlus className="h-4 w-4" />} onClick={() => setModalOpen(true)}>
              Buka Preview Modal ({size})
            </Button>

            <Modal
              open={modalOpen}
              onClose={() => setModalOpen(false)}
              size={size}
              title={`Contoh Modal GoFinance (${size})`}
              description="Tekan Escape, klik area gelap, atau tekan tombol tutup untuk keluar."
              footer={
                <>
                  <Button variant="outline" onClick={() => setModalOpen(false)}>
                    Batal
                  </Button>
                  <Button variant="primary" onClick={() => setModalOpen(false)}>
                    Simpan Perubahan
                  </Button>
                </>
              }
            >
              <p className="text-sm leading-relaxed text-ink-secondary">
                Header modal memakai gradasi biru-putih-hijau lembut dan lebar dialog menyesuaikan
                ukuran <strong>{size}</strong>.
              </p>
            </Modal>
          </div>
        ),
        code: `import { useState } from 'react'
import { Button, Modal } from '../components/ui'

const [open, setOpen] = useState(false)

<Modal
  open={open}
  onClose={() => setOpen(false)}
  size="${size}"
  title="Ambil Jatah Hari Ini"
  description="Pilih nominal jatah harian dari Saldo Utama."
  footer={
    <>
      <Button variant="outline" onClick={() => setOpen(false)}>Batal</Button>
      <Button variant="primary">Simpan</Button>
    </>
  }
>
  {/* Isi form modal */}
</Modal>`,
      }

    case 'confirm-dialog':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <div className="flex flex-wrap gap-3">
              <Button
                variant="primary"
                leftIcon={<BiCheckCircle className="h-4 w-4" />}
                onClick={() => setConfirmKind('close')}
              >
                Preview Selesai Hari Ini ({size})
              </Button>
              <Button
                variant="danger"
                leftIcon={<BiTrash className="h-4 w-4" />}
                onClick={() => setConfirmKind('delete')}
              >
                Preview Hapus Transaksi ({size})
              </Button>
            </div>

            {confirmStatus ? (
              <p className="text-xs font-semibold text-savings-text">{confirmStatus}</p>
            ) : null}

            <ConfirmDialog
              open={confirmKind === 'close'}
              onClose={() => setConfirmKind(null)}
              onConfirm={() => {
                setConfirmStatus('Konfirmasi Selesai Hari Ini dijalankan.')
                setConfirmKind(null)
              }}
              size={size}
              title="Selesai Hari Ini?"
              message="Sisa jatah Rp 5.000 akan langsung dipindahkan ke Tabungan dan sesi hari ini terkunci hingga pukul 00:00."
              confirmLabel="Ya, Selesai Hari Ini"
            />

            <ConfirmDialog
              open={confirmKind === 'delete'}
              onClose={() => setConfirmKind(null)}
              onConfirm={() => {
                setConfirmStatus('Konfirmasi hapus item dijalankan.')
                setConfirmKind(null)
              }}
              size={size}
              variant="danger"
              title="Hapus Transaksi?"
              message="Pengeluaran Rp 10.000 akan dihapus dan Sisa Jatah hari ini akan dikembalikan."
              confirmLabel="Hapus Item"
            />
          </div>
        ),
        code: `import { ConfirmDialog } from '../components/ui'

<ConfirmDialog
  open={open}
  onClose={() => setOpen(false)}
  onConfirm={handleConfirm}
  size="${size}"
  variant="primary"
  title="Selesai Hari Ini?"
  message="Sisa jatah akan langsung dipindahkan ke Tabungan."
  confirmLabel="Ya, Selesai Hari Ini"
/>`,
      }

    case 'badge':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <div className="flex flex-wrap items-center gap-2.5">
              <Badge variant="neutral" size={size} icon={<BiTimeFive className="h-3.5 w-3.5" />}>
                Asia/Jakarta (WIB)
              </Badge>
              <Badge variant="info" size={size}>
                Berjalan (OPEN)
              </Badge>
              <Badge variant="success" size={size} icon={<BiCheckCircle className="h-3.5 w-3.5" />}>
                Selesai Manual
              </Badge>
              <Badge variant="warning" size={size}>
                Auto 00:00
              </Badge>
              <Badge variant="danger" size={size} icon={<BiLockAlt className="h-3.5 w-3.5" />}>
                Terkunci
              </Badge>
            </div>
          </div>
        ),
        code: `import { BiCheckCircle, BiLockAlt } from 'react-icons/bi'
import { Badge } from '../components/ui'

<Badge variant="neutral" size="${size}">Asia/Jakarta (WIB)</Badge>
<Badge variant="info" size="${size}">Berjalan (OPEN)</Badge>
<Badge variant="success" size="${size}" icon={<BiCheckCircle />}>Selesai Manual</Badge>
<Badge variant="warning" size="${size}">Auto 00:00</Badge>
<Badge variant="danger" size="${size}" icon={<BiLockAlt />}>Terkunci</Badge>`,
      }

    case 'alert':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <div className="space-y-3">
              <Alert
                variant="info"
                size={size}
                title="Catch-up Auto-Close 00:00"
                message="Sesi tanggal 25 Des 2026 ditutup otomatis pada 00:00 dan sisa Rp 5.000 masuk ke Tabungan."
              />
              <Alert
                variant="success"
                size={size}
                message="Jatah harian berhasil diperbarui menjadi Rp 30.000."
              />
              <Alert
                variant="warning"
                size={size}
                title="Sisa Jatah Tidak Cukup"
                message="Sisa jatah tinggal Rp 5.000 untuk transaksi Rp 8.000. Sesuaikan jatah terlebih dahulu."
                action={
                  <Button
                    size="sm"
                    variant="primary"
                    onClick={() => setShortcutTriggered(true)}
                  >
                    Sesuaikan Jatah Sekarang
                  </Button>
                }
              />
              {shortcutTriggered ? (
                <p className="text-xs font-semibold text-brand">
                  Shortcut Sesuaikan Jatah terpicu dari tombol di dalam Alert.
                </p>
              ) : null}
              <Alert
                variant="danger"
                size={size}
                message="Sesi hari ini sudah selesai dan terkunci hingga pergantian hari."
              />
            </div>
          </div>
        ),
        code: `import { Alert, Button } from '../components/ui'

<Alert
  variant="warning"
  size="${size}"
  title="Sisa Jatah Tidak Cukup"
  message="Sisa jatah tinggal Rp 5.000. Sesuaikan jatah terlebih dahulu."
  action={
    <Button size="sm" variant="primary" onClick={handleShortcut}>
      Sesuaikan Jatah Sekarang
    </Button>
  }
/>`,
      }

    case 'progress-bar': {
      const ratio = progressSpent / 20000
      const tone: ProgressBarTone = ratio >= 1 ? 'danger' : ratio >= 0.75 ? 'warning' : 'default'
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar
              size={size}
              onChangeSize={setSize}
              extraControls={
                <>
                  <Button size="sm" variant="outline" onClick={() => setProgressSpent(5000)}>
                    25%
                  </Button>
                  <Button size="sm" variant="outline" onClick={() => setProgressSpent(15000)}>
                    75%
                  </Button>
                  <Button size="sm" variant="outline" onClick={() => setProgressSpent(20000)}>
                    100%
                  </Button>
                </>
              }
            />

            <div className="max-w-md space-y-2">
              <div className="flex items-center justify-between text-xs font-semibold text-ink-secondary tabular-nums">
                <span>Terpakai {formatIDR(progressSpent)}</span>
                <span>Jatah {formatIDR(20000)}</span>
              </div>
              <ProgressBar value={progressSpent} max={20000} tone={tone} size={size} />
            </div>
          </div>
        ),
        code: `import { ProgressBar } from '../components/ui'

<ProgressBar
  value={${progressSpent}}
  max={20000}
  tone="${tone}"
  size="${size}"
  label="Progres pemakaian jatah hari ini"
/>`,
      }
    }

    case 'empty-state':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <EmptyState
              size={size}
              icon={<BiCalendar className="h-5 w-5" />}
              title="Belum ada jatah hari ini"
              description="Ambil jatah harian 1 kali dari Saldo Utama untuk membuka sesi hari ini dan mulai mencatat pengeluaran."
              action={
                <Button size={size} variant="primary" leftIcon={<BiWallet className="h-4 w-4" />}>
                  Ambil Jatah Hari Ini
                </Button>
              }
            />
          </div>
        ),
        code: `import { BiCalendar, BiWallet } from 'react-icons/bi'
import { Button, EmptyState } from '../components/ui'

<EmptyState
  size="${size}"
  icon={<BiCalendar className="h-5 w-5" />}
  title="Belum ada jatah hari ini"
  description="Ambil jatah harian 1 kali dari Saldo Utama untuk membuka sesi hari ini."
  action={
    <Button size="${size}" variant="primary" leftIcon={<BiWallet />}>
      Ambil Jatah Hari Ini
    </Button>
  }
/>`,
      }

    case 'info-tooltip':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <div className="flex flex-wrap items-center gap-6 pb-20">
              <div className="flex items-center gap-2.5">
                <span className="text-xs font-bold uppercase tracking-wider text-brand">
                  Saldo Utama
                </span>
                <InfoTooltip
                  size={size}
                  tone="brand"
                  align="left"
                  title="Saldo Utama"
                  label="Info Saldo Utama"
                  content="Sumber dana operasional harian. Berkurang otomatis saat mengambil jatah harian."
                />
              </div>

              <div className="flex items-center gap-2.5">
                <span className="text-xs font-bold uppercase tracking-wider text-savings-text">
                  Tabungan
                </span>
                <InfoTooltip
                  size={size}
                  tone="savings"
                  align="left"
                  title="Tabungan Terlindungi"
                  label="Info Tabungan"
                  content="Terpisah penuh dari Saldo Utama dan tidak bisa ditarik manual."
                />
              </div>

              <div className="flex items-center gap-2.5">
                <span className="text-xs font-bold uppercase tracking-wider text-ink-secondary">
                  Netral
                </span>
                <InfoTooltip
                  size={size}
                  tone="neutral"
                  align="left"
                  title="Informasi Tambahan"
                  label="Info Netral"
                  content="Tekan Escape atau klik di luar area untuk menutup popover."
                />
              </div>
            </div>
          </div>
        ),
        code: `import { InfoTooltip } from '../components/ui'

<InfoTooltip
  size="${size}"
  tone="savings"
  title="Tabungan Terlindungi"
  label="Info Tabungan"
  content="Terpisah penuh dari Saldo Utama. Bertambah dari Nabung Manual dan sisa jatah harian."
/>`,
      }

    case 'avatar':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <div className="max-w-xs">
              <Input
                label="Coba Ganti Nama (Inisial Otomatis)"
                size="sm"
                value={profileName}
                onChange={(e) => setProfileName(e.target.value)}
                placeholder="Ketik nama..."
              />
            </div>

            <div className="flex flex-wrap items-center gap-4">
              <div className="flex flex-col items-center gap-1.5">
                <Avatar name={profileName} size={size} variant="brand" />
                <span className="text-xs font-medium text-ink-secondary">brand</span>
              </div>
              <div className="flex flex-col items-center gap-1.5">
                <Avatar name={profileName} size={size} variant="savings" />
                <span className="text-xs font-medium text-ink-secondary">savings</span>
              </div>
              <div className="flex flex-col items-center gap-1.5">
                <Avatar name={profileName} size={size} variant="soft" />
                <span className="text-xs font-medium text-ink-secondary">soft</span>
              </div>
            </div>
          </div>
        ),
        code: `import { Avatar } from '../components/ui'

<Avatar name="${profileName || 'Budi Santoso'}" size="${size}" variant="brand" />
<Avatar name="${profileName || 'Budi Santoso'}" size="${size}" variant="savings" />
<Avatar name="${profileName || 'Budi Santoso'}" size="${size}" variant="soft" />
<Avatar name="${profileName || 'Budi Santoso'}" src="/uploads/avatars/u1.webp" size="${size}" />`,
      }

    case 'profile-chip':
      return {
        preview: (
          <div className="space-y-5">
            <SizeControlBar size={size} onChangeSize={setSize} />

            <div className="flex flex-wrap items-center gap-4">
              <ProfileChip
                name={profileName || 'Budi Santoso'}
                subtitle="budi@example.com"
                size={size}
                variant="clay"
                onClick={() => setProfileClicks((c) => c + 1)}
              />
              <ProfileChip
                name={profileName || 'Budi Santoso'}
                subtitle="Asia/Jakarta (WIB)"
                size={size}
                variant="soft"
                avatarVariant="savings"
                onClick={() => setProfileClicks((c) => c + 1)}
              />
            </div>

            <p className="text-xs text-ink-secondary">
              Klik navigasi profil terdeteksi:{' '}
              <strong className="tabular-nums text-ink">{profileClicks}</strong>
            </p>
          </div>
        ),
        code: `import { ProfileChip } from '../components/ui'

<ProfileChip
  name="${profileName || 'Budi Santoso'}"
  subtitle="budi@example.com"
  avatarUrl={user.avatar_url}
  size="${size}"
  variant="clay"
  onClick={() => navigate('/profil')}
/>`,
      }

    case 'saldo-card':
      return {
        preview: (
          <div className="max-w-md space-y-3">
            <SaldoCard
              mainBalance={980000}
              onOpenAdjust={() => setDomainFeedback('Modal Sesuaikan Saldo Utama dibuka.')}
              onOpenMutations={() => setDomainFeedback('Modal Riwayat Mutasi Saldo Utama dibuka.')}
            />
            {domainFeedback ? (
              <p className="text-xs font-semibold text-brand">{domainFeedback}</p>
            ) : null}
          </div>
        ),
        code: `import { SaldoCard } from '../components/wallet/SaldoCard'

<SaldoCard
  mainBalance={980000}
  onOpenAdjust={openAdjustModal}
  onOpenMutations={openMutationsModal}
/>`,
      }

    case 'tabungan-card':
      return {
        preview: (
          <div className="max-w-md space-y-3">
            <TabunganCard
              savingsBalance={10000}
              onOpenLedger={() => setDomainFeedback('Modal Riwayat Dana Masuk Tabungan dibuka.')}
            />
            {domainFeedback ? (
              <p className="text-xs font-semibold text-savings-text">{domainFeedback}</p>
            ) : null}
          </div>
        ),
        code: `import { TabunganCard } from '../components/wallet/TabunganCard'

<TabunganCard
  savingsBalance={10000}
  onOpenLedger={openSavingsLedgerModal}
/>`,
      }

    case 'allowance-panel': {
      const mockSession: DailySession | null =
        domainSessionMode === 'NONE'
          ? null
          : {
              id_daily_sessions: 12,
              session_date: '2026-12-25',
              timezone: 'Asia/Jakarta',
              status: domainSessionMode,
              total_allowance: 20000,
              total_expense: 10000,
              total_manual_saving: 5000,
              remaining_allowance: domainSessionMode === 'OPEN' ? 5000 : 0,
              swept_to_savings: domainSessionMode === 'OPEN' ? 0 : 5000,
              closed_at: domainSessionMode === 'OPEN' ? null : '2026-12-25T14:30:00Z',
              allowance_entries: [
                {
                  id_allowance_entries: 18,
                  amount: 20000,
                  note: 'Jatah harian',
                  occurred_at: '2026-12-25T03:30:00Z',
                },
              ],
              transactions: [],
            }

      return {
        preview: (
          <div className="max-w-lg space-y-4">
            <div className="flex flex-wrap gap-2">
              {(['NONE', 'OPEN', 'CLOSED_MANUAL'] as const).map((mode) => (
                <Button
                  key={mode}
                  size="sm"
                  variant={domainSessionMode === mode ? 'primary' : 'outline'}
                  onClick={() => setDomainSessionMode(mode)}
                >
                  State: {mode}
                </Button>
              ))}
            </div>

            <AllowancePanel
              session={mockSession}
              todayDate="2026-12-25"
              activeTimezone="Asia/Jakarta"
              onTakeAllowance={() => setDomainFeedback('Aksi Ambil Jatah (POST 1x) dipicu.')}
              onAdjustAllowance={() => setDomainFeedback('Aksi Sesuaikan Jatah (PUT) dipicu.')}
              onAddTransaction={() => setDomainFeedback('Modal Catat Transaksi dibuka.')}
              onRequestCloseDay={() => setDomainFeedback('Modal Selesai Hari Ini dibuka.')}
            />
            {domainFeedback ? (
              <p className="text-xs font-semibold text-brand">{domainFeedback}</p>
            ) : null}
          </div>
        ),
        code: `import { AllowancePanel } from '../components/session/AllowancePanel'

<AllowancePanel
  session={todaySession}
  todayDate="2026-12-25"
  activeTimezone="Asia/Jakarta"
  onTakeAllowance={openTakeModal}
  onAdjustAllowance={openAdjustModal}
  onAddTransaction={openTransactionModal}
  onRequestCloseDay={openCloseConfirmModal}
/>`,
      }
    }

    case 'timeline-list':
      return {
        preview: (
          <div className="max-w-lg space-y-3">
            <TimelineList
              isSessionOpen={true}
              activeTimezone="Asia/Jakarta"
              allowanceEntries={[
                {
                  id_allowance_entries: 18,
                  amount: 20000,
                  note: 'Jatah harian',
                  occurred_at: '2026-12-25T03:30:00Z',
                },
              ]}
              transactions={[
                {
                  id_daily_transactions: 41,
                  type: 'EXPENSE',
                  amount: 10000,
                  note: 'Makan siang',
                  occurred_at: '2026-12-25T05:00:00Z',
                },
                {
                  id_daily_transactions: 42,
                  type: 'MANUAL_SAVING',
                  amount: 5000,
                  note: 'Nabung siang',
                  occurred_at: '2026-12-25T05:10:00Z',
                },
              ]}
              onEditAllowance={() => setDomainFeedback('Edit nominal jatah dipilih.')}
              onDeleteAllowance={() => setDomainFeedback('Konfirmasi hapus jatah dipilih.')}
              onEditTransaction={(tx) => setDomainFeedback(`Edit transaksi "${tx.note}" dipilih.`)}
              onDeleteTransaction={(tx) => setDomainFeedback(`Hapus transaksi "${tx.note}" dipilih.`)}
            />
            {domainFeedback ? (
              <p className="text-xs font-semibold text-brand">{domainFeedback}</p>
            ) : null}
          </div>
        ),
        code: `import { TimelineList } from '../components/session/TimelineList'

<TimelineList
  allowanceEntries={session.allowance_entries}
  transactions={session.transactions}
  isSessionOpen={session.status === 'OPEN'}
  activeTimezone="Asia/Jakarta"
  onEditAllowance={openEditAllowance}
  onDeleteAllowance={confirmDeleteAllowance}
  onEditTransaction={openEditTransaction}
  onDeleteTransaction={confirmDeleteTransaction}
/>`,
      }

    case 'history-summary-card': {
      const sampleHistory: HistorySummary = {
        id_daily_sessions: 12,
        session_date: '2026-12-25',
        timezone: 'Asia/Jakarta',
        status: 'CLOSED_MANUAL',
        total_allowance: 20000,
        total_expense: 10000,
        total_manual_saving: 5000,
        swept_to_savings: 5000,
        total_saved_today: 10000,
        closed_at: '2026-12-25T14:30:00Z',
      }
      return {
        preview: (
          <div className="max-w-md space-y-3">
            <HistorySummaryCard
              item={sampleHistory}
              onSelectDate={(d) => setDomainFeedback(`Navigasi ke /riwayat/${d} dipicu.`)}
            />
            {domainFeedback ? (
              <p className="text-xs font-semibold text-brand">{domainFeedback}</p>
            ) : null}
          </div>
        ),
        code: `import { HistorySummaryCard } from '../components/history/HistorySummaryCard'

<HistorySummaryCard
  item={historyItem}
  onSelectDate={(date) => navigate(\`/riwayat/\${date}\`)}
/>`,
      }
    }

    default:
      return { preview: null, code: '' }
  }
}

function ComponentShowcaseSection({ componentId }: { componentId: string }) {
  const { preview, code } = useComponentPreviewAndCode(componentId)

  return (
    <>
      <section className="space-y-3" aria-labelledby="preview-heading">
        <h2
          id="preview-heading"
          className="text-xs font-bold uppercase tracking-wide text-ink-secondary"
        >
          Preview Interaktif
        </h2>
        <Card variant="default" padding="lg">
          {preview}
        </Card>
      </section>

      <section className="space-y-3" aria-labelledby="code-heading">
        <h2
          id="code-heading"
          className="text-xs font-bold uppercase tracking-wide text-ink-secondary"
        >
          Kode Komponen
        </h2>
        <CodeSnippetCard code={code} />
      </section>
    </>
  )
}

export function DesignSystemPage() {
  const [searchQuery, setSearchQuery] = useState('')
  const [activeId, setActiveId] = useState<string>(COMPONENT_CATALOG[0].id)
  const [mobileDrawerOpen, setMobileDrawerOpen] = useState(false)
  const searchInputRef = useRef<HTMLInputElement | null>(null)

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        searchInputRef.current?.focus()
      }
    }
    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [])

  const filteredCatalog = useMemo(() => {
    const q = searchQuery.trim().toLowerCase()
    if (!q) {
      return COMPONENT_CATALOG
    }
    return COMPONENT_CATALOG.filter(
      (item) =>
        item.name.toLowerCase().includes(q) ||
        item.categoryLabel.toLowerCase().includes(q) ||
        item.summary.toLowerCase().includes(q),
    )
  }, [searchQuery])

  const activeItem: ComponentCatalogItem =
    COMPONENT_CATALOG.find((item) => item.id === activeId) ?? COMPONENT_CATALOG[0]

  const currentIndex = COMPONENT_CATALOG.findIndex((item) => item.id === activeItem.id)
  const previousItem = currentIndex > 0 ? COMPONENT_CATALOG[currentIndex - 1] : null
  const nextItem =
    currentIndex >= 0 && currentIndex < COMPONENT_CATALOG.length - 1
      ? COMPONENT_CATALOG[currentIndex + 1]
      : null

  const selectComponent = (id: string) => {
    setActiveId(id)
    setMobileDrawerOpen(false)
  }

  const renderSidebarContent = (): ReactNode => (
    <div className="space-y-5">
      {filteredCatalog.length === 0 ? (
        <p className="rounded-xl border border-dashed border-border-subtle bg-gofin-surface-inset px-3 py-4 text-xs text-ink-secondary">
          Komponen &quot;{searchQuery}&quot; tidak ditemukan.
        </p>
      ) : (
        COMPONENT_CATEGORY_ORDER.map((group) => {
          const items = filteredCatalog.filter((item) => item.category === group.id)
          if (items.length === 0) {
            return null
          }
          return (
            <div key={group.id} className="space-y-1.5">
              <div className="flex items-center justify-between px-2.5 text-xs font-bold uppercase tracking-wide text-ink-secondary">
                <span>{group.label}</span>
                <span className="tabular-nums">{items.length}</span>
              </div>
              <ul className="space-y-1">
                {items.map((item) => {
                  const isActive = item.id === activeItem.id
                  return (
                    <li key={item.id}>
                      <button
                        type="button"
                        onClick={() => selectComponent(item.id)}
                        aria-current={isActive ? 'page' : undefined}
                        className={[
                          'flex min-h-11 w-full items-center justify-between rounded-2xl px-3.5 py-2 text-left text-sm transition-all duration-150',
                          isActive
                            ? 'clay-btn-primary font-bold'
                            : 'text-ink hover:bg-[#e0f2fe]/65 font-medium',
                        ].join(' ')}
                      >
                        <span>{item.name}</span>
                        <span
                          className={[
                            'rounded-xl px-2 py-0.5 text-xs tabular-nums',
                            isActive
                              ? 'bg-white/20 text-white'
                              : 'clay-inset text-ink-secondary',
                          ].join(' ')}
                        >
                          {item.variantCountLabel}
                        </span>
                      </button>
                    </li>
                  )
                })}
              </ul>
            </div>
          )
        })
      )}
    </div>
  )

  return (
    <div className="min-h-dvh text-ink">
      <header className="sticky top-0 z-30 border-b border-white/80 bg-white/80 shadow-[0_8px_24px_-12px_rgba(14,116,144,0.18)] backdrop-blur-md">
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-3 sm:px-6">
          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={() => setMobileDrawerOpen((prev) => !prev)}
              aria-label="Buka daftar komponen"
              aria-expanded={mobileDrawerOpen}
              className="clay-btn-outline inline-flex min-h-11 min-w-11 items-center justify-center rounded-2xl text-ink lg:hidden"
            >
              {mobileDrawerOpen ? (
                <BiX className="h-5 w-5" aria-hidden="true" />
              ) : (
                <BiMenu className="h-5 w-5" aria-hidden="true" />
              )}
            </button>

            <div className="flex flex-wrap items-center gap-2.5">
              <span className="inline-flex items-center gap-2.5 text-base font-extrabold tracking-tight text-ink sm:text-lg">
                <img
                  src="/logo-gofinance.png"
                  alt="Logo GoFinance"
                  width={36}
                  height={36}
                  className="h-9 w-9 rounded-xl object-contain"
                />
                GoFinance
              </span>
              <Badge variant="success" size="sm">
                CLAY DESIGN SYSTEM V1.0
              </Badge>
            </div>
          </div>

          <div className="relative w-44 sm:w-72">
            <BiSearch
              className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-brand"
              aria-hidden="true"
            />
            <input
              ref={searchInputRef}
              type="search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Cari komponen..."
              aria-label="Cari komponen"
              className="clay-input min-h-11 w-full rounded-2xl py-2 pr-3.5 pl-10 text-sm text-ink placeholder:text-ink-muted"
            />
          </div>
        </div>
      </header>

      <div className="mx-auto grid max-w-6xl gap-6 px-4 py-6 sm:px-6 lg:grid-cols-[272px_minmax(0,1fr)]">
        <aside className="hidden lg:block" aria-label="Navigasi komponen">
          <div className="clay-card sticky top-24 max-h-[calc(100dvh-7.5rem)] overflow-y-auto rounded-[24px] p-4">
            {renderSidebarContent()}
          </div>
        </aside>

        {mobileDrawerOpen ? (
          <div className="clay-card rounded-[24px] p-4 lg:hidden">
            {renderSidebarContent()}
          </div>
        ) : null}

        <main className="min-w-0 space-y-6">
          <section className="grid gap-3.5 sm:grid-cols-3" aria-label="Identitas palet Claymorphism GoFinance">
            <div className="clay-btn-primary pointer-events-none rounded-[22px] p-4">
              <p className="text-xs font-semibold uppercase tracking-wide text-white/90">
                3D Glossy Brand
              </p>
              <p className="mt-1 text-sm font-extrabold">Cyan -&gt; Teal -&gt; Emerald</p>
              <p className="mt-0.5 font-mono text-xs text-white/90">#0D828A -&gt; #047857</p>
            </div>
            <div className="clay-card-ocean rounded-[22px] p-4 text-ink">
              <p className="text-xs font-bold uppercase tracking-wide text-brand">
                Clay Saldo Utama
              </p>
              <p className="mt-1 text-sm font-extrabold">White -&gt; Ocean Sky</p>
              <p className="mt-0.5 font-mono text-xs text-ink-secondary">#FFFFFF -&gt; #D9F1FE</p>
            </div>
            <div className="clay-card-savings rounded-[22px] p-4 text-savings-text">
              <p className="text-xs font-bold uppercase tracking-wide text-savings-text">
                Clay Tabungan
              </p>
              <p className="mt-1 text-sm font-extrabold">White -&gt; Fresh Mint</p>
              <p className="mt-0.5 font-mono text-xs text-savings-text">#FFFFFF -&gt; #D1FAE5</p>
            </div>
          </section>

          <section className="clay-card rounded-[24px] p-5 sm:p-6">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="info" size="sm">
                {activeItem.categoryLabel}
              </Badge>
              <span className="clay-inset rounded-xl px-2.5 py-0.5 font-mono text-xs text-ink-secondary">
                {activeItem.filePath}
              </span>
            </div>
            <h1 className="mt-2.5 text-2xl font-extrabold tracking-tight text-ink sm:text-3xl">
              {activeItem.name}
            </h1>
            <p className="mt-1.5 text-sm leading-relaxed text-ink-secondary sm:text-base">
              {activeItem.summary}
            </p>
          </section>

          <ComponentShowcaseSection key={activeItem.id} componentId={activeItem.id} />

          <section className="space-y-3" aria-labelledby="props-heading">
            <h2
              id="props-heading"
              className="text-xs font-bold uppercase tracking-wide text-ink-secondary"
            >
              Referensi Props
            </h2>
            <PropsTable items={activeItem.props} />
          </section>

          <nav
            aria-label="Navigasi komponen sebelum dan sesudah"
            className="grid gap-3 border-t border-border-subtle pt-5 sm:grid-cols-2"
          >
            <div>
              {previousItem ? (
                <button
                  type="button"
                  onClick={() => selectComponent(previousItem.id)}
                  className="clay-btn-secondary flex min-h-14 w-full items-center gap-3 rounded-2xl px-4 py-3 text-left transition-all"
                >
                  <BiChevronLeft className="h-5 w-5 shrink-0 text-brand" aria-hidden="true" />
                  <div>
                    <p className="text-xs font-semibold uppercase tracking-wide text-ink-secondary">
                      Sebelumnya
                    </p>
                    <p className="text-sm font-bold text-ink">{previousItem.name}</p>
                  </div>
                </button>
              ) : null}
            </div>

            <div className="sm:flex sm:justify-end">
              {nextItem ? (
                <button
                  type="button"
                  onClick={() => selectComponent(nextItem.id)}
                  className="clay-btn-secondary flex min-h-14 w-full items-center justify-between gap-3 rounded-2xl px-4 py-3 text-right transition-all sm:w-auto sm:min-w-[220px] sm:justify-end"
                >
                  <div>
                    <p className="text-xs font-semibold uppercase tracking-wide text-ink-secondary">
                      Selanjutnya
                    </p>
                    <p className="text-sm font-bold text-ink">{nextItem.name}</p>
                  </div>
                  <BiChevronRight className="h-5 w-5 shrink-0 text-savings" aria-hidden="true" />
                </button>
              ) : null}
            </div>
          </nav>
        </main>
      </div>
    </div>
  )
}
