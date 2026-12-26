# ROADMAP FRONTEND — GoFinance

Peta kerja bertahap untuk **Frontend GoFinance** (**Vite + React + TypeScript + Tailwind CSS + `react-router-dom` + `react-icons/bi`**) dengan tampilan **SemiMobile Responsive** tanpa TanStack Query. Dipecah menjadi **12 fase fokus (`F01`–`F12`)** yang memisahkan **UI Components (`components/`)** dan **Logic (`hooks/`)**, serta membangun katalog UI + halaman dokumentasi `/design-system` di fase awal sebelum merakit halaman produk.

Acuan dokumen:
- [PRD.md](file:///D:/PROJECT/GoFinance/agents/PRD.md)
- [ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/ARCHITECTURE.md)
- [DATA_MODEL.md](file:///D:/PROJECT/GoFinance/agents/DATA_MODEL.md)
- [API_CONTRACT.md](file:///D:/PROJECT/GoFinance/agents/API_CONTRACT.md)
- [DESIGN_SYSTEM.md](file:///D:/PROJECT/GoFinance/agents/DESIGN_SYSTEM.md)
- [COMPONENT_ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/COMPONENT_ARCHITECTURE.md)
- [ROADMAP_BACKEND.md](file:///D:/PROJECT/GoFinance/agents/ROADMAP_BACKEND.md)

---

## Phase F01 — Setup Vite (`react-ts`), Tailwind CSS (`Design Tokens`), Router & Boxicons
**Target File**:
- `frontend/package.json`, `frontend/tsconfig.json`, `frontend/vite.config.ts`, `frontend/.env.example`
- `frontend/src/index.css`, `frontend/src/App.tsx`

**Checklist**:
- [x] Buat project Vite `react-ts` di `frontend/` dan install `tailwindcss`, `react-router-dom`, serta `react-icons`.
- [x] Siapkan `.env.example` (`VITE_API_BASE_URL=http://localhost:8080/api/v1`) dan `.env`.
- [x] Terapkan design token warna, tipografi (`tabular-nums`), radius, cursor pointer base layer, dan fokus `:focus-visible` dari [DESIGN_SYSTEM.md](file:///D:/PROJECT/GoFinance/agents/DESIGN_SYSTEM.md) ke `index.css`.
- [x] Pastikan ikon dari `react-icons/bi` ter-render dengan benar.

**Done**: `npm run dev` menyala tanpa error, token visual aktif, dan `react-icons/bi` berfungsi.

---

## Phase F02 — TypeScript Interfaces & Utilitas Format (IDR + Timezone)
**Target File**:
- `frontend/src/types/api.ts`, `frontend/src/types/finance.ts`
- `frontend/src/utils/format.ts`, `frontend/src/utils/timezone.ts`

**Checklist**:
- [x] Definisikan type response API standar 4 field (`ApiResponse<T>` berisi `code`, `status: 'OK' | 'error'`, `message`, `data: T | null`) dan seluruh DTO (`User`, `WalletSummary`, `TodaySession`, `AllowanceEntry`, `DailyTransaction`, `HistorySummaryItem`, `HistoryDetailData`).
- [x] Buat `formatIDR(amount: number): string` berbasis `Intl.NumberFormat('id-ID')` untuk integer Rupiah (`Rp 980.000`).
- [x] Buat `getClientTimezone(): string` menggunakan `Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Jakarta'`.
- [x] Buat formatter tanggal (`25 Des 2026`) dan jam lokal (`10:30`) berdasarkan `active_timezone`.

**Done**: Seluruh contract tipe data dan formatter siap dipakai tanpa `any`.

---

## Phase F03 — Typed `fetch` API Client & Error Handler
**Target File**:
- `frontend/src/api/client.ts`
- `frontend/src/api/auth.ts`
- `frontend/src/api/finance.ts`

**Checklist**:
- [x] Bangun `apiFetch<T>(path, options)` di `client.ts` yang otomatis menambahkan `Authorization: Bearer <token>` dan `X-Timezone: getClientTimezone()`.
- [x] Buat class `ApiError` yang membaca envelope `{ code, status, message, data }` (mengambil `data?.error_code` dan `data?.details` untuk mendeteksi `INSUFFICIENT_ALLOWANCE`, `INSUFFICIENT_MAIN_BALANCE`, `ALLOWANCE_BELOW_SPENT`, `VALIDATION_ERROR`, `409`).
- [x] Tangani status `401` secara terpusat (hapus token dan picu redirect ke `/login`).
- [x] Bungkus semua endpoint backend di `auth.ts` (`register`, `login`) dan `finance.ts` (`getHealth`, `getDashboard`, `adjustWallet`, `getWalletMutations`, `getSavingsLedger`, `takeAllowance`, `updateAllowance`, `deleteAllowance`, `createTransaction`, `updateTransaction`, `deleteTransaction`, `closeToday`, `getHistory`, `getHistoryDetail`).

**Done**: `getHealth()` dari frontend berhasil memanggil `GET /api/v1/health` backend dan membaca payload JSON 4 field.

---

## Phase F04 — Katalog UI Primitives Reusable (`src/components/ui/`)
**Target File**:
- `frontend/src/components/ui/Button.tsx`
- `frontend/src/components/ui/Input.tsx`
- `frontend/src/components/ui/NominalInput.tsx`
- `frontend/src/components/ui/Card.tsx`
- `frontend/src/components/ui/Modal.tsx`
- `frontend/src/components/ui/Badge.tsx`
- `frontend/src/components/ui/Alert.tsx`
- `frontend/src/components/ui/ProgressBar.tsx`
- `frontend/src/components/ui/EmptyState.tsx`
- `frontend/src/components/ui/ConfirmDialog.tsx`
- `frontend/src/components/ui/index.ts`

**Checklist**:
- [x] Bangun seluruh komponen UI Primitives 100% presentational sesuai tabel props di [DESIGN_SYSTEM.md](file:///D:/PROJECT/GoFinance/agents/DESIGN_SYSTEM.md) (tanpa memanggil `src/api/*` atau bisnis logic).
- [x] Pastikan aksesibilitas terpenuhi: tap target minimal `44px`, label `<label htmlFor>` terhubung, modal bisa ditutup via `Escape`, kontras teks & border WCAG AA.
- [x] Pastikan `NominalInput` mendukung format integer IDR + tombol preset nominal cepat.
- [x] Tambahkan `Avatar` dan `ProfileChip` (`src/components/ui/Avatar.tsx`, `ProfileChip.tsx`) dengan dukungan `size: 'sm' | 'md' | 'lg'` dan tampilkan di `/design-system`.

**Done**: Seluruh komponen UI dasar lengkap, bertipe props ketat, dan siap dipakai ulang oleh komponen domain maupun halaman docs.

---

## Phase F05 — Halaman Dokumentasi Design System (`/design-system`)
**Target File**:
- `frontend/src/components/docs/ComponentCatalogData.ts`
- `frontend/src/components/docs/PropsTable.tsx`
- `frontend/src/pages/DesignSystemPage.tsx`

**Checklist**:
- [x] Bangun `PropsTable` untuk merender tabel `Prop | Type | Default | Description` (gaya badge tipe data & default value yang bersih).
- [x] Bangun `DesignSystemPage` pada route `/design-system`:
  - Header `DESIGN SYSTEM V1.0` + pencarian cepat `Cari komponen...`.
  - Sidebar daftar kategori komponen (*UI Primitives* & *Preview Komponen Fitur*) beserta jumlah varian tiap komponen.
  - Preview interaktif varian/ukuran setiap komponen + tabel props + navigasi **Sebelumnya / Selanjutnya** di bawah konten.
- [x] *(Saat komponen fitur `F07`–`F12` selesai dibuat, daftarkan juga preview mode statis/mock-nya ke halaman ini.)*

**Done**: User dapat membuka `http://localhost:5173/design-system` dan meninjau langsung tampilan, varian, interaksi, serta dokumentasi props seluruh komponen.

---

## Phase F06 — `AuthContext`, Route Guards, `useAuthForm` & Halaman Auth
**Target File**:
- `frontend/src/context/AuthContext.tsx`
- `frontend/src/components/layout/ProtectedRoute.tsx`
- `frontend/src/hooks/useAuthForm.ts`
- `frontend/src/pages/RegisterPage.tsx`
- `frontend/src/pages/LoginPage.tsx`
- `frontend/src/App.tsx`

**Checklist**:
- [x] Bangun `AuthContext` untuk menyimpan token JWT + profil ringkas user di state & `localStorage`, lengkap dengan helper `login` dan `logout`.
- [x] Bangun `ProtectedRoute` & `PublicOnlyRoute`, serta daftarkan seluruh route (`/design-system`, `/login`, `/register`, `/`, `/riwayat`, `/riwayat/:date`).
- [x] Pisahkan logic submit register/login + mapping `fieldErrors` ke custom hook `useAuthForm.ts`.
- [x] Bangun `RegisterPage` & `LoginPage` menggunakan UI Primitives (`Card`, `Input`, `Button`, `Alert`) dengan toggle show/hide password (`BiShow`/`BiHide`), nyaman di mobile maupun desktop.

**Done**: User baru bisa mendaftar, otomatis diarahkan ke `/login`, login masuk ke `/`, dan sesi bertahan saat refresh.

---

## Phase F07 — Layout Shell SemiMobile Responsive (`AppShell`)
**Target File**:
- `frontend/src/components/layout/AppShell.tsx`

**Checklist**:
- [x] Buat `AppShell` murni presentational sesuai props di [COMPONENT_ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/COMPONENT_ARCHITECTURE.md):
  - Mobile (`< 640px`): satu kolom penuh, header ringkas (nama user, badge timezone, tombol keluar), bottom navigation (`Hari Ini`, `Riwayat`) dengan tap target `>= 44px` + `pb-24` agar konten tidak tertutup bar.
  - Tablet (`640px–1023px`) & Desktop (`>= 1024px`): top navigation bersih dan container lebar proporsional (`max-w-5xl`).
- [x] Pastikan nol horizontal overflow di seluruh lebar viewport.

**Done**: Layout shell adaptif diuji rapi pada viewport `375px`, `768px`, dan `1280px`. *(Catatan penyempurnaan final: navigasi disederhanakan menjadi Hamburger Menu di kanan + Right Slide-In Drawer untuk semua device, jam realtime `HH:mm:ss WIB`, konfirmasi logout `ConfirmDialog`, dan logo resmi `/logo-gofinance.png`.)*

---

## Phase F08 — Wallet Hooks (`useWalletActions`) & Kartu Saldo Utama (`SaldoCard`)
**Target File**:
- `frontend/src/hooks/useWalletActions.ts`
- `frontend/src/components/wallet/SaldoCard.tsx`
- `frontend/src/components/wallet/AdjustSaldoModal.tsx`
- `frontend/src/components/wallet/WalletMutationsModal.tsx`

**Checklist**:
- [x] Buat `useWalletActions.ts` untuk logic `adjustWallet`, fetch `walletMutations`, dan fetch `savingsLedger` beserta state `loading`/`error`.
- [x] Bangun `SaldoCard` (UI murni via props): tampilkan **Saldo Utama** dengan `tabular-nums`, tombol **Sesuaikan Saldo** (`+`/`-`), dan tombol **Riwayat Mutasi**.
- [x] Bangun `AdjustSaldoModal`: pilih mode `TOPUP` / `DEDUCT`, `NominalInput` dengan preset (`50.000`, `100.000`, `500.000`, `1.000.000`) + catatan opsional, tampilkan pesan error bila pengurangan melebihi `Saldo Utama`.
- [x] Bangun `WalletMutationsModal` dengan tampilan kronologis (`TOPUP`, `DEDUCT`, `ALLOWANCE_OUT`, `ALLOWANCE_REFUND`) + empty/loading/error state.

**Done**: User dapat mengisi Saldo Utama awal, menambah/mengurangi manual, dan melihat mutasi tanpa campuran logic di dalam file komponen UI.

---

## Phase F09 — Kartu Tabungan Terpisah (`TabunganCard`) & Log Dana Masuk
**Target File**:
- `frontend/src/components/wallet/TabunganCard.tsx`
- `frontend/src/components/wallet/SavingsLedgerModal.tsx`

**Checklist**:
- [x] Bangun `TabunganCard` (UI murni via props) menggunakan `Card variant="savings"` agar **jelas berbeda secara visual** dari `SaldoCard` (*saldo ya saldo, nabung ya nabung*).
- [x] Pastikan **tidak ada tombol tarik/kurangi manual** pada `TabunganCard`; hanya tampilkan total Tabungan, badge status terlindungi, dan tombol **Lihat Riwayat Masuk**.
- [x] Bangun `SavingsLedgerModal` yang membedakan badge sumber dana (`Nabung Manual`, `Sisa Hari Ini / Auto 00:00`, `Penyesuaian Edit`).

**Done**: Kartu Tabungan tampil terpisah tegas dari Saldo Utama dan hanya menampilkan log pertumbuhan Tabungan. *(Catatan penyempurnaan final: mutasi Saldo Utama & riwayat dana masuk Tabungan dipromosikan ke halaman terpisah `/mutasi` + `/mutasi/:kind/:id`, dilengkapi `InfoTooltip` pada kartu minimalis dan halaman `/tentang`.)*

---

## Phase F10 — Session Hooks & Panel Jatah / Modal Transaksi + Shortcut Anti-Minus
**Target File**:
- `frontend/src/hooks/useDashboard.ts`
- `frontend/src/hooks/useAllowanceActions.ts`
- `frontend/src/hooks/useTransactionActions.ts`
- `frontend/src/components/session/AllowancePanel.tsx`
- `frontend/src/components/session/AllowanceModal.tsx`
- `frontend/src/components/session/TransactionModal.tsx`

**Checklist**:
- [x] Buat hooks terpisah:
  - `useDashboard`: load dashboard, tampilkan banner `last_auto_closed` bila ada *catch-up* `00:00`, dan auto-refresh saat `visibilitychange`.
  - `useAllowanceActions`: logic `takeAllowance` (`POST` 1x), `updateAllowance` (`PUT` **Sesuaikan Jatah**), dan `deleteAllowance`.
  - `useTransactionActions`: logic `createTransaction`, `updateTransaction`, `deleteTransaction`, plus deteksi error `422 INSUFFICIENT_ALLOWANCE` beserta `remaining_allowance` & `shortfall`.
- [x] Bangun `AllowancePanel` (3 state: `NONE` tombol **Ambil Jatah Hari Ini**, `OPEN` tombol **Sesuaikan Jatah** + **Catat Transaksi** + **Selesai Hari Ini**, `CLOSED_*` status terkunci sampai `00:00`).
- [x] Bangun `AllowanceModal` (mode `'take'` vs `'adjust'` dengan preset `10.000`, `20.000`, `50.000`).
- [x] Bangun `TransactionModal` (tab `Pengeluaran / Jajan` vs `Nabung Manual`, mode `'create'` vs `'edit'`) + **Shortcut Anti-Minus**: saat `shortfallInfo` aktif, tampilkan tombol **"Sesuaikan Jatah Sekarang"** untuk langsung membuka `AllowanceModal` mode `'adjust'` terisi nominal rekomendasi (`total_allowance + shortfall`).

**Done**: Aturan 1x ambil jatah, penyesuaian via `PUT`, dan shortcut `INSUFFICIENT_ALLOWANCE` berjalan dengan UI dan logic yang terpisah rapi.

---

## Phase F11 — Timeline Aktivitas, `CloseDayConfirmModal` & Rakitan `DashboardPage`
**Target File**:
- `frontend/src/hooks/useCloseSession.ts`
- `frontend/src/components/session/TimelineList.tsx`
- `frontend/src/components/session/CloseDayConfirmModal.tsx`
- `frontend/src/pages/DashboardPage.tsx`

**Checklist**:
- [x] Buat `useCloseSession` untuk eksekusi manual `closeToday` (**Selesai Hari Ini**).
- [x] Bangun `TimelineList` (UI murni via props): menggabungkan `allowance_entries` dan `daily_transactions` hari ini secara kronologis dengan jam lokal (`HH:mm`), ikon Boxicons pembeda, serta tombol **Edit** & **Hapus** (lewat `ConfirmDialog`) hanya saat sesi `OPEN`.
- [x] Bangun `CloseDayConfirmModal` dengan preview nominal `Sisa Jatah` yang akan langsung masuk ke `Tabungan` dan info penguncian hari sampai `00:00`.
- [x] Rakit `DashboardPage.tsx` sebagai lem tipis yang menyambungkan hooks (`useDashboard`, `useWalletActions`, `useAllowanceActions`, `useTransactionActions`, `useCloseSession`) ke komponen UI dengan layout SemiMobile (1 kolom mobile, 2 kolom tablet, grid 2 kolom kiri/kanan di desktop `>= 1024px`).

**Done**: Seluruh skenario harian di Beranda sinkron penuh dengan backend dan responsif di mobile hingga desktop.

---

## Phase F12 — History Hooks (`useHistory`), Halaman Riwayat & Verifikasi Akhir
**Target File**:
- `frontend/src/hooks/useHistory.ts`
- `frontend/src/components/history/HistorySummaryCard.tsx`
- `frontend/src/pages/HistoryPage.tsx`
- `frontend/src/pages/HistoryDetailPage.tsx`

**Checklist**:
- [x] Buat `useHistory` dan `useHistoryDetail` untuk memuat `/history` dan `/history/:date` lengkap dengan loading, empty, dan error state `404`.
- [x] Bangun `HistorySummaryCard` reusable dan rakit `HistoryPage` (`/riwayat`) serta `HistoryDetailPage` (`/riwayat/:date`).
- [x] Daftarkan preview komponen domain (`SaldoCard`, `TabunganCard`, `AllowancePanel`, `TimelineList`, `HistorySummaryCard`) ke `/design-system`.
- [x] Jalankan `npx tsc --noEmit` dan `npm run build` tanpa error.
- [x] Uji end-to-end otomatis terhadap backend Go & MySQL lokal (15/15 skenario lulus, akun uji dibersihkan):
  - Multi-user terisolasi penuh (2 akun berbeda).
  - Skenario referensi PRD (`1.000.000` -> `20.000` (`POST` 1x) -> `10.000` + `5.000` -> `Selesai Hari Ini` -> `Saldo 980.000`, `Tabungan 10.000`).
  - Uji `Sesuaikan Jatah` (`PUT`), edit/hapus item saat `OPEN`, kunci hari selesai, catch-up `00:00`, CORS `localhost:5173`, serta Profil Lengkap (upload/hapus avatar + ganti password & login ulang).
- [x] Uji visual & klik interaktif langsung di Chrome (`375px`, `768px`, `1280px`) tanpa horizontal overflow, 0 console error, dan seluruh bug visual minor diperbaiki.

**Done**: `tsc` dan `npm run build` bersih tanpa error, halaman `/design-system` lengkap, dan seluruh alur PRD terverifikasi end-to-end.

---

## Phase F13 — Halaman Profil Pengguna (`/profil`: Foto Avatar, Nama, Email & Password)
**Target File**:
- `frontend/src/api/profile.ts`
- `frontend/src/hooks/useProfile.ts`
- `frontend/src/components/profile/AvatarUploadCard.tsx`
- `frontend/src/components/profile/ProfileFormCard.tsx`
- `frontend/src/components/profile/PasswordFormCard.tsx`
- `frontend/src/pages/ProfilePage.tsx`

**Checklist**:
- [x] Tambahkan endpoint API profil (`getProfile`, `updateProfile`, `changePassword`, `uploadAvatar`, `deleteAvatar`) di `frontend/src/api/profile.ts` dan tambahkan `avatar_url` ke `User` + helper `updateUser` di `AuthContext`.
- [x] Bangun custom hook `useProfile.ts` untuk memisahkan seluruh logic fetch, upload multipart, hapus foto, edit nama/email, dan ganti password (termasuk pesan `INVALID_CURRENT_PASSWORD`, `EMAIL_ALREADY_EXISTS`, `FILE_TOO_LARGE`, `INVALID_FILE_TYPE`).
- [x] Bangun 3 komponen UI murni (`AvatarUploadCard`, `ProfileFormCard`, `PasswordFormCard`) bergaya Claymorphism + preview gambar lokal sebelum/sesudah upload.
- [x] Rakit `ProfilePage.tsx` di route `/profil` dan hubungkan dari `ProfileChip` di header `AppShell`.
- [x] Verifikasi `npx tsc --noEmit`, `npm run lint`, dan `npm run build` tanpa error/warning *(uji klik browser untuk upload foto, edit nama/email, dan login ulang dengan password baru siap dilakukan user terhadap backend lokal)*.

**Done**: Pengguna dapat mengganti foto profil, nama, email, dan password secara penuh dari halaman `/profil` dengan sinkronisasi otomatis ke header aplikasi.
