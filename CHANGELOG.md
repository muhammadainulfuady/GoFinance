# Changelog

Semua perubahan penting pada spesifikasi domain, API, dan implementasi **GoFinance** dicatat di berkas ini.

## [Unreleased]

---

## [1.0.0] - 2026-12-26

Rilis produksi pertama **GoFinance** — live di **`https://gofinance.karyaku.art`**.

### Added
- **Deployment Produksi & Infrastruktur Cloud**:
  - Multi-stage `backend/Dockerfile` membangun 1 static Linux binary Go (`/app/gofinance`, `alpine:3.21` + `ca-certificates` + `tzdata`) dan auto-migrate TiDB-safe (`AUTO_MIGRATE=true`, `NoLock`, `tidb_skip_isolation_level_check=1`).
  - Dukungan `PORT` dinamis, `UPLOAD_DIR` Persistent Volume (`/app/uploads/avatars`), `X-Forwarded-For` IP detection pada `RateLimiter`, serta `frontend/vercel.json` (SPA rewrite anti-404 + HTTP security headers).
  - Live deployment di **Vercel** (`https://gofinance.karyaku.art`), **Railway** (`https://api-gofinance.up.railway.app`), **TiDB Cloud Serverless** (`ap-southeast-1`), dan DNS **Hostinger** (`karyaku.art`), terdokumentasi di `agents/DEPLOYMENT.md`.
- **Optimasi Performa Backend Lintas-Region**:
  - Mengaktifkan `InterpolateParams = true` dan `ConnMaxIdleTime = 2m` pada koneksi MySQL/TiDB untuk memangkas 3× network round-trip per query menjadi 1×.
  - Fast-path read-only pada `CatchUpOpenSessions` (hanya membuka transaksi `FOR UPDATE` saat benar-benar ada sesi lewat `00:00`) dan eksekusi paralel (*goroutines*) pada query baca independen di `DashboardService` & `WalletService`.
