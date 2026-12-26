<p align="center">
  <img src="frontend/public/logo-gofinance.png" alt="Logo GoFinance" width="96" height="96" />
</p>

<h1 align="center">GoFinance</h1>

<p align="center">
  <strong>Aplikasi Web SemiMobile untuk Disiplin Keuangan Harian</strong><br />
  Pisahkan <strong>Saldo Utama</strong>, kendalikan <strong>Jatah Harian</strong> secara tegas, dan lindungi <strong>Tabungan</strong> dengan penutupan otomatis pukul <code>00:00</code>.
</p>

<p align="center">
  <a href="https://gofinance.karyaku.art"><strong>Live Demo (gofinance.karyaku.art)</strong></a>
  &nbsp;&middot;&nbsp;
  <a href="https://github.com/muhammadainulfuady/GoFinance/releases/tag/v1.0.0"><strong>Release v1.0.0</strong></a>
  &nbsp;&middot;&nbsp;
  <a href="agents/API_CONTRACT.md"><strong>API Contract</strong></a>
  &nbsp;&middot;&nbsp;
  <a href="agents/ROADMAP.md"><strong>Master Roadmap</strong></a>
</p>

---

## Latar Belakang & Solusi

Pengeluaran kecil dan jajan impulsif sering terasa sepele hingga saldo bulanan habis lebih cepat dari rencana. Di sisi lain, saat uang tabungan masih berada di satu rekening atau catatan yang sama dengan uang operasional, dana tabungan sangat mudah ikut terpakai kembali.

**GoFinance** menerapkan sistem amplop harian yang konsisten di sisi backend:

1. **Pemisahan Tiga Kantong Dana**
   - **Saldo Utama**: Sumber dana induk (mendukung Top-Up & Kurangi manual + log mutasi penuh). Berkurang otomatis saat mengambil jatah harian.
   - **Jatah Hari Ini**: Amplop operasional harian yang diambil **1× per hari** dari Saldo Utama untuk membuka sesi hari; perubahan nominal saat darurat dilakukan lewat **Sesuaikan Jatah** selama sesi masih terbuka.
   - **Tabungan Terlindungi**: Kantong terpisah sepenuhnya dari Saldo Utama dan **tidak memiliki fitur tarik/kurangi manual** agar tabungan tetap terjaga.
2. **Aturan Anti-Minus (*Strict Allowance*)**
   - Pengeluaran dan Nabung Manual yang melebihi sisa jatah harian ditolak otomatis oleh backend (`422 INSUFFICIENT_ALLOWANCE`) dan diarahkan ke **Sesuaikan Jatah** terlebih dahulu.
3. **Penutupan Hari & Auto-Selesai `00:00`**
   - Menekan **Selesai Hari Ini** memindahkan (*sweep*) seluruh sisa jatah ke **Tabungan** lalu mengunci tanggal tersebut hingga pergantian hari berikutnya.
   - Jika pengguna lupa menutup sesi, sistem mengeksekusi penutupan otomatis tepat pukul **`00:00`** sesuai zona waktu perangkat (fallback `Asia/Jakarta`) melalui **2 lapisan**: *background ticker* dan *catch-up reconciliation* saat aplikasi dibuka kembali.

---

## Arsitektur Produksi

```text
Browser Pengguna (Mobile / Desktop)
   │
   ├── https://gofinance.karyaku.art        ──► Vercel (React + Vite SPA, Edge Singapore)
   │
   └── https://api-gofinance.up.railway.app ──► Railway (Docker Multi-Stage: 1 Static Go Binary + Volume /app/uploads)
                                                  │
                                                  ▼ (TLS Encrypted)
                                           TiDB Cloud Serverless (MySQL-Compatible, AWS Singapore)
```

---

## Fitur Utama

- **Dashboard Harian (`/`)**: Kartu **Saldo Utama** & **Tabungan** terpisah dengan desain minimalis (`InfoTooltip`), panel **Jatah Hari Ini**, pencatatan cepat **Pengeluaran** & **Nabung Manual**, edit/hapus selama sesi `OPEN`, serta kronologi aktivitas bertimestamp.
- **Riwayat & Detail Harian (`/riwayat`, `/riwayat/:date`)**: Ringkasan per tanggal dan detail lengkap pemasukan jatah, transaksi, serta aliran ke Tabungan.
- **Mutasi Saldo & Tabungan (`/mutasi`, `/mutasi/:kind/:id`)**: Riwayat mutasi khusus **Saldo Utama** dan **Tabungan** dalam tab terpisah lengkap dengan halaman detail.
- **Manajemen Profil (`/profil`)**: Ubah nama, email, password (dengan verifikasi password lama), dan upload/hapus foto profil (maks. 2 MB, `JPEG`/`PNG`/`WebP`, tersimpan di Persistent Volume).
- **Halaman Tentang (`/tentang`)**: Profil pembuat, alasan pengembangan, solusi arsitektur, dan makna filosofi logo GoFinance.
- **UI/UX Claymorphism Responsif**: Layout *SemiMobile* adaptif di ponsel hingga desktop, jam realtime `WIB`, navigasi *Hamburger + Right Slide-In Drawer*, dan dialog konfirmasi sebelum logout.

---

## Sorotan Engineering (Backend & Keamanan)

