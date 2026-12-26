# DESIGN SYSTEM — GoFinance

Panduan visual, design token, katalog UI Primitives reusable, dan spesifikasi halaman dokumentasi komponen (`/design-system`) untuk aplikasi web **GoFinance** (SemiMobile Responsive).

Acuan terkait:
- [PRD.md](file:///D:/PROJECT/GoFinance/agents/PRD.md)
- [COMPONENT_ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/COMPONENT_ARCHITECTURE.md)
- [ROADMAP_FRONTEND.md](file:///D:/PROJECT/GoFinance/agents/ROADMAP_FRONTEND.md)

---

## 1. Identitas Visual & Prinsip Desain

GoFinance mengusung arah visual **Claymorphism / Neo-Skeuomorphism (3D Glossy / Jelly UI)** dengan palet **Hijau Emerald, Biru Cyan-Ocean, dan Putih Cerah** sesuai arahan pemilik produk.

- **Dial Desain**: `ENERGY 2 / RHYTHM 2 / MOTION 2` (segar, berdimensi 3D lembut, taktil, namun tetap jernih untuk membaca nominal harian).
- **4 Pilar Visual Claymorphism GoFinance**:
  1. **Inner highlight & inner shadow (efek 3D cembung)**: cahaya putih terang di tepi dalam atas-kiri dipadukan bayangan dalam lembut di kanan-bawah untuk tombol, kartu, dan emblem; sebaliknya field input & track progress dibuat cekung (*inset*) agar kontras interaksinya nyata.
  2. **Gradasi warna halus (Cyan-Teal -> Emerald & Putih)**: transisi `#0D828A -> #0E7490 -> #047857` memberi dimensi segar tanpa norak, dengan setiap titik warna tetap memenuhi rasio kontras WCAG AA (`>= 4.59:1` dengan teks putih).
  3. **Outer drop shadow senada**: bayangan luar lembut berwarna teal/ocean/emerald membuat tombol dan kartu tampak melayang bersih di atas latar putih-biru-mint.
  4. **Border tipis semi-transparan & sudut membulat lembut**: `border` putih/tinted semi-transparan menjaga tepi tetap tajam dan modern (`rounded-2xl` tombol/input, `rounded-[24px]` kartu, `rounded-[28px]` modal).

1. **Pemisahan Visual Dua Kantong Utama**:
   - **Saldo Utama (Operasional)**: permukaan gradasi putih-ke-biru langit (`#FFFFFF -> #F0F9FF -> #E0F2FE`) dengan teks Ocean Ink `#082F49` dan tombol primer gradasi Biru-Teal-Hijau.
   - **Tabungan (Brankas Aman / Terkunci)**: permukaan gradasi putih-ke-mint emerald (`#FFFFFF -> #ECFDF5 -> #D1FAE5`) dengan teks Emerald `#065F46` untuk menegaskan konsep *"saldo ya saldo, nabung ya nabung"*.
2. **Angka Uang Mudah Dipindai**:
   - Seluruh angka Rupiah memakai `font-variant-numeric: tabular-nums` agar digit sejajar vertikal di kartu, timeline, dan daftar riwayat.
   - Jangan gunakan karakter em dash pada teks UI; gunakan koma, titik, titik dua, atau tanda kurung.
3. **Aksesibilitas & Interaksi Nyaman (WCAG AA + Sentuh)**:
   - Rasio kontras teks normal minimal `4.5:1` pada seluruh area gradasi, teks besar (`>= 18px`) dan batas input/fokus minimal `3:1`.
   - Ukuran *tap target* tombol dan kontrol interaktif minimal `44px x 44px` dengan jarak antar tombol memadai (`>= 8px`).
   - Setiap elemen interaktif aktif memakai `cursor: pointer`, ring fokus `:focus-visible` yang jelas, serta navigasi keyboard (`Tab`, `Enter`/`Space`, `Escape` untuk menutup modal).
   - Ikon menggunakan paket **Boxicons (`react-icons/bi`)** secara konsisten tanpa emoji dekoratif.

---

## 2. Design Tokens (Tailwind CSS)

### 2.1 Palet Warna & Gradasi (Terverifikasi Kontras WCAG AA)

| Token | Nilai | Peruntukan | Rasio Kontras Teruji |
|---|---|---|---|
| `body-canvas` | `linear-gradient(155deg, #F0F9FF, #FFFFFF, #ECFDF5)` | Latar halaman utama cerah biru-putih-hijau | Teks `#082F49` -> `13.02:1` – `13.88:1` |
| `bg-surface` | `#FFFFFF` (tint `#F0FDFA`) | Permukaan kartu, modal, input | Teks `#082F49` -> `13.88:1` |
| `text-primary` | `#082F49` | Judul, nominal utama, label penting | `>= 12.10:1` pada semua surface terang |
| `text-secondary` | `#33546A` | Subjudul, metadata waktu, deskripsi | `8.02:1` di `#FFFFFF`, `6.99:1` di `#E0F2FE` |
| `border-control` | `#4E7B96` | Border input & tombol outline | `4.57:1` di `#FFFFFF` (lolos 3:1 & 4.5:1) |
| `brand-gradient` | `#0369A1 -> #0E7490 -> #047857` | Tombol primer, active nav, progress bar | Teks `#FFFFFF` -> `5.36:1` – `5.93:1` |
| `savings-gradient` | `#047857 -> #0F766E` | Aksi Nabung / Tabungan | Teks `#FFFFFF` -> `5.47:1` – `5.48:1` |
| `savings-surface` | `#FFFFFF -> #ECFDF5 -> #D1FAE5` | Kartu Tabungan terpisah | Teks `#065F46` -> `6.78:1` – `7.68:1` |
| `warning-soft` | `#FEF3C7` | Alert peringatan / status jatah menipis | Teks `#92400E` -> `6.37:1` |
| `danger-gradient` | `#DC2626 -> #B91C1C` | Tombol hapus & aksi destruktif | Teks `#FFFFFF` -> `4.83:1` – `6.47:1` |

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

- **`EmptyState`** (`icon`, `title`, `description`, `size`, `action`): tampilan kosong yang informatif untuk kondisi belum ambil jatah, belum ada transaksi, atau riwayat masih kosong.
- **`ConfirmDialog`** (`open`, `onClose`, `onConfirm`, `title`, `message`, `size`, `confirmLabel`, `variant`, `loading`): dialog konfirmasi terstandar untuk hapus item timeline atau aksi **Selesai Hari Ini**.

### 3.10 `Avatar` & `ProfileChip` (`src/components/ui/Avatar.tsx`, `src/components/ui/ProfileChip.tsx`)

- **`Avatar`**: menampilkan foto profil (`src` dengan `alt` dan dimensi eksplisit) atau inisial nama otomatis dalam bingkai Claymorphism 3D (`name`, `src?`, `size: 'sm' | 'md' | 'lg'`, `variant: 'brand' | 'savings' | 'soft'`).
- **`ProfileChip`**: kartu/tombol profil ringkas yang menggabungkan `Avatar`, nama tampilan, dan subjudul opsional (`email` atau zona waktu) dengan dukungan `size: 'sm' | 'md' | 'lg'` dan `onClick` untuk menuju halaman `/profil`. Di header aplikasi, `ProfileChip` menampilkan Avatar + Nama saja agar ringkas.

### 3.11 `InfoTooltip` (`src/components/ui/InfoTooltip.tsx`) & Aturan Kartu Minimalis

| Prop | Type | Default | Description |
|---|---|---|---|
| `content` | `string` | - | Teks penjelasan yang tampil saat tombol `(i)` diklik/disentuh |
| `title` | `string` | `undefined` | Judul singkat opsional di atas isi tooltip |
| `label` | `string` | `'Lihat informasi tambahan'` | `aria-label` aksesibilitas tombol pemicu |
| `size` | `'sm' \| 'md' \| 'lg'` | `'md'` | Dimensi tombol pemicu (`36px`, `44px`, `48px`) dan lebar popover |
| `tone` | `'brand' \| 'savings' \| 'neutral'` | `'brand'` | Gaya warna tombol `(i)` sesuai permukaan kartu |
| `align` | `'left' \| 'right'` | `'right'` | Perataan popover agar tidak keluar layar |

- **Aturan Kartu Minimalis & Skala Produk (`size="sm"`)**:
  - Kartu metrik (`SaldoCard`, `TabunganCard`, kartu profil) menampilkan **Ikon + Judul + Angka Utama + Tombol Aksi 1 baris** tanpa subtitle/microcopy permanen; penjelasan aturan dipindahkan ke **`InfoTooltip` `(i)`**.
  - Seluruh halaman produk GoFinance menggunakan skala ringkas **`size="sm"`** secara seragam, sedangkan `/design-system` tetap menyediakan switcher `sm` / `md` / `lg`.
  - Logo resmi aplikasi menggunakan **`/logo-gofinance.png`** (`512x512` PNG — filosofi 3 lapisan kantong dana).

---

## 4. Spesifikasi Halaman Dokumentasi Internal (`/design-system`)

Agar seluruh komponen bisa dicek langsung di browser sebelum dan sesudah dirakit menjadi halaman produk, frontend menyediakan route **`/design-system`** (tersedia tanpa login untuk mempermudah inspeksi developer):

1. **Header Ringkas**: logo GoFinance + badge `CLAY DESIGN SYSTEM V1.0` + kotak pencarian cepat `Cari komponen...` (`Ctrl+K` / ketik langsung) dan tautan kembali ke aplikasi.
2. **Sidebar Kategori**: daftar seluruh komponen dikelompokkan rapi:
   - *UI Primitives*: `Button`, `Input`, `NominalInput`, `Card`, `Modal`, `ConfirmDialog`, `Badge`, `Alert`, `ProgressBar`, `EmptyState`, `InfoTooltip`, `Avatar`, `ProfileChip`.
   - *Domain Preview* *(mode mock props statis)*: `SaldoCard`, `TabunganCard`, `AllowancePanel`, `TimelineList`, `HistorySummaryCard`.
   Setiap item sidebar menampilkan jumlah varian (`3 var`, `6 var`, dst.) yang dimilikinya.
3. **Area Konten Utama**:
   - **Live Interactive Preview + Pemilih Ukuran (`sm` / `md` / `lg`)**: setiap komponen memiliki tombol pengubah ukuran yang langsung memengaruhi preview komponen.
   - **Blok Kode Penggunaan (TSX)** dengan tombol **`Salin Kode`** yang menyesuaikan ukuran & prop aktif.
   - **Tabel Props Terstruktur**: kolom `Prop`, `Type`, `Default`, dan `Description` yang otomatis selaras dengan spesifikasi komponen.
   - **Navigasi Bawah**: kartu **Sebelumnya** & **Selanjutnya** untuk berpindah antar komponen secara berurutan.