- **Keamanan Backend (Security Hardening)**:
  - Middleware HTTP `SecurityHeaders` (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`, `Content-Security-Policy`) beserta unit test (`security_test.go`).
  - Middleware per-IP `RateLimiter` (`429 RATE_LIMIT_EXCEEDED` + `Retry-After`) pada `/api/v1/auth/login`, `/api/v1/auth/register`, dan `/api/v1/profile/password` beserta unit test (`ratelimit_test.go`).
  - Validasi batas atas nominal `lte=1000000000000` (1 triliun IDR) untuk mencegah risiko *integer overflow*, validasi panjang minimum `JWT_SECRET >= 32` karakter di mode produksi, dan penamaan file avatar acak berbasis `crypto/rand`.
- **UI/UX Final, Logo Resmi & Halaman Baru**:
  - Logo resmi GoFinance (`frontend/public/logo-gofinance.png`, 512x512 PNG — filosofi 3 lapisan kantong dana: Saldo Utama, Jatah Harian, Tabungan Terlindungi) terpasang di favicon, header, drawer, halaman auth, `/design-system`, dan `/tentang`.
  - Komponen UI Primitive baru **`InfoTooltip`** (`(i)` popover Claymorphism) untuk kartu minimalis (memindahkan microcopy/helper text dari kartu metrik ke tooltip klik/tap).
  - Halaman khusus **Mutasi** (`/mutasi` dengan tab terpisah Saldo Utama & Tabungan) + detail (`/mutasi/:kind/:id`), serta halaman **Tentang** (`/tentang`) berisi profil pembuat, tautan GitHub, latar belakang & solusi, serta makna filosofi logo.
  - Jam realtime `HH:mm:ss WIB` di header, dialog konfirmasi sebelum logout (`ConfirmDialog`), dan Fluid UI (Dynamic Floating Morphing Navbar, Right Slide-In Drawer, smooth scrolling, dan transisi halaman/modal).

### Changed
- **Navigasi & Skala UI**:
  - Seluruh halaman produk diseragamkan ke skala ringkas **`size="sm"`**.
  - Navigasi di semua ukuran layar menggunakan **Hamburger Menu** (sisi kanan di samping jam realtime) dengan **Right Slide-In Drawer** (`Hari Ini`, `Riwayat`, `Mutasi`, `Profil`, `Tentang`, `Keluar`).
  - Halaman `/riwayat` diubah ke tata letak 1 kolom penuh responsif; baris timeline/mutasi menempatkan jam sebelum badge (`tabular-nums`) agar kolom jam lurus vertikal; dan pesan sesi terkunci menampilkan zona waktu serta tanggal besok (`besok, DD MMM YYYY pukul 00:00 WIB`).
  - Perbaikan mobile horizontal overflow (`overflow-x: clip` + `min-w-0` grid) dan badge `log`/`item` anti-wrap.
- **Revisi Aturan Jatah Harian (`1x Ambil Jatah` + `Sesuaikan Jatah`)**:
  - `POST /api/v1/sessions/today/allowance` kini dibatasi maksimal **1 kali per hari** untuk membuka sesi hari (`OPEN`).
  - Penambahan atau pengurangan nominal jatah selama sesi masih `OPEN` dilakukan melalui fitur **Sesuaikan Jatah** (`PUT /api/v1/sessions/today/allowance/:id`), bukan dengan memanggil `POST` berulang kali.
  - Pesan error `422 INSUFFICIENT_ALLOWANCE` dan alur shortcut UI diperbarui agar mengarahkan pengguna ke **Sesuaikan Jatah**.
  - Dokumen yang diselaraskan: `AGENTS.md`, `agents/PRD.md`, `agents/DATA_MODEL.md`, `agents/API_CONTRACT.md`, `agents/ARCHITECTURE.md`, `agents/ROADMAP_BACKEND.md`, dan `agents/ROADMAP_FRONTEND.md`.

### Added
- Error code baru `409 ALLOWANCE_ALREADY_TAKEN` ketika pengguna mencoba memanggil `POST /api/v1/sessions/today/allowance` lagi pada hari yang jatahnya sudah diambil.
- **Fitur Manajemen Profil Pengguna (Spesifikasi & Roadmap)**:
  - Penambahan kemampuan melihat & mengedit **Nama**, **Email**, **Password** (wajib verifikasi password lama), dan **Foto Profil** (`upload` / `hapus` avatar lokal di `backend/uploads/avatars/`, maks 2 MB, format `JPEG`/`PNG`/`WebP`).
  - Migrasi database baru `000002_add_user_avatar` (kolom `users.avatar_url VARCHAR(255) NULL`).
  - Endpoint baru: `GET /api/v1/profile`, `PUT /api/v1/profile`, `PUT /api/v1/profile/password`, `POST /api/v1/profile/avatar`, `DELETE /api/v1/profile/avatar`, serta penyajian berkas `GET /uploads/avatars/:filename`.
  - Error code baru: `422 INVALID_CURRENT_PASSWORD`, `422 INVALID_FILE_TYPE`, dan `413 FILE_TOO_LARGE`.
  - Komponen UI Primitives baru (`Avatar`, `ProfileChip`), hook `useProfile`, halaman `/profil`, serta fase baru **Phase B17** (`ROADMAP_BACKEND.md`) dan **Phase F13** (`ROADMAP_FRONTEND.md`).
  - Dokumen yang diselaraskan: `agents/PRD.md`, `agents/DATA_MODEL.md`, `agents/API_CONTRACT.md`, `agents/ARCHITECTURE.md`, `agents/DESIGN_SYSTEM.md`, `agents/COMPONENT_ARCHITECTURE.md`, `agents/ROADMAP_BACKEND.md`, dan `agents/ROADMAP_FRONTEND.md`.

---

## [0.1.0] - 2026-12-26

### Added
- **Inisialisasi & Dokumentasi Proyek**: Penetapan aturan domain di `AGENTS.md` serta penyusunan `agents/PRD.md`, `agents/ARCHITECTURE.md`, `agents/DATA_MODEL.md`, `agents/API_CONTRACT.md`, `agents/ROADMAP_BACKEND.md`, dan `agents/ROADMAP_FRONTEND.md`.
- **Backend Go (`B01`–`B16`)**:
  - Konfigurasi environment (`.env`, `config.go`), koneksi MySQL dengan transaksi atomik (`FOR UPDATE`), dan migrasi skema 7 tabel (`000001_init`).
  - Autentikasi multi-user berbasis JWT (`HS256`) + `bcrypt`, middleware logger & CORS, serta validasi request menggunakan `validator/v10`.
  - Pemisahan kantong `Saldo Utama`, `Jatah Hari Ini`, dan `Tabungan` beserta riwayat mutasi (`wallet_mutations` dan `savings_ledger`).
  - Auto-close sesi harian pukul `00:00` sesuai zona waktu aktif (`Asia/Jakarta` fallback) via background ticker + *catch-up reconciliation*.
  - Unit & service test suite lengkap dengan `testify`, plus kontrak `backend/docs/openapi.json` dan `backend/docs/gofinance.postman_collection.json` untuk pengujian di Bruno/Postman.
