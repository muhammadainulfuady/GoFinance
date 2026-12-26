# COMPONENT ARCHITECTURE — GoFinance

Panduan arsitektur kode Frontend React + TypeScript yang menegakkan **pemisahan ketat antara UI dan Logic**, kontrak props komponen domain, serta aliran data antar layer.

Acuan terkait:
- [DESIGN_SYSTEM.md](file:///D:/PROJECT/GoFinance/agents/DESIGN_SYSTEM.md)
- [API_CONTRACT.md](file:///D:/PROJECT/GoFinance/agents/API_CONTRACT.md)
- [ROADMAP_FRONTEND.md](file:///D:/PROJECT/GoFinance/agents/ROADMAP_FRONTEND.md)

---

## 1. Aturan Emas: Pemisahan 3 Layer

Setiap kode di `frontend/src/` wajib mengikuti batas tanggung jawab berikut agar komponen tetap bersih, mudah diuji, dan reusable di berbagai halaman:

```text
+-------------------------------------------------------------------+
| PAGES (src/pages/*)                                               |
|  - Menghubungkan Custom Hooks (Logic) dengan Components (UI)      |
|  - Mengatur tata letak grid halaman & koordinasi antar modal      |
+---------------------------------+---------------------------------+
                                  |
             +--------------------+--------------------+
             v                                         v
+--------------------------+             +--------------------------+
| HOOKS / LOGIC            |             | COMPONENTS / UI          |
| (src/hooks/*, context/*) |             | (src/components/*)       |
| - Panggil src/api/*      |             | - 100% presentational    |
| - State loading & error  |             | - Terima data lewat props|
| - Parse ApiError / 422   |             | - Kirim event callback   |
| - State buka/tutup modal |             | - DILARANG fetch / API   |
+------------+-------------+             +--------------------------+
             |
             v
+--------------------------+
| API CLIENT & TYPES       |
| (src/api/*, types/*)     |
+--------------------------+
```

### Larangan Keras per Layer
1. **Di dalam `src/components/**`**:
   - **Dilarang** mengimpor `src/api/*`, memanggil `fetch`, membaca/menulis `localStorage`, atau memanggil `useNavigate` untuk logika bisnis.
   - Komponen hanya menerima `props` (data siap tampil + status `loading`/`error` + callback seperti `onSubmit`, `onEdit`, `onDelete`, `onClose`).
   - State lokal di dalam komponen hanya diperbolehkan untuk **state visual sementara** (contoh: toggle show/hide password, teks input form sebelum di-submit lewat `onSubmit`, atau tab aktif di modal).
2. **Di dalam `src/hooks/**`**:
   - Boleh memanggil `src/api/*` dan `AuthContext`, mengelola `loading`, `submitting`, `errorMessage`, parsing `ApiError` (`INSUFFICIENT_ALLOWANCE`, `ALLOWANCE_ALREADY_TAKEN`, dll.), serta koordinasi refresh dashboard.
   - **Tidak merender JSX** (kecuali lewat data/handler yang dikembalikan ke Page).
3. **Di dalam `src/pages/**`**:
   - Halaman menjaga JSX tetap tipis dan deklaratif: ambil state & action dari custom hooks, lalu oper ke komponen UI.

---

## 2. Struktur Direktori Frontend (`frontend/src/`)

```text
frontend/src/
├── api/
│   ├── client.ts                # apiFetch<T>, ApiError, resolveAssetUrl, auto JWT + X-Timezone, 401
│   ├── auth.ts                  # register(), login()
│   ├── finance.ts               # dashboard, wallet, allowance, transactions, close, history
│   └── profile.ts               # getProfile, updateProfile, changePassword, upload/deleteAvatar
├── components/
│   ├── ui/                      # UI Primitives murni (Button, Input, NominalInput, Card, Modal, InfoTooltip, dll.)
│   ├── layout/
│   │   ├── AppShell.tsx         # Shell universal: Floating Morphing Header, jam realtime WIB, Hamburger + Right Slide-In Drawer, konfirmasi logout
│   │   └── ProtectedRoute.tsx   # Route guard privat & publik
│   ├── wallet/
│   │   ├── SaldoCard.tsx        # Kartu Saldo Utama minimalis + InfoTooltip (murni props)
│   │   ├── TabunganCard.tsx     # Kartu Tabungan terpisah tanpa tombol tarik + InfoTooltip (murni props)
│   │   ├── MutationSummaryCard.tsx # Baris mutasi 1 kolom penuh untuk /mutasi
│   │   ├── AdjustSaldoModal.tsx
│   │   ├── WalletMutationsModal.tsx
│   │   └── SavingsLedgerModal.tsx
│   ├── session/
│   │   ├── AllowancePanel.tsx   # Panel 3 state: NONE / OPEN / CLOSED_*
│   │   ├── AllowanceModal.tsx   # Mode 'take' (POST 1x) vs 'adjust' (PUT Sesuaikan Jatah)
│   │   ├── TransactionModal.tsx # Mode 'create' vs 'edit' + banner shortcut anti-minus
│   │   ├── TimelineList.tsx     # Daftar kronologis jatah & transaksi hari ini
│   │   └── CloseDayConfirmModal.tsx
│   ├── history/
│   │   └── HistorySummaryCard.tsx
│   ├── profile/
│   │   ├── AvatarUploadCard.tsx # Preview Avatar + pilih foto/hapus foto (murni props)
│   │   ├── ProfileFormCard.tsx  # Form edit nama & email (murni props)
│   │   └── PasswordFormCard.tsx # Form ganti password lama -> baru (murni props)
│   └── docs/
│       ├── ComponentCatalogData.ts  # Metadata daftar komponen, varian, dan tabel props
│       └── PropsTable.tsx           # Tabel props reusable untuk halaman /design-system
├── context/
│   └── AuthContext.tsx          # State auth token + user (termasuk avatar_url) + updateUser()
├── hooks/
│   ├── useAuth.ts               # Consumer AuthContext
│   ├── useAuthForm.ts           # Logic submit register/login + field errors API
│   ├── useDashboard.ts          # Fetch dashboard, catch-up banner, listener visibilitychange
│   ├── useWalletActions.ts      # Adjust saldo, fetch wallet mutations & savings ledger
│   ├── useMutations.ts          # Fetch mutasi Saldo Utama & ledger Tabungan untuk halaman /mutasi
│   ├── useAllowanceActions.ts   # Take (1x), Update (Sesuaikan Jatah), Delete allowance
│   ├── useTransactionActions.ts # Create, Update, Delete transaksi + tangkap INSUFFICIENT_ALLOWANCE
│   ├── useCloseSession.ts       # Eksekusi Selesai Hari Ini manual
│   ├── useHistory.ts            # Fetch daftar riwayat (/riwayat) & detail (/riwayat/:date)
│   └── useProfile.ts            # Fetch/update profil, ganti password, upload/hapus avatar
├── pages/
│   ├── LoginPage.tsx
│   ├── RegisterPage.tsx
│   ├── DashboardPage.tsx
│   ├── HistoryPage.tsx
│   ├── HistoryDetailPage.tsx
│   ├── MutationsPage.tsx        # Halaman khusus mutasi terpisah (Saldo Utama vs Tabungan) /mutasi
│   ├── MutationDetailPage.tsx   # Halaman rincian 1 item mutasi /mutasi/:kind/:id
│   ├── ProfilePage.tsx          # Halaman pengaturan profil /profil
│   ├── AboutPage.tsx            # Halaman Tentang pembuat, masalah/solusi & filosofi logo /tentang
│   └── DesignSystemPage.tsx     # Halaman dokumentasi interaktif /design-system
├── types/
│   ├── api.ts                   # ApiResponse<T>, ApiErrorData
│   └── finance.ts               # Domain DTO types sesuai API_CONTRACT.md
└── utils/
    ├── format.ts                # formatIDR(), formatLocalDate(), formatLocalTime(), formatLiveClock(), getNextLocalDate()
    ├── mutations.ts             # Metadata label & badge mutasi Saldo Utama & Tabungan
    └── timezone.ts              # getClientTimezone(), formatTimezoneLabel()
```

---

## 3. Kontrak Komponen Domain (`src/components/`)

Semua komponen domain menerima props eksplisit agar dapat di-preview secara terpisah di `/design-system` memakai data mock maupun di halaman asli dengan data live dari hooks.

### 3.1 `layout/AppShell`
- **Props**: `{ userName: string; userEmail?: string; avatarUrl?: string | null; activeTimezone: string; currentPath: string; onNavigate: (path: string) => void; onLogout: () => void; children: ReactNode }`
- **Perilaku UI**: menampilkan header *Dynamic Floating Morphing* (logo `/logo-gofinance.png`, jam realtime `HH:mm:ss WIB`, `ProfileChip` nama saja pada `sm+`, dan tombol **Hamburger** `≡` di sisi kanan untuk **semua ukuran layar**). Menekan `≡` membuka **Right Slide-In Drawer** (`Hari Ini`, `Riwayat`, `Mutasi`, `Profil`, `Tentang`, dan **Keluar** yang dilindungi `ConfirmDialog`), mendukung `Escape`, `inert`, dan klik backdrop.

### 3.2 `wallet/SaldoCard` & `wallet/TabunganCard`
- **`SaldoCard`**:
  - **Props**: `{ mainBalance: number; onOpenAdjust: () => void; onOpenMutations: () => void }`
  - Menampilkan nominal `Saldo Utama`, tombol aksi **Sesuaikan Saldo** (`+/-`), dan tombol **Riwayat Mutasi**.
- **`TabunganCard`**:
  - **Props**: `{ savingsBalance: number; onOpenLedger: () => void }`
  - Menggunakan `Card variant="savings"`. **Tidak boleh** memiliki tombol kurangi/tarik manual; hanya menampilkan total `Tabungan`, keterangan terlindungi, dan tombol **Lihat Dana Masuk**.
- **`AdjustSaldoModal`**:
  - **Props**: `{ open: boolean; mainBalance: number; loading: boolean; error: string | null; onSubmit: (payload: AdjustWalletRequest) => Promise<boolean>; onClose: () => void }`
- **`WalletMutationsModal`** & **`SavingsLedgerModal`**:
  - Menerima `{ open, items, loading, error, activeTimezone, onClose }`.

### 3.3 `session/AllowancePanel` & `session/AllowanceModal`
- **`AllowancePanel`**:
  - **Props**:
    - `session: TodaySession | null`
    - `activeTimezone: string`
    - `onTakeAllowance: () => void` *(aktif saat `session === null`)*
    - `onAdjustAllowance: () => void` *(aktif saat `session.status === 'OPEN'`, membuka modal mode **Sesuaikan Jatah**)*
    - `onAddTransaction: () => void`
    - `onRequestCloseDay: () => void`
  - **3 Mode Tampilan**:
    1. `session === null` (`NONE`): ajakan mengambil jatah harian 1x hari ini + tombol **Ambil Jatah Hari Ini**.
    2. `session.status === 'OPEN'`: menampilkan `Sisa Jatah`, `ProgressBar` pemakaian terhadap `Total Jatah`, tombol **Sesuaikan Jatah**, **Catat Transaksi**, dan **Selesai Hari Ini**.
    3. `session.status === 'CLOSED_MANUAL' | 'CLOSED_AUTO'`: menampilkan badge status terkunci, ringkasan akhir + `swept_to_savings`, dan keterangan jatah baru tersedia pukul `00:00`.
- **`AllowanceModal`**:
  - **Props**:
    - `open: boolean`
    - `mode: 'take' | 'adjust'`
    - `mainBalance: number`
    - `initialAmount?: number` *(terisi nominal jatah saat ini atau rekomendasi `total_allowance + shortfall`)*
    - `initialNote?: string`
    - `loading: boolean`
    - `error: string | null`
    - `onSubmit: (payload: TakeAllowanceRequest) => Promise<boolean>`
    - `onClose: () => void`

### 3.4 `session/TransactionModal`
- **Props**:
  - `open: boolean`
  - `mode: 'create' | 'edit'`
  - `remainingAllowance: number`
  - `initialTransaction?: DailyTransaction`
  - `loading: boolean`
  - `error: string | null`
  - `shortfallInfo: { remainingAllowance: number; requestedAmount: number; shortfall: number } | null`
  - `onShortcutAdjustAllowance: (recommendedAmount: number) => void`
  - `onSubmitCreate: (payload: CreateTransactionRequest) => Promise<boolean>`
  - `onSubmitUpdate: (id: number, payload: UpdateTransactionRequest) => Promise<boolean>`
  - `onClose: () => void`
- **Perilaku UI**: bila `shortfallInfo !== null`, tampilkan `Alert variant="warning"` berisi sisa jatah saat ini beserta tombol **"Sesuaikan Jatah Sekarang"** yang memanggil `onShortcutAdjustAllowance`.

### 3.5 `session/TimelineList` & `session/CloseDayConfirmModal`
- **`TimelineList`**:
  - **Props**:
    - `allowanceEntries: AllowanceEntry[]`
    - `transactions: DailyTransaction[]`
    - `isSessionOpen: boolean`
    - `activeTimezone: string`
    - `onEditAllowance: (entry: AllowanceEntry) => void`
    - `onDeleteAllowance: (entry: AllowanceEntry) => void`
    - `onEditTransaction: (tx: DailyTransaction) => void`
    - `onDeleteTransaction: (tx: DailyTransaction) => void`
- **`CloseDayConfirmModal`**:
  - **Props**: `{ open: boolean; remainingAllowance: number; loading: boolean; error: string | null; onConfirm: () => Promise<void>; onClose: () => void }`

### 3.6 `history/HistorySummaryCard`
- **Props**: `{ item: HistorySummaryItem; activeTimezone: string; onSelectDate: (sessionDate: string) => void }`
- Dapat dipakai langsung di `HistoryPage` dan di-preview secara independen di `/design-system`.

### 3.7 `profile/*` (`AvatarUploadCard`, `ProfileFormCard`, `PasswordFormCard`)
- **`AvatarUploadCard`**: `{ name: string; avatarUrl: string | null; uploading: boolean; deleting: boolean; error: string | null; onUploadFile: (file: File) => Promise<void>; onDeleteAvatar: () => Promise<void> }`.
- **`ProfileFormCard`**: `{ initialName: string; initialEmail: string; saving: boolean; fieldErrors: Record<string, string>; error: string | null; successMessage: string | null; onSubmit: (payload: UpdateProfileRequest) => Promise<void> }`.
- **`PasswordFormCard`**: `{ saving: boolean; fieldErrors: Record<string, string>; error: string | null; successMessage: string | null; onSubmit: (payload: ChangePasswordRequest) => Promise<boolean> }`.

---

## 4. Alur Logic Hooks & Shortcut Anti-Minus

Contoh alur koordinasi bersih di `DashboardPage` menggunakan hooks terpisah tanpa mencampur logika ke komponen UI:

1. User mengisi transaksi `EXPENSE` sebesar `Rp 15.000` di `TransactionModal` (sementara `remaining_allowance = Rp 10.000`).
2. `TransactionModal` memanggil `onSubmitCreate(payload)`.
3. Hook `useTransactionActions.createTransaction` memanggil API `POST /api/v1/sessions/today/transactions`.
4. Backend mengembalikan `422` (`INSUFFICIENT_ALLOWANCE`, `shortfall: 5000`). Hook menangkap `ApiError`, mengisi state `shortfallInfo`, lalu merender `Alert` shortcut di `TransactionModal`.
5. User menekan **"Sesuaikan Jatah Sekarang"** -> `onShortcutAdjustAllowance(totalAllowance + shortfall)` menutup `TransactionModal` dan membuka `AllowanceModal` dalam `mode="adjust"` dengan nominal awal `total_allowance + 5.000`.
6. User mengonfirmasi di `AllowanceModal` -> `useAllowanceActions.updateAllowance` memanggil `PUT /api/v1/sessions/today/allowance/:id` -> `useDashboard.refresh()` memuat ulang saldo & sesi terbaru secara otomatis.
