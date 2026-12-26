export interface ComponentPropDoc {
  name: string
  type: string
  defaultValue: string
  description: string
}

export type ComponentCategoryId =
  | 'actions-forms'
  | 'containers-dialogs'
  | 'feedback-status'
  | 'identity-profile'

export interface ComponentCatalogItem {
  id: string
  name: string
  category: ComponentCategoryId
  categoryLabel: string
  variantCountLabel: string
  filePath: string
  summary: string
  props: ComponentPropDoc[]
}

export const COMPONENT_CATEGORY_ORDER: { id: ComponentCategoryId; label: string }[] = [
  { id: 'actions-forms', label: 'Aksi & Form' },
  { id: 'containers-dialogs', label: 'Container & Dialog' },
  { id: 'feedback-status', label: 'Status & Umpan Balik' },
  { id: 'identity-profile', label: 'Identitas & Profil' },
]

export const COMPONENT_CATALOG: ComponentCatalogItem[] = [
  {
    id: 'button',
    name: 'Button',
    category: 'actions-forms',
    categoryLabel: 'Aksi & Form',
    variantCountLabel: '6 var',
    filePath: 'src/components/ui/Button.tsx',
    summary: 'Tombol aksi bergaya Claymorphism 3D Glossy dengan 6 varian warna WCAG AA, state loading, ikon opsional, dan 3 ukuran (sm, md, lg).',
    props: [
      { name: 'variant', type: "'primary' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'savings'", defaultValue: "'primary'", description: 'Gaya visual tombol sesuai konteks aksi' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Dimensi tinggi tombol (36px, 44px, 48px)' },
      { name: 'type', type: "'button' | 'submit' | 'reset'", defaultValue: "'button'", description: 'Tipe HTML button' },
      { name: 'loading', type: 'boolean', defaultValue: 'false', description: 'Menampilkan spinner dan menonaktifkan klik' },
      { name: 'disabled', type: 'boolean', defaultValue: 'false', description: 'Menonaktifkan interaksi tombol' },
      { name: 'fullWidth', type: 'boolean', defaultValue: 'false', description: 'Melebarkan tombol penuh ke lebar container' },
      { name: 'leftIcon', type: 'ReactNode', defaultValue: 'undefined', description: 'Ikon opsional di sisi kiri label' },
    ],
  },
  {
    id: 'input',
    name: 'Input',
    category: 'actions-forms',
    categoryLabel: 'Aksi & Form',
    variantCountLabel: '2 var',
    filePath: 'src/components/ui/Input.tsx',
    summary: 'Field input teks cekung (concave clay) dengan label terhubung otomatis, helper deskripsi, slot kanan, pesan error, dan 3 ukuran.',
    props: [
      { name: 'label', type: 'string', defaultValue: '-', description: 'Label terlihat yang terhubung ke input via htmlFor' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Ukuran dimensi trigger input (sm, md, lg)' },
      { name: 'variant', type: "'outline' | 'inset'", defaultValue: "'outline'", description: 'Gaya permukaan field input' },
      { name: 'description', type: 'string', defaultValue: 'undefined', description: 'Teks helper deskripsi di bawah field' },
      { name: 'error', type: 'string', defaultValue: 'undefined', description: 'Pesan kesalahan validasi dengan ikon dan role alert' },
      { name: 'leftIcon', type: 'ReactNode', defaultValue: 'undefined', description: 'Ikon di sisi kiri field' },
      { name: 'rightSlot', type: 'ReactNode', defaultValue: 'undefined', description: 'Kontrol tambahan di sisi kanan (misal toggle password)' },
      { name: 'disabled', type: 'boolean', defaultValue: 'false', description: 'Menonaktifkan interaksi input' },
    ],
  },
  {
    id: 'nominal-input',
    name: 'NominalInput',
    category: 'actions-forms',
    categoryLabel: 'Aksi & Form',
    variantCountLabel: '3 size',
    filePath: 'src/components/ui/NominalInput.tsx',
    summary: 'Input nominal integer Rupiah (IDR) dengan chip Rp, pemisah ribuan otomatis, tombol preset nominal cepat, dan ukuran sm/md/lg.',
    props: [
      { name: 'label', type: 'string', defaultValue: '-', description: 'Label field nominal' },
      { name: 'value', type: 'number', defaultValue: '0', description: 'Nilai integer IDR saat ini (>= 0)' },
      { name: 'onChange', type: '(value: number) => void', defaultValue: '-', description: 'Dipanggil saat nilai diketik atau tombol preset dipilih' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Skala tinggi input, teks angka, dan tombol preset' },
      { name: 'presets', type: 'number[]', defaultValue: '[]', description: 'Daftar tombol nominal cepat' },
      { name: 'helperText', type: 'string', defaultValue: 'undefined', description: 'Keterangan bantu misal sisa saldo tersedia' },
      { name: 'error', type: 'string', defaultValue: 'undefined', description: 'Pesan error validasi nominal' },
      { name: 'disabled', type: 'boolean', defaultValue: 'false', description: 'Menonaktifkan input dan tombol preset' },
    ],
  },
  {
    id: 'card',
    name: 'Card',
    category: 'containers-dialogs',
    categoryLabel: 'Container & Dialog',
    variantCountLabel: '4 var',
    filePath: 'src/components/ui/Card.tsx',
    summary: 'Wadah Claymorphism dengan 4 varian permukaan (default, elevated/ocean, savings/mint, inset) dan 3 skala ukuran (sm, md, lg).',
    props: [
      { name: 'variant', type: "'default' | 'inset' | 'elevated' | 'savings'", defaultValue: "'default'", description: 'Gaya permukaan kartu' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Skala padding dan radius sudut kartu' },
      { name: 'padding', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Alias opsional untuk padding kartu bila size tidak diisi' },
      { name: 'className', type: 'string', defaultValue: "''", description: 'Class Tailwind tambahan opsional' },
      { name: 'children', type: 'ReactNode', defaultValue: '-', description: 'Isi komponen di dalam kartu' },
    ],
  },
  {
    id: 'modal',
    name: 'Modal',
    category: 'containers-dialogs',
    categoryLabel: 'Container & Dialog',
    variantCountLabel: '3 size',
    filePath: 'src/components/ui/Modal.tsx',
    summary: 'Dialog responsif Claymorphism (bottom-sheet di ponsel, dialog terpusat di desktop) dengan tombol Escape, backdrop close, dan 3 lebar (sm, md, lg).',
    props: [
      { name: 'open', type: 'boolean', defaultValue: 'false', description: 'Mengontrol tampil atau tertutupnya dialog' },
      { name: 'onClose', type: '() => void', defaultValue: '-', description: 'Dipanggil saat backdrop, tombol X, atau tombol Escape ditekan' },
      { name: 'title', type: 'string', defaultValue: '-', description: 'Judul utama dialog' },
      { name: 'description', type: 'string', defaultValue: 'undefined', description: 'Deskripsi ringkas di bawah judul' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Lebar maksimum modal di desktop (sm, md, lg)' },
      { name: 'footer', type: 'ReactNode', defaultValue: 'undefined', description: 'Slot tombol aksi di bagian bawah dialog' },
    ],
  },
  {
    id: 'confirm-dialog',
    name: 'ConfirmDialog',
    category: 'containers-dialogs',
    categoryLabel: 'Container & Dialog',
    variantCountLabel: '3 var',
    filePath: 'src/components/ui/ConfirmDialog.tsx',
    summary: 'Dialog konfirmasi terstandar untuk aksi penting seperti menghapus item timeline atau Selesai Hari Ini dengan pilihan ukuran sm/md/lg.',
    props: [
      { name: 'open', type: 'boolean', defaultValue: 'false', description: 'Status buka/tutup dialog konfirmasi' },
      { name: 'onClose', type: '() => void', defaultValue: '-', description: 'Dipanggil saat user membatalkan konfirmasi' },
      { name: 'onConfirm', type: '() => void', defaultValue: '-', description: 'Dipanggil saat tombol konfirmasi ditekan' },
      { name: 'title', type: 'string', defaultValue: '-', description: 'Judul pertanyaan konfirmasi' },
      { name: 'message', type: 'string', defaultValue: '-', description: 'Penjelasan dampak aksi yang akan dijalankan' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'sm'", description: 'Lebar dialog konfirmasi (sm, md, lg)' },
      { name: 'variant', type: "'primary' | 'danger' | 'savings'", defaultValue: "'primary'", description: 'Varian tombol konfirmasi utama' },
      { name: 'loading', type: 'boolean', defaultValue: 'false', description: 'Menampilkan loading saat proses berjalan' },
    ],
  },
  {
    id: 'badge',
    name: 'Badge',
    category: 'feedback-status',
    categoryLabel: 'Status & Umpan Balik',
    variantCountLabel: '5 var',
    filePath: 'src/components/ui/Badge.tsx',
    summary: 'Label status fungsional bergaya mini-clay dengan kontras WCAG AA dan 3 pilihan ukuran (sm, md, lg).',
    props: [
      { name: 'variant', type: "'neutral' | 'info' | 'success' | 'warning' | 'danger'", defaultValue: "'neutral'", description: 'Warna semantik badge status' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Ukuran teks dan padding badge (sm, md, lg)' },
      { name: 'icon', type: 'ReactNode', defaultValue: 'undefined', description: 'Ikon opsional di sebelah kiri teks status' },
      { name: 'children', type: 'ReactNode', defaultValue: '-', description: 'Label status singkat' },
    ],
  },
  {
    id: 'alert',
    name: 'Alert',
    category: 'feedback-status',
    categoryLabel: 'Status & Umpan Balik',
    variantCountLabel: '4 var',
    filePath: 'src/components/ui/Alert.tsx',
    summary: 'Banner pesan umpan balik Claymorphism dengan emblem ikon 3D, slot action shortcut, dan 3 ukuran (sm, md, lg).',
    props: [
      { name: 'variant', type: "'info' | 'success' | 'warning' | 'danger'", defaultValue: "'info'", description: 'Tingkat urgensi dan warna alert' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Skala padding, ikon, dan teks alert (sm, md, lg)' },
      { name: 'title', type: 'string', defaultValue: 'undefined', description: 'Judul singkat alert opsional' },
      { name: 'message', type: 'string', defaultValue: '-', description: 'Isi pesan utama alert' },
      { name: 'action', type: 'ReactNode', defaultValue: 'undefined', description: 'Tombol aksi langsung di dalam alert' },
    ],
  },
  {
    id: 'progress-bar',
    name: 'ProgressBar',
    category: 'feedback-status',
    categoryLabel: 'Status & Umpan Balik',
    variantCountLabel: '3 tone',
    filePath: 'src/components/ui/ProgressBar.tsx',
    summary: 'Indikator visual persentase pemakaian jatah harian dengan track cekung, fill 3D glossy, dan 3 ketebalan (sm, md, lg).',
    props: [
      { name: 'value', type: 'number', defaultValue: '0', description: 'Nilai terpakai saat ini' },
      { name: 'max', type: 'number', defaultValue: '100', description: 'Batas total maksimal (total_allowance)' },
      { name: 'tone', type: "'default' | 'warning' | 'danger'", defaultValue: "'default'", description: 'Warna bar progres sesuai kondisi sisa jatah' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Ketebalan track progress bar (sm, md, lg)' },
      { name: 'label', type: 'string', defaultValue: "'Progres pemakaian jatah'", description: 'Label aksesibilitas untuk pembaca layar' },
    ],
  },
  {
    id: 'empty-state',
    name: 'EmptyState',
    category: 'feedback-status',
    categoryLabel: 'Status & Umpan Balik',
    variantCountLabel: '3 size',
    filePath: 'src/components/ui/EmptyState.tsx',
    summary: 'Tampilan kosong informatif bergaya clay inset dengan emblem ikon 3D dan pilihan ukuran sm/md/lg.',
    props: [
      { name: 'icon', type: 'ReactNode', defaultValue: 'undefined', description: 'Ikon ilustratif yang relevan dengan konteks data' },
      { name: 'title', type: 'string', defaultValue: '-', description: 'Judul singkat kondisi kosong' },
      { name: 'description', type: 'string', defaultValue: '-', description: 'Penjelasan langkah berikutnya bagi pengguna' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Skala ruang vertikal dan ukuran emblem (sm, md, lg)' },
      { name: 'action', type: 'ReactNode', defaultValue: 'undefined', description: 'Tombol aksi utama di bawah deskripsi' },
    ],
  },
  {
    id: 'avatar',
    name: 'Avatar',
    category: 'identity-profile',
    categoryLabel: 'Identitas & Profil',
    variantCountLabel: '3 var',
    filePath: 'src/components/ui/Avatar.tsx',
    summary: 'Avatar profil pengguna bergaya Claymorphism yang otomatis membuat inisial dari nama dan mendukung foto unggahan (src) dengan fallback aman.',
    props: [
      { name: 'name', type: 'string', defaultValue: '-', description: 'Nama lengkap pengguna untuk inisial otomatis dan teks alt aksesibilitas' },
      { name: 'src', type: 'string | null', defaultValue: 'undefined', description: 'URL foto profil unggahan; fallback ke inisial bila kosong atau gagal muat' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Dimensi kotak avatar (36px, 44px, 64px)' },
      { name: 'variant', type: "'brand' | 'savings' | 'soft'", defaultValue: "'brand'", description: 'Varian warna latar Claymorphism saat mode inisial' },
      { name: 'className', type: 'string', defaultValue: "''", description: 'Class Tailwind tambahan opsional' },
    ],
  },
  {
    id: 'profile-chip',
    name: 'ProfileChip',
    category: 'identity-profile',
    categoryLabel: 'Identitas & Profil',
    variantCountLabel: '2 var',
    filePath: 'src/components/ui/ProfileChip.tsx',
    summary: 'Komponen profil ringkas untuk header atau kartu akun yang menggabungkan Avatar, nama tampilan, subjudul (email/timezone), dan aksi klik ke /profil.',
    props: [
      { name: 'name', type: 'string', defaultValue: '-', description: 'Nama pengguna yang ditampilkan menonjol' },
      { name: 'subtitle', type: 'string', defaultValue: 'undefined', description: 'Subjudul opsional seperti email atau zona waktu aktif' },
      { name: 'avatarUrl', type: 'string | null', defaultValue: 'undefined', description: 'URL foto profil pengguna opsional' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", defaultValue: "'md'", description: 'Skala ukuran chip dan avatar di dalamnya (sm, md, lg)' },
      { name: 'variant', type: "'clay' | 'soft'", defaultValue: "'clay'", description: 'Permukaan ceramic putih atau soft sky-mint clay' },
      { name: 'avatarVariant', type: "'brand' | 'savings' | 'soft'", defaultValue: "'brand'", description: 'Warna avatar inisial di sisi kiri' },
      { name: 'onClick', type: '() => void', defaultValue: 'undefined', description: 'Bila diisi, render sebagai tombol interaktif dengan ikon chevron' },
    ],
  },
]
