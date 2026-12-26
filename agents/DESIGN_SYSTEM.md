# DESIGN SYSTEM — GoFinance

Panduan visual, design token, katalog UI Primitives reusable, dan spesifikasi halaman dokumentasi komponen (`/design-system`) untuk aplikasi web **GoFinance** (SemiMobile Responsive).

Acuan terkait:
- [PRD.md](file:///D:/PROJECT/GoFinance/agents/PRD.md)
- [COMPONENT_ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/COMPONENT_ARCHITECTURE.md)
- [ROADMAP_FRONTEND.md](file:///D:/PROJECT/GoFinance/agents/ROADMAP_FRONTEND.md)

---

## 1. Identitas Visual & Prinsip Desain

GoFinance adalah aplikasi **disiplin keuangan harian pribadi**. Karakternya harus terasa **jernih, tenang, dan akuntabel seperti buku kas harian yang rapi**, bukan tampilan SaaS generik ungu-biru atau mode gelap tanpa alasan.

1. **Pemisahan Visual Dua Kantong Utama**:
   - **Saldo Utama (Operasional)**: memakai aksen **Deep Navy (`#1E3A5F`)** pada permukaan putih bersih (`#FFFFFF`) agar terasa operasional dan fleksibel.
   - **Tabungan (Brankas Aman / Terkunci)**: memakai palet **Forest Emerald (`#047857` / `#065F46`)** dengan permukaan lembut `#ECFDF5` untuk menegaskan konsep *"saldo ya saldo, nabung ya nabung"* secara instan bahkan sebelum membaca angka.
2. **Angka Uang Mudah Dipindai**:
   - Seluruh angka Rupiah memakai `font-variant-numeric: tabular-nums` agar digit sejajar vertikal di kartu, timeline, dan daftar riwayat.
   - Jangan gunakan karakter em dash pada teks UI; gunakan koma, titik, titik dua, atau tanda kurung.
3. **Aksesibilitas & Interaksi Nyaman (WCAG AA + Sentuh)**:
   - Rasio kontras teks normal minimal `4.5:1`, teks besar (`>= 18px`) dan batas input/fokus minimal `3:1`.
   - Ukuran *tap target* tombol dan kontrol interaktif minimal `44px x 44px` dengan jarak antar tombol memadai (`>= 8px`).
   - Setiap elemen interaktif aktif memakai `cursor: pointer`, ring fokus `:focus-visible` yang jelas, serta navigasi keyboard (`Tab`, `Enter`/`Space`, `Escape` untuk menutup modal).
   - Hindari dekorasi kosong (tanpa emoji pada teks UI, tanpa glow berlebihan, tanpa kartu bersarang berulang-ulang). Ikon menggunakan paket **Boxicons (`react-icons/bi`)** secara konsisten.

---

## 2. Design Tokens (Tailwind CSS)

### 2.1 Palet Warna (Terverifikasi Kontras WCAG AA)

| Token | Hex | Peruntukan | Rasio Kontras Teruji |
|---|---|---|---|
| `bg-canvas` | `#F8FAFC` | Latar halaman utama (light theme) | Dasar `#0F172A` -> `17.06:1` |
| `bg-surface` | `#FFFFFF` | Latar kartu, modal, input | Dasar `#0F172A` -> `17.85:1` |
| `text-primary` | `#0F172A` | Judul, nominal utama, label penting | `17.85:1` di atas `#FFFFFF` |
| `text-secondary` | `#475569` | Subjudul, metadata waktu, deskripsi | `7.58:1` di atas `#FFFFFF` |
| `text-muted` | `#64748B` | Caption sekunder, placeholder terukur | `4.76:1` di atas `#FFFFFF` |
| `border-subtle` | `#E2E8F0` | Pemisah antar kartu/baris non-interaktif | Dipakai bersama kontras surface |
| `border-control` | `#64748B` | Border input & kontrol interaktif (3:1+) | `4.76:1` di atas `#FFFFFF` |
| `brand-primary` | `#1E3A5F` | Tombol primer, aksen Saldo Utama, active nav | Teks `#FFFFFF` -> `11.50:1` |
| `brand-primary-hover` | `#172D4A` | Status hover tombol primer | Teks `#FFFFFF` -> `13.90:1` |
| `brand-soft` | `#EFF6FF` | Latar badge info / highlight Saldo Utama | Teks `#1E3A5F` -> `10.57:1` |
| `savings-accent` | `#047857` | Tombol/ikon Tabungan, status Nabung/Sukses | Teks `#FFFFFF` -> `5.48:1` |
| `savings-text` | `#065F46` | Teks utama di dalam kartu Tabungan | `7.29:1` di atas `#ECFDF5` |
| `savings-soft` | `#ECFDF5` | Latar kartu Tabungan & badge sukses | Kontras jelas dari `#FFFFFF` |
| `warning-text` | `#92400E` | Badge status `Jatah Menipis` / `Berjalan` | `6.37:1` di atas `#FEF3C7` |
| `warning-soft` | `#FEF3C7` | Latar alert/badge peringatan | Pasangan `#92400E` |
| `danger-primary` | `#B91C1C` | Tombol hapus, teks error input | `6.47:1` di atas `#FFFFFF` |
| `danger-text` | `#991B1B` | Teks banner error / alert bahaya | `7.60:1` di atas `#FEF2F2` |
| `danger-soft` | `#FEF2F2` | Latar banner error | Pasangan `#991B1B` |

### 2.2 Tipografi & Skala Ukuran

- **Font Sans**: `'Plus Jakarta Sans', 'Inter', system-ui, -apple-system, sans-serif` (bersih untuk angka dan label bahasa Indonesia).
- **Angka Nominal**: wajib memakai class `tabular-nums font-semibold tracking-tight`.
- **Skala Responsif**:
  - `display-amount`: `text-2xl sm:text-3xl font-bold tabular-nums` (nominal Saldo Utama, Tabungan, Sisa Jatah).
  - `page-title`: `text-xl sm:text-2xl font-bold text-[#0F172A]`.
  - `section-title`: `text-base sm:text-lg font-semibold text-[#0F172A]`.
  - `body`: `text-sm sm:text-base text-[#0F172A]`.
  - `caption`: `text-xs text-[#475569]`.

### 2.3 Radius, Elevasi & Breakpoint SemiMobile

- **Border Radius**:
  - `rounded-lg` (`8px`): tombol, input field, badge kotak/tag.
  - `rounded-xl` (`12px`): kartu standar (`Card`), item timeline.
  - `rounded-2xl` (`16px`): modal/dialog.
  - `rounded-full`: khusus badge status ringkas dan progress bar track.
- **Elevasi**:
  - Mayoritas elemen duduk datar dengan border `1px` untuk menjaga hierarki yang tenang.
  - Shadow hanya dipakai pada `Modal` (`shadow-xl`), `elevated` Card bila perlu fokus, dan bottom navigation bar (`shadow-sm`).
- **3 State Layout SemiMobile**:
  1. **Mobile (`< 640px`)**: 1 kolom penuh, padding kompak (`px-4 py-4`), bottom navigation tetap terlihat dengan `pb-24` pada konten agar elemen terbawah tidak tertutup, tanpa horizontal scroll.
  2. **Tablet (`640px - 1023px`)**: container terpusat nyaman (`max-w-3xl`), kartu Saldo Utama dan Tabungan berdampingan `grid-cols-2`, panel Jatah dan Timeline menyusul rapi di bawahnya.
  3. **Desktop (`>= 1024px`)**: top navigation penuh, layout grid 2 kolom proporsional (`max-w-5xl`, kiri untuk Saldo Utama + Tabungan + Panel Jatah, kanan untuk Timeline Aktivitas Hari Ini).

---

## 3. Katalog UI Primitives (`src/components/ui/`)

Seluruh komponen di `src/components/ui/` bersifat **murni UI (presentational)**, tidak mengenal API/bisnis GoFinance, menerima props bertipe TypeScript eksplisit, dan dapat dipakai ulang di halaman mana pun.

### 3.1 `Button` (`src/components/ui/Button.tsx`)

| Prop | Type | Default | Description |
|---|---|---|---|
| `variant` | `'primary' \| 'secondary' \| 'outline' \| 'ghost' \| 'danger' \| 'savings'` | `'primary'` | Gaya visual tombol sesuai konteks aksi |
| `size` | `'sm' \| 'md' \| 'lg'` | `'md'` | Dimensi tinggi (`sm: 36px`, `md: 44px`, `lg: 48px`) |
| `type` | `'button' \| 'submit' \| 'reset'` | `'button'` | Tipe HTML button |
| `loading` | `boolean` | `false` | Menampilkan indikator proses dan menonaktifkan klik |
| `disabled` | `boolean` | `false` | Menonaktifkan tombol dengan cursor `not-allowed` |
| `fullWidth` | `boolean` | `false` | Membuat tombol melebar `100%` |
| `leftIcon` | `ReactNode` | `undefined` | Ikon opsional di sebelah kiri label |
| `children` | `ReactNode` | - | Label utama tombol |

### 3.2 `Input` (`src/components/ui/Input.tsx`)

| Prop | Type | Default | Description |
|---|---|---|---|
| `id` | `string` | `auto` | Atribut `id` yang terhubung ke `<label htmlFor>` |
| `label` | `string` | - | Label terlihat di atas input |
| `description` | `string` | `undefined` | Teks helper deskripsi di bawah input |
| `error` | `string` | `undefined` | Pesan kesalahan validasi (ditampilkan jelas dengan teks merah + ikon) |
| `size` | `'sm' \| 'md' \| 'lg'` | `'md'` | Ukuran tinggi trigger input (`md >= 44px`) |
| `variant` | `'inset' \| 'outline'` | `'outline'` | Gaya permukaan field input |
| `leftIcon` | `ReactNode` | `undefined` | Ikon opsional di sisi kiri input |
| `rightSlot` | `ReactNode` | `undefined` | Aksi sisi kanan (misal toggle show/hide password) |
| `disabled` | `boolean` | `false` | Menonaktifkan interaksi input |

### 3.3 `NominalInput` (`src/components/ui/NominalInput.tsx`)
Input khusus bilangan bulat Rupiah (`IDR`) yang menampilkan format ribuan yang mudah dibaca, prefiks `Rp`, dan tombol preset nominal cepat opsional.

| Prop | Type | Default | Description |
|---|---|---|---|
| `label` | `string` | - | Label field nominal |
| `value` | `number` | `0` | Nilai integer IDR saat ini (`>= 0`) |
| `onChange` | `(value: number) => void` | - | Callback ketika nominal diubah atau preset dipilih |
| `presets` | `number[]` | `[]` | Daftar tombol cepat (misal `[10000, 20000, 50000]`) |
| `error` | `string` | `undefined` | Pesan error validasi nominal |
| `helperText` | `string` | `undefined` | Keterangan tambahan (misal sisa saldo tersedia) |
| `disabled` | `boolean` | `false` | Menonaktifkan input dan tombol preset |

### 3.4 `Card` (`src/components/ui/Card.tsx`)

| Prop | Type | Default | Description |
|---|---|---|---|
| `variant` | `'default' \| 'inset' \| 'elevated' \| 'savings'` | `'default'` | Gaya permukaan kartu (`savings` memakai latar `#ECFDF5`) |
| `padding` | `'sm' \| 'md' \| 'lg'` | `'md'` | Ruang dalam kartu (`12px`, `16px/20px`, `24px`) |
| `className` | `string` | `''` | Class tambahan opsional |
| `children` | `ReactNode` | - | Konten di dalam kartu |

### 3.5 `Modal` (`src/components/ui/Modal.tsx`)
Dialog responsif (tampil sebagai modal terpusat di tablet/desktop dan sheet nyaman di mobile), mendukung penutupan via tombol `Escape` dan backdrop click.

| Prop | Type | Default | Description |
|---|---|---|---|
| `open` | `boolean` | `false` | Mengontrol tampil/tidaknya modal |
| `onClose` | `() => void` | - | Dipanggil saat user menutup modal atau menekan `Escape` |
| `title` | `string` | - | Judul dialog di header modal |
| `description` | `string` | `undefined` | Ringkasan singkat di bawah judul modal |
| `size` | `'sm' \| 'md' \| 'lg'` | `'md'` | Lebar maksimal dialog di layar besar |
| `children` | `ReactNode` | - | Konten utama form/informasi |
| `footer` | `ReactNode` | `undefined` | Slot aksi tombol di bagian bawah modal |

### 3.6 `Badge` (`src/components/ui/Badge.tsx`)

| Prop | Type | Default | Description |
|---|---|---|---|
| `variant` | `'neutral' \| 'info' \| 'success' \| 'warning' \| 'danger'` | `'neutral'` | Warna semantik label status |
| `size` | `'sm' \| 'md'` | `'md'` | Ukuran badge |
| `icon` | `ReactNode` | `undefined` | Ikon penjelas status opsional |
| `children` | `ReactNode` | - | Teks status singkat |

### 3.7 `Alert` (`src/components/ui/Alert.tsx`)

| Prop | Type | Default | Description |
|---|---|---|---|
| `variant` | `'info' \| 'success' \| 'warning' \| 'danger'` | `'info'` | Tingkat pesan umpan balik |
| `title` | `string` | `undefined` | Judul singkat alert |
| `message` | `string` | - | Isi pesan utama yang harus jelas dan actionable |
| `action` | `ReactNode` | `undefined` | Tombol aksi langsung (misal shortcut **Sesuaikan Jatah Sekarang**) |

### 3.8 `ProgressBar` (`src/components/ui/ProgressBar.tsx`)

| Prop | Type | Default | Description |
|---|---|---|---|
| `value` | `number` | `0` | Nilai terpakai saat ini |
| `max` | `number` | `100` | Nilai maksimal (batas jatah) |
| `tone` | `'default' \| 'warning' \| 'danger'` | `'default'` | Warna bar progres berdasarkan sisa |
| `label` | `string` | `undefined` | Label aksesibilitas `aria-label` |

### 3.9 `EmptyState` & `ConfirmDialog`

- **`EmptyState`** (`icon`, `title`, `description`, `action`): tampilan kosong yang informatif untuk kondisi belum ambil jatah, belum ada transaksi, atau riwayat masih kosong.
- **`ConfirmDialog`** (`open`, `onClose`, `onConfirm`, `title`, `message`, `confirmLabel`, `variant`, `loading`): dialog konfirmasi terstandar untuk hapus item timeline atau aksi **Selesai Hari Ini**.

---

## 4. Spesifikasi Halaman Dokumentasi Internal (`/design-system`)

Agar seluruh komponen bisa dicek langsung di browser sebelum dan sesudah dirakit menjadi halaman produk, frontend menyediakan route **`/design-system`** (tersedia tanpa login untuk mempermudah inspeksi developer):

1. **Header Ringkas**: logo GoFinance + badge `DESIGN SYSTEM V1.0` + kotak pencarian cepat `Cari komponen...` (`Ctrl+K` / ketik langsung) dan tautan kembali ke aplikasi.
2. **Sidebar Kategori**: daftar seluruh komponen dikelompokkan rapi:
   - *UI Primitives*: `Button`, `Input`, `NominalInput`, `Card`, `Modal`, `Badge`, `Alert`, `ProgressBar`, `EmptyState`, `ConfirmDialog`.
   - *Domain Preview* *(mode mock props statis)*: `SaldoCard`, `TabunganCard`, `AllowancePanel`, `TimelineList`, `HistorySummaryCard`.
   Setiap item sidebar menampilkan jumlah varian (`3 var`, `5 var`, dst.) yang dimilikinya.
3. **Area Konten Utama**:
   - **Live Interactive Preview**: mencoba klik tombol, mengetik di `NominalInput` dengan preset, membuka `Modal`, mengganti state `AllowancePanel` (`NONE` / `OPEN` / `CLOSED_MANUAL`).
   - **Tabel Props Terstruktur**: kolom `Prop`, `Type`, `Default`, dan `Description` yang otomatis selaras dengan spesifikasi komponen.
   - **Navigasi Bawah**: kartu **Sebelumnya** & **Selanjutnya** untuk berpindah antar komponen secara berurutan.