- **Raw SQL + Transaksi ACID**: Menggunakan `database/sql` + `go-sql-driver/mysql` dengan penguncian baris **`SELECT ... FOR UPDATE`** pada setiap mutasi saldo untuk mencegah *race condition*.
- **Presisi Integer (`int64`)**: Seluruh nominal Rupiah (IDR) dihitung dan disimpan sebagai bilangan bulat (`BIGINT`) — tanpa *floating-point*.
- **Security Hardening**:
  - Multi-user JWT (`HS256`) + `bcrypt`, validasi `JWT_SECRET >= 32` karakter di mode produksi.
  - Per-IP `RateLimiter` (`15 req/min`, mendukung `X-Forwarded-For` di balik proxy) pada `/auth/login`, `/auth/register`, dan `/profile/password`.
  - HTTP Security Headers lengkap (`HSTS`, `CSP`, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Permissions-Policy`).
  - Batas atas nominal `lte=1000000000000` (anti *integer overflow*) dan penamaan file avatar acak menggunakan `crypto/rand`.
- **Optimasi Performa Lintas-Region**:
  - `InterpolateParams = true` + `ConnMaxIdleTime = 2m` untuk memangkas 3× *network round-trip* SQL menjadi 1×.
  - *Lock-free fast-path* pada `CatchUpOpenSessions` (transaksi `FOR UPDATE` hanya dibuka bila ada sesi yang benar-benar melewati pukul `00:00`).
  - Eksekusi paralel berbasis *goroutine* (`sync.WaitGroup`) pada query baca independen di `DashboardService` dan `WalletService`.

---

## Stack Teknologi

| Lapisan | Teknologi |
| :--- | :--- |
| **Backend** | Go (`net/http`, `httprouter`), `go-sql-driver/mysql`, `golang-migrate/v4`, `validator/v10`, `golang-jwt/jwt/v5`, `bcrypt`, `testify` |
| **Frontend** | React 19, TypeScript, Vite, Tailwind CSS v4, React Router v7, `react-icons`, `oxlint` |
| **Database** | MySQL 8 / TiDB Cloud Serverless (kompatibel MySQL + TLS) |
| **Deployment** | Docker Multi-Stage (`alpine:3.21`), Railway, Vercel, Hostinger DNS |

---

## Struktur Proyek & Dokumentasi

```text
GoFinance/
├── AGENTS.md                 # Aturan bisnis wajib (domain invariants) & pedoman agent
├── CHANGELOG.md              # Catatan rilis per versi (v0.1.0, v1.0.0)
├── README.md                 # Ringkasan proyek & panduan menjalankan lokal
├── agents/
│   ├── ROADMAP.md            # Indeks master roadmap & urutan dokumen .md
│   ├── PRD.md                # Spesifikasi produk & alur pengguna
│   ├── DATA_MODEL.md         # Skema 7 tabel & aturan integritas data
│   ├── API_CONTRACT.md       # Spesifikasi REST API & katalog error code
│   ├── ARCHITECTURE.md       # Arsitektur backend, keamanan & auto-close
│   ├── DESIGN_SYSTEM.md      # Sistem desain Claymorphism & aksesibilitas
│   ├── COMPONENT_ARCHITECTURE.md # Hirarki UI primitives & komponen fitur
│   ├── ROADMAP_BACKEND.md    # Fase eksekusi backend (B01–B17)
│   ├── ROADMAP_FRONTEND.md   # Fase eksekusi frontend (F01–F13)
│   └── DEPLOYMENT.md         # Panduan & checklist deploy produksi
├── backend/                  # Source code REST API Go, migrations, Dockerfile, docs API
└── frontend/                 # Source code React + TypeScript + Vite + vercel.json
```

---

## Menjalankan Secara Lokal

### Prasyarat
- **Go** `1.24+`
- **Node.js** `20+` & `npm`
- **MySQL 8** (lokal atau Docker)

### 1. Clone Repositori & Siapkan Database
```bash
git clone https://github.com/muhammadainulfuady/GoFinance.git
cd GoFinance
```
Buat database kosong di MySQL lokal:
```sql
CREATE DATABASE IF NOT EXISTS gofinance;
```

### 2. Jalankan Backend (Go)
```bash
cd backend
cp .env.example .env
```
Sesuaikan nilai `DB_DSN` dan `JWT_SECRET` di `backend/.env`, lalu jalankan migrasi & server:
```bash
go run ./cmd/migrate up
go run ./cmd/api
```
Server berjalan di `http://localhost:8080` (cek `GET http://localhost:8080/api/v1/health`).

### 3. Jalankan Frontend (React + Vite)
Buka terminal baru:
```bash
cd frontend
npm install
npm run dev
```
Aplikasi terbuka di `http://localhost:5173`.

---

## Menjalankan Pengujian & Verifikasi

**Backend (8 paket unit & service test):**
```bash
cd backend
go vet ./...
go test -count=1 ./...
go build ./...
```

**Frontend (typecheck, lint & production build):**
```bash
cd frontend
npx tsc --noEmit
npm run lint
npm run build
```

Koleksi pengujian API juga tersedia di `backend/docs/openapi.json` dan `backend/docs/gofinance.postman_collection.json`.

---

## Pembuat

Dibangun oleh **Muhammad Ainul Fuady** — Backend Developer, Gresik.  
GitHub: [@muhammadainulfuady](https://github.com/muhammadainulfuady)
