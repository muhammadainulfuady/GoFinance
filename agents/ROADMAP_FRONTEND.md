# ROADMAP FRONTEND — GoFinance

Peta kerja bertahap untuk **Frontend GoFinance** (**Vite + React + TypeScript + Tailwind CSS + `react-router-dom` + `react-icons/bi`**) dengan tampilan **SemiMobile Responsive** tanpa TanStack Query. Dipecah menjadi **12 fase fokus (`F01`–`F12`)** agar komponen, props, state, dan integrasi API rapi serta mudah ditinjau.

Acuan dokumen:
- [PRD.md](file:///D:/PROJECT/GoFinance/agents/PRD.md)
- [ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/ARCHITECTURE.md)
- [DATA_MODEL.md](file:///D:/PROJECT/GoFinance/agents/DATA_MODEL.md)
- [ROADMAP_BACKEND.md](file:///D:/PROJECT/GoFinance/agents/ROADMAP_BACKEND.md)

---
tambahkan di awal adalah pembuatan components semua komponen yang akan kita gunakan itu secara lenkap
misalnya ada component untuk card, modal, panel, timeline list, history summary card, dsb. nanti anda bisa menampilkan seperti punya teman saya ini bagus dia ada dokumentasinya 

kita wajib memisahkan ui dan logic dalam artian itu  tidak ada hal yang saling bercampur antara ui dan logic, misalnya untuk modal itu ada component modalnya sendiri dan logicnya sendiri, begitu juga dengan card, panel, timeline list, history summary card, dsb. jadi kita harus membuat component yang reusable dan bisa digunakan di berbagai halaman.
![](image.png)

## Phase F01 — Setup Vite (`react-ts`), Tailwind CSS, Router & Boxicons
**Target File**:
- `frontend/package.json`, `frontend/tsconfig.json`, `frontend/vite.config.ts`, `frontend/.env.example`
- `frontend/src/index.css`, `frontend/src/App.tsx`

**Checklist**:
- [ ] Buat project Vite `react-ts` di `frontend/` dan install `tailwindcss`, `react-router-dom`, serta `react-icons`.
- [ ] Siapkan `.env.example` (`VITE_API_BASE_URL=http://localhost:8080/api/v1`).
- [ ] Konfigurasi Tailwind CSS dan font/warna dasar yang bersih untuk tampilan mobile & desktop.
- [ ] Pastikan ikon dari `react-icons/bi` ter-render dengan benar.

**Done**: `npm run dev` menyala tanpa error dan Tailwind + `react-icons/bi` berfungsi.

---

## Phase F02 — TypeScript Interfaces & Utilitas Format (IDR + Timezone)
**Target File**:
- `frontend/src/types/api.ts`, `frontend/src/types/finance.ts`
- `frontend/src/utils/format.ts`, `frontend/src/utils/timezone.ts`

**Checklist**:
- [ ] Definisikan type response API standar 4 field (`ApiResponse<T>` berisi `code`, `status: 'OK' | 'error'`, `message`, `data: T | null`) dan seluruh entitas (`User`, `WalletSummary`, `DailySession`, `AllowanceEntry`, `DailyTransaction`, `HistorySummary`, `HistoryDetail`).
- [ ] Buat `formatIDR(amount: number): string` berbasis `Intl.NumberFormat('id-ID')` untuk integer Rupiah (`Rp 980.000`).
- [ ] Buat `getClientTimezone(): string` menggunakan `Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Jakarta'`.
- [ ] Buat formatter tanggal (`25 Des 2026`) dan jam lokal (`10:30`) berdasarkan `active_timezone`.

**Done**: Seluruh contract tipe data dan formatter siap dipakai tanpa `any`.

---

## Phase F03 — Typed `fetch` API Client & Error Handler
**Target File**:
- `frontend/src/api/client.ts`
- `frontend/src/api/auth.ts`
- `frontend/src/api/finance.ts`

**Checklist**:
- [ ] Bangun `apiFetch<T>(path, options)` di `client.ts` yang otomatis menambahkan `Authorization: Bearer <token>` dan `X-Timezone: getClientTimezone()`.
- [ ] Buat class `ApiError` yang membaca envelope `{ code, status, message, data }` (mengambil `data?.error_code` dan `data?.details` untuk mendeteksi `INSUFFICIENT_ALLOWANCE` beserta `remaining_allowance`).
- [ ] Tangani status `401` secara terpusat (hapus token dan picu redirect ke `/login`).
- [ ] Bungkus semua endpoint backend di `auth.ts` (`register`, `login`) dan `finance.ts` (`getDashboard`, `adjustWallet`, `getWalletMutations`, `getSavingsLedger`, `takeAllowance`, `updateAllowance`, `deleteAllowance`, `createTransaction`, `updateTransaction`, `deleteTransaction`, `closeToday`, `getHistory`, `getHistoryDetail`).

**Done**: `getHealth()` dari frontend berhasil memanggil `GET /api/v1/health` backend dan membaca payload JSON 4 field.

---

## Phase F04 — `AuthContext` & Route Guards
**Target File**:
- `frontend/src/context/AuthContext.tsx`
- `frontend/src/components/ProtectedRoute.tsx`
- `frontend/src/App.tsx`

**Checklist**:
- [ ] Bangun `AuthContext` untuk menyimpan token JWT + profil ringkas user di state & `localStorage`, lengkap dengan helper `login` dan `logout`.
- [ ] Bangun `ProtectedRoute` (arahkan ke `/login` jika belum login) dan `PublicOnlyRoute` (arahkan ke `/` jika sudah login).
- [ ] Daftarkan seluruh route aplikasi (`/login`, `/register`, `/`, `/riwayat`, `/riwayat/:date`).

**Done**: Navigasi terproteksi bekerja dan sesi login bertahan saat browser di-refresh.

---

## Phase F05 — Halaman Register (`/register`) & Login (`/login`)
**Target File**:
- `frontend/src/pages/RegisterPage.tsx`
- `frontend/src/pages/LoginPage.tsx`

**Checklist**:
- [ ] Bangun `RegisterPage`: input `Nama`, `Email`, `Password`, validasi error per field, loading state tombol, dan setelah registrasi sukses tampilkan pesan singkat lalu arahkan ke `/login`.
- [ ] Bangun `LoginPage`: input `Email`, `Password` dengan toggle show/hide (`BiShow`/`BiHide`), tampilkan pesan error API yang jelas, dan masuk ke `/` setelah login sukses.
- [ ] Pastikan tampilan form nyaman di layar HP maupun terpusat rapi di layar desktop.

**Done**: User baru bisa mendaftar, otomatis diarahkan ke `/login`, lalu login masuk ke halaman utama.

---

## Phase F06 — Layout Shell SemiMobile Responsive (`AppShell`)
**Target File**:
- `frontend/src/components/layout/AppShell.tsx`

**Checklist**:
- [ ] Buat `AppShell` adaptif:
  - Layar ponsel (`< 768px`): satu kolom penuh, header ringkas (logo GoFinance, nama user, badge zona waktu aktif, tombol logout), dan bottom navigation bar (`Hari Ini`, `Riwayat`) dengan ikon `react-icons/bi`.
  - Layar tablet/desktop (`>= 768px`): top navigation bersih dan container lebar proporsional (siap menampung layout grid 2 kolom di Dashboard).
- [ ] Pastikan area klik tombol navigasi nyaman disentuh di layar sentuh (*tap target* memadai).

**Done**: Layout shell tampil rapi dan proporsional saat diuji di viewport `375px` maupun `1280px`.

---

## Phase F07 — Kartu Saldo Utama (`SaldoCard`) + Adjust & Riwayat Mutasi
**Target File**:
- `frontend/src/components/wallet/SaldoCard.tsx`
- `frontend/src/components/wallet/AdjustSaldoModal.tsx`
- `frontend/src/components/wallet/WalletMutationsModal.tsx`

**Checklist**:
- [ ] Bangun `SaldoCard`: tampilkan **Saldo Utama (Saldo Besar)** dengan jelas, tombol **Tambah/Kurangi Saldo** (`+` / `-`), dan tombol lihat mutasi Saldo Utama.
- [ ] Bangun `AdjustSaldoModal`: pilih mode `Tambah Saldo` (`TOPUP`) atau `Kurangi Saldo` (`DEDUCT`), preset nominal cepat (`50.000`, `100.000`, `500.000`, `1.000.000`) + input custom + catatan opsional, validasi error jika pengurangan melebihi Saldo Utama.
- [ ] Bangun `WalletMutationsModal` untuk melihat daftar kronologis `TOPUP`, `DEDUCT`, `ALLOWANCE_OUT`, dan `ALLOWANCE_REFUND`.

**Done**: User dapat mengisi Saldo Utama awal (misal `Rp 1.000.000`), menambah/mengurangi manual, dan melihat riwayat mutasinya.

---

## Phase F08 — Kartu Tabungan Terpisah (`TabunganCard`) & Log Dana Masuk
**Target File**:
- `frontend/src/components/wallet/TabunganCard.tsx`
- `frontend/src/components/wallet/SavingsLedgerModal.tsx`

**Checklist**:
- [ ] Bangun `TabunganCard` dengan styling visual yang **jelas berbeda dan terpisah** dari `SaldoCard` (menegaskan konsep *"saldo ya saldo, nabung ya nabung"*).
- [ ] Pastikan **tidak ada tombol tarik/kurangi manual** pada `TabunganCard` — hanya tampilkan total Tabungan, indikator aman/terkunci, dan tombol **Lihat Riwayat Masuk**.
- [ ] Bangun `SavingsLedgerModal` yang membedakan badge sumber dana (`Nabung Manual` vs `Sisa Hari Ini / Auto 00:00` vs `Penyesuaian Edit`).

**Done**: Kartu Tabungan tampil terpisah jelas dari Saldo Utama dan hanya menampilkan log pertumbuhan Tabungan.

---

## Phase F09 — Panel Jatah Hari Ini & Modal Ambil / Sesuaikan Jatah
**Target File**:
- `frontend/src/components/session/AllowancePanel.tsx`
- `frontend/src/components/session/AllowanceModal.tsx`

**Checklist**:
- [ ] Bangun `AllowancePanel` dengan 3 tampilan state sesi:
  - `NONE`: belum ada jatah hari ini -> ajakan & tombol utama **Ambil Jatah Hari Ini** (`POST`).
  - `OPEN`: tampilkan `Sisa Jatah` menonjol, progress bar pemakaian (`Terpakai` vs `Total Jatah`), tombol **Sesuaikan Jatah** (`PUT`), tombol **Catat Transaksi**, dan tombol **Selesai Hari Ini**.
  - `CLOSED_MANUAL` / `CLOSED_AUTO`: tampilkan status **Hari Ini Selesai & Terkunci** beserta rekap akhir dan info bahwa jatah baru bisa diambil lagi pukul `00:00`.
- [ ] Bangun `AllowanceModal`: mendukung mode **Ambil Jatah Awal** (`POST`) dan mode **Sesuaikan Jatah** (`PUT` untuk mengubah nominal jatah aktif saat sesi `OPEN`), lengkap dengan preset cepat (`10.000`, `20.000`, `50.000`) + input custom + catatan opsional.

**Done**: User dapat mengambil jatah harian 1x saat `NONE`, menyesuaikan nominalnya saat `OPEN`, dan terkunci rapi setelah hari ditutup.

---

## Phase F10 — Modal Catat Transaksi (`EXPENSE` / `MANUAL_SAVING`) & Shortcut Anti-Minus
**Target File**:
- `frontend/src/components/session/TransactionModal.tsx`

**Checklist**:
- [ ] Bangun `TransactionModal` dengan tab pemilih tipe yang jelas: **Pengeluaran / Jajan** vs **Nabung Manual**.
- [ ] Dukung mode **Catat Baru** dan mode **Edit** (untuk mengoreksi salah input seperti `9.000` -> `10.000`), lengkap dengan preset cepat + input custom + keterangan.
- [ ] **Shortcut Anti-Minus**: jika API mengembalikan error `INSUFFICIENT_ALLOWANCE`, tampilkan pesan sisa jatah yang tersisa beserta tombol **"Sesuaikan Jatah Sekarang"** yang langsung membuka `AllowanceModal` dalam mode **Sesuaikan Jatah (`PUT`)** dengan rekomendasi nominal baru (`total_allowance` saat ini + selisih `shortfall`).

**Done**: Transaksi melebihi sisa jatah tertolak dengan umpan balik jelas dan shortcut menuju **Sesuaikan Jatah** berfungsi instan.

---

## Phase F11 — Timeline Aktivitas Hari Ini (Edit/Hapus) & Selesai Hari Ini
**Target File**:
- `frontend/src/components/session/TimelineList.tsx`
- `frontend/src/components/session/CloseDayConfirmModal.tsx`
- `frontend/src/pages/DashboardPage.tsx`

**Checklist**:
- [ ] Bangun `TimelineList`: menggabungkan `allowance_entries` dan `daily_transactions` hari ini secara kronologis dengan jam lokal (`HH:mm`), ikon pembeda (`Ambil Jatah`, `Pengeluaran`, `Nabung Manual`), dan nominal.
- [ ] Selama sesi `OPEN`, tampilkan tombol **Edit** & **Hapus** di setiap item timeline (dengan konfirmasi singkat sebelum hapus); sembunyikan saat sesi sudah ditutup.
- [ ] Bangun `CloseDayConfirmModal` saat tombol **Selesai Hari Ini** ditekan, menampilkan preview berapa `Sisa Jatah` yang akan langsung masuk ke `Tabungan` dan peringatan bahwa hari ini akan dikunci sampai besok `00:00`.
- [ ] Rakit `DashboardPage.tsx` dengan grid 2 kolom di desktop (`>= 768px`) dan 1 kolom di mobile (`< 768px`), plus refresh otomatis saat user kembali ke tab browser (*visibilitychange*) agar catch-up `00:00` langsung terlihat.

**Done**: Seluruh skenario harian di Beranda (ambil jatah, catat, edit/hapus, shortcut, tutup hari manual) sinkron sempurna dengan backend.

---

## Phase F12 — Halaman Riwayat (`/riwayat`), Detail (`/riwayat/:date`) & Verifikasi Akhir
**Target File**:
- `frontend/src/components/history/HistorySummaryCard.tsx`
- `frontend/src/pages/HistoryPage.tsx`
- `frontend/src/pages/HistoryDetailPage.tsx`

**Checklist**:
- [ ] Bangun `HistoryPage` (`/riwayat`): tampilkan daftar ringkas per tanggal (`25 Des 2026`, dst.) dengan total jatah, total pengeluaran, total masuk tabungan, badge status (`Selesai Manual` / `Auto 00:00` / `Berjalan`), dan tombol **Detail** menuju `/riwayat/:date`.
- [ ] Bangun `HistoryDetailPage` (`/riwayat/:date`): tombol kembali ke `/riwayat`, ringkasan lengkap hari tersebut, timeline pengambilan jatah (`HH:mm`), daftar transaksi pengeluaran & nabung manual, serta rincian dana masuk Tabungan (termasuk *sweep* sisa jatah). Tangani kondisi `404` dengan empty state rapi.
- [ ] Jalankan `npx tsc --noEmit` dan `npm run build` tanpa error.
- [ ] Uji end-to-end dengan backend Go & MySQL lokal:
  - Multi-user terisolasi penuh (2 akun berbeda).
  - Skenario referensi PRD (`1.000.000` -> `20.000` -> `10.000` + `5.000` -> `Selesai Hari Ini` -> `Saldo 980.000`, `Tabungan 10.000`).
  - Edit/hapus item saat `OPEN`, kunci setelah `Selesai Hari Ini`, serta simulasi auto-close `00:00`.
  - Tampilan responsif mobile (`375px`) & desktop (`1280px`).

**Done**: `tsc` dan `npm run build` bersih tanpa error, dan seluruh alur PRD terverifikasi end-to-end.
