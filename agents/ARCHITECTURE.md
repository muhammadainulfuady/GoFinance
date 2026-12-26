# ARCHITECTURE — GoFinance

Dokumen arsitektur teknis untuk **GoFinance** (SemiMobile Web App) menggunakan **Golang (Backend)**, **MySQL (Database)**, dan **React + TypeScript + Tailwind CSS (Frontend)** secara lokal tanpa Docker.

> Detail skema database, nama tabel, kolom, relasi, dan aturan mutasi data dibahas terpisah di [DATA_MODEL.md](file:///D:/PROJECT/GoFinance/agents/DATA_MODEL.md), sedangkan panduan token visual, katalog UI primitives, dan pemisahan UI vs logic frontend dijelaskan di [DESIGN_SYSTEM.md](file:///D:/PROJECT/GoFinance/agents/DESIGN_SYSTEM.md) dan [COMPONENT_ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/COMPONENT_ARCHITECTURE.md).

---

## 1. Tech Stack

### Backend (Golang)
- **Runtime**: Go (`1.27+` terdeteksi di environment lokal)
- **HTTP Server & Router**: `net/http` + [`github.com/julienschmidt/httprouter`](https://github.com/julienschmidt/httprouter)
- **Database & Driver**: MySQL lokal + `database/sql` + [`github.com/go-sql-driver/mysql`](https://github.com/go-sql-driver/mysql) *(raw SQL murni, tanpa ORM)*
- **Database Migration**: [`github.com/golang-migrate/migrate`](https://github.com/golang-migrate/migrate)
- **Environment Config**: [`github.com/joho/godotenv`](https://github.com/joho/godotenv)
- **Request Validation**: [`github.com/go-playground/validator/v10`](https://github.com/go-playground/validator)
- **Authentication (Multi-User)**:
  - JWT: `github.com/golang-jwt/jwt/v5`
  - Password Hash: `golang.org/x/crypto/bcrypt`
- **Timezone & Logging**: Stdlib `time` + `import _ "time/tzdata"` *(wajib agar timezone IANA seperti `Asia/Jakarta` selalu tersedia di Windows)*, serta `log/slog` untuk structured logging
- **Testing**: Stdlib `testing` + `github.com/stretchr/testify`

### Frontend (React + TypeScript)
- **Build Tool**: Vite (`react-ts`)
- **UI & Styling**: React + TypeScript + Tailwind CSS *(SemiMobile responsive layout)*
- **Routing**: `react-router-dom`
- **Data Fetching & State**: React hooks standar (`useState`, `useEffect`, `useCallback`) + API client berbasis `fetch` terpusat *(tanpa TanStack Query)*
- **Icons**: `react-icons` dengan paket Boxicons (`react-icons/bi`)

---

## 2. Struktur Direktori Proyek

```text
GoFinance/
├── agents/
│   ├── PRD.md
│   ├── ARCHITECTURE.md
│   ├── DATA_MODEL.md
│   ├── API_CONTRACT.md
│   ├── ROADMAP_BACKEND.md
│   └── ROADMAP_FRONTEND.md
├── AGENTS.md
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go              # Entry point server, router, background ticker
│   ├── internal/
│   │   ├── config/                  # Load .env (DB DSN, JWT secret, port)
│   │   ├── database/                # Koneksi MySQL (parseTime=true) + helper sql.Tx
│   │   ├── middleware/              # CORS (OPTIONS preflight), Logging, JWT Auth
│   │   ├── model/                   # Struct domain & DTO request/response
│   │   ├── repository/              # Query raw SQL per domain
│   │   ├── service/                 # Aturan bisnis, validasi anti-minus, auto-close 00:00
│   │   └── handler/                 # Handler httprouter + validator + JSON response
│   ├── docs/
│   │   ├── openapi.json             # Spesifikasi OpenAPI 3.0 (.json)
│   │   └── gofinance.postman_collection.json  # Collection siap import ke Bruno / Postman
│   ├── migrations/                  # File SQL up/down untuk golang-migrate
│   ├── uploads/avatars/             # Penyimpanan lokal foto profil (diabaikan oleh .gitignore)
│   ├── .env.example
│   └── go.mod
└── frontend/
    ├── src/
    │   ├── api/                     # Typed fetch client + auto attach JWT & X-Timezone
    │   ├── components/
    │   │   ├── ui/                  # UI Primitives murni (Button, Input, NominalInput, Card, Modal, dll.)
    │   │   ├── layout/              # AppShell & route guards
    │   │   ├── wallet/              # SaldoCard, TabunganCard, dan modal terkait
    │   │   ├── session/             # AllowancePanel, AllowanceModal, TransactionModal, TimelineList
    │   │   ├── history/             # HistorySummaryCard
    │   │   ├── profile/             # AvatarUploadCard, ProfileFormCard, PasswordFormCard
    │   │   └── docs/                # Katalog metadata & tabel props untuk halaman /design-system
    │   ├── context/                 # AuthContext (token JWT & user state)
    │   ├── hooks/                   # Custom hooks pemisah logic API & state dari komponen UI
    │   ├── pages/                   # LoginPage, RegisterPage, DashboardPage, HistoryPage, HistoryDetailPage, ProfilePage, DesignSystemPage
    │   ├── types/                   # TypeScript interfaces & response types
    │   └── utils/                   # Format IDR (integer), deteksi timezone browser
    ├── package.json
    └── tsconfig.json
```

---

## 3. Autentikasi Multi-User (JWT) & Keamanan Endpoint

1. **Register (`POST /api/v1/auth/register`)**:
   - Validasi input (`name`, `email`, `password`).
   - Hash password dengan `bcrypt`.
   - Dalam satu transaksi database atomik, simpan akun pengguna sekaligus inisialisasi dompet awal (`Saldo Utama = 0`, `Tabungan = 0`) di sisi backend, lalu frontend mengarahkan pengguna ke halaman `/login`.
2. **Login (`POST /api/v1/auth/login`)**:
   - Verifikasi email & password.
   - Terbitkan JWT bertanda tangan `HS256` berisi identitas pengguna dan masa berlaku token (misal berlaku 7 hari).
3. **Middleware Proteksi Route**:
   - Membaca header `Authorization: Bearer <token>`.
   - Memverifikasi signature dan masa berlaku JWT, lalu menyuntikkan identitas pengguna ke `r.Context()`.
   - Seluruh operasi data wajib terisolasi per pemilik akun sehingga pengguna satu tidak dapat membaca maupun mengubah data milik pengguna lain.
4. **Keamanan Parameter `:id` & Pencegahan IDOR**:
   - Endpoint edit/hapus item menggunakan parameter `:id` standar di balik layar (tidak terekspos di address bar browser pengguna).
   - Setiap operasi wajib memvalidasi kepemilikan berdasarkan identitas pengguna dari JWT (`user_id`), sehingga pengguna satu tidak bisa mengakses maupun mengubah item milik pengguna lain meskipun mencoba menebak `:id`.
5. **CORS dengan `httprouter`**:
   - Middleware CORS membungkus instance `*httprouter.Router` di level `http.Handler` agar preflight `OPTIONS` (dengan header `Authorization` dan `X-Timezone`) selalu diizinkan sebelum masuk ke routing.

---

## 4. Strategi Database & Konsistensi Transaksi

- **Raw SQL & Migrasi**: Koneksi menggunakan `database/sql` dengan driver MySQL (`parseTime=true&loc=UTC`) tanpa ORM. Perubahan skema dikelola berversi menggunakan `golang-migrate`.
- **Transaksi ACID & Locking**: Setiap aksi yang memutasi uang (**Adjust Saldo Utama**, **Ambil Jatah**, **Catat Transaksi**, **Edit/Hapus**, **Selesai Hari Ini**, dan **Auto-Close `00:00`**) wajib dibungkus `sql.Tx` (`BEGIN / COMMIT / ROLLBACK`) dengan row-level locking (`SELECT ... FOR UPDATE`) agar perhitungan `Saldo Utama`, `Sisa Jatah`, dan `Tabungan` selalu konsisten dan bebas *race condition*.
- **Integritas Waktu & Nominal**: Semua nominal uang diproses sebagai bilangan bulat (`IDR`) dan timestamp disimpan dalam `UTC`. Skema tabel, relasi, dan aturan transisi data dijelaskan lengkap pada [DATA_MODEL.md](file:///D:/PROJECT/GoFinance/agents/DATA_MODEL.md).

---

## 5. Zona Waktu Otomatis & Auto-Close `00:00`

1. **Deteksi Zona Waktu**:
   - Frontend mendeteksi zona waktu perangkat lewat `Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Jakarta'` dan mengirimkannya melalui header `X-Timezone` pada setiap request.
   - Backend memvalidasi nama timezone menggunakan `time.LoadLocation(tz)`; jika tidak valid atau kosong, fallback ke `Asia/Jakarta`.
   - Sesi harian baru merekam zona waktu aktif saat sesi dimulai agar batas pergantian hari `00:00` tetap konsisten.
2. **Mekanisme Auto-Close 2 Lapis**:
   - **Lapis 1 — Catch-up Reconciliation (Lazy Check)**: Sebelum endpoint utama (dashboard, ambil jatah, catat transaksi, tutup hari, atau riwayat) dijalankan, service mengecek lebih dulu apakah pengguna memiliki sesi tanggal sebelumnya yang masih aktif dan sudah melewati batas `00:00` pada zona waktu sesi tersebut. Jika ada, sistem langsung mengeksekusi penutupan otomatis dan memindahkan sisa jatah ke Tabungan dalam satu transaksi atomik.
   - **Lapis 2 — Background Ticker**: Goroutine di `cmd/api/main.go` mengecek secara berkala (misal setiap 1 menit) sesi aktif yang sudah melewati `00:00` saat aplikasi sedang dibuka agar tampilan hari berganti secara tepat waktu.

---

## 6. Peta API Endpoints (`httprouter`, Prefix `/api/v1`)

Semua route selain `/api/v1/auth/*` dan `/api/v1/health` wajib melewati middleware JWT. Seluruh response memakai envelope 4 field (`code`, `status`, `message`, `data`) sesuai [API_CONTRACT.md](file:///D:/PROJECT/GoFinance/agents/API_CONTRACT.md).

### Publik & Auth
- `GET /api/v1/health` — Cek status server & koneksi MySQL
- `POST /api/v1/auth/register` — Daftar akun baru (membuat akun + inisialisasi dompet di backend, lalu arahkan ke `/login`)
- `POST /api/v1/auth/login` — Login & dapatkan token JWT

### Dashboard, Saldo Utama & Tabungan
- `GET /api/v1/dashboard` — Jalankan catch-up auto-close jika ada, lalu kembalikan ringkasan `Saldo Utama`, `Tabungan`, dan sesi hari ini
- `POST /api/v1/wallet/adjust` — Tambah atau kurangi `Saldo Utama` secara manual
- `GET /api/v1/wallet/mutations` — Riwayat mutasi `Saldo Utama`
- `GET /api/v1/savings/ledger` — Riwayat dana masuk `Tabungan` (Nabung Manual vs Sisa Otomatis)

### Jatah & Transaksi Hari Ini
- `POST /api/v1/sessions/today/allowance` — Ambil jatah harian awal dari `Saldo Utama` (maksimal 1 kali per hari)
- `PUT /api/v1/sessions/today/allowance/:id` — **Sesuaikan Jatah** / edit nominal & catatan jatah *(hanya saat sesi hari masih berjalan)*
- `DELETE /api/v1/sessions/today/allowance/:id` — Hapus pengambilan jatah *(hanya saat sesi hari masih berjalan, cek anti-minus)*
- `POST /api/v1/sessions/today/transactions` — Catat transaksi (`EXPENSE` atau `MANUAL_SAVING`)
- `PUT /api/v1/sessions/today/transactions/:id` — Edit transaksi *(hanya saat sesi hari masih berjalan)*
- `DELETE /api/v1/sessions/today/transactions/:id` — Hapus transaksi *(hanya saat sesi hari masih berjalan)*
- `POST /api/v1/sessions/today/close` — **Selesai Hari Ini** manual (sweep sisa ke Tabungan & kunci sesi)

### Riwayat Harian
- `GET /api/v1/history` — Daftar ringkas arsip harian per tanggal
- `GET /api/v1/history/:date` — Halaman **Detail** lengkap untuk tanggal tertentu (format `YYYY-MM-DD`)

### Profil Pengguna
- `GET /api/v1/profile` — Ambil data profil user login (`name`, `email`, `avatar_url`, `timezone`)
- `PUT /api/v1/profile` — Perbarui `name` & `email` (cek duplikasi email)
- `PUT /api/v1/profile/password` — Ganti password (wajib verifikasi password lama `bcrypt`)
- `POST /api/v1/profile/avatar` — Upload/ganti foto profil lokal (`JPEG`/`PNG`/`WebP`, maks `2 MB`)
- `DELETE /api/v1/profile/avatar` — Hapus foto profil kembali ke avatar inisial
- `GET /uploads/avatars/:filename` — File statis foto profil pengguna

---

## 7. Arsitektur Frontend (React + TypeScript + Tailwind)

- **SemiMobile Responsive (3 State Breakpoint)**:
  - Mobile (`< 640px`): layout satu kolom penuh dengan navigasi bawah yang nyaman dijangkau jempol (`>= 44px` tap target) dan ruang scroll aman.
  - Tablet (`640px–1023px`) & Desktop (`>= 1024px`): navigasi atas dan tata letak grid proporsional (kolom kiri untuk kartu **Saldo Utama**, kartu **Tabungan** terpisah, dan aksi **Jatah Hari Ini**; kolom kanan untuk **Timeline Aktivitas Hari Ini**).
- **Pemisahan Ketat UI vs Logic ([DESIGN_SYSTEM.md](file:///D:/PROJECT/GoFinance/agents/DESIGN_SYSTEM.md) & [COMPONENT_ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/COMPONENT_ARCHITECTURE.md))**:
  - Komponen di `src/components/` bersifat murni presentational dan reusable dengan props eksplisit serta ikon dari `react-icons/bi` (dilarang memanggil API langsung di dalam komponen).
  - Seluruh logika fetching, state loading/error, dan orkestrasi modal ditempatkan di `src/hooks/`.
  - Saat transaksi ditolak karena `nominal > Sisa Jatah` (`422 INSUFFICIENT_ALLOWANCE`), hook menangkap `shortfall` dan UI menampilkan tombol shortcut langsung untuk membuka `AllowanceModal` mode **Sesuaikan Jatah (`PUT`)**.
- **Halaman (`react-router-dom`)**:
  - `/design-system` — Halaman dokumentasi komponen internal (katalog UI primitives, preview interaktif, dan tabel props)
  - `/login` & `/register`
  - `/` — Beranda (*Hari Ini*)
  - `/riwayat` — Daftar ringkas arsip per tanggal
  - `/riwayat/:date` — Detail rinci satu hari tertentu
  - `/profil` — Pengaturan profil (ganti foto, nama, email, dan password)

---

## 8. Strategi Pengujian (`testing` + `testify`)

- Unit & service tests untuk seluruh logika inti di `internal/service/`:
  1. Skenario utama PRD (`1.000.000` -> ambil jatah `20.000` -> makan `10.000` + nabung `5.000` -> tutup hari -> `Saldo Utama 980.000`, `Tabungan 10.000`).
  2. Validasi anti-minus saat catat transaksi > sisa jatah dan saat ambil jatah > Saldo Utama.
  3. Edit & hapus transaksi pengeluaran, nabung manual, serta pengambilan jatah saat sesi aktif (sinkronisasi saldo & penolakan jika melanggar batas).
  4. Kunci disiplin: menolak `POST` ambil jatah kedua pada hari yang sama saat sesi sudah `OPEN` (`ALLOWANCE_ALREADY_TAKEN`), dan menolak ambil/sesuaikan jatah atau edit transaksi setelah `Selesai Hari Ini` (`SESSION_ALREADY_CLOSED`).
  5. Auto-close `00:00` untuk skenario tepat tengah malam dan *catch-up* saat aplikasi tidak dibuka beberapa hari.
  6. Isolasi data antar user (`user A` tidak bisa mengakses/mengubah data `user B`).
