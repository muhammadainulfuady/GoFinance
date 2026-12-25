# Changelog

Semua perubahan penting pada spesifikasi domain, API, dan implementasi **GoFinance** dicatat di berkas ini.

## [Unreleased]

### Changed
- **Revisi Aturan Jatah Harian (`1x Ambil Jatah` + `Sesuaikan Jatah`)**:
  - `POST /api/v1/sessions/today/allowance` kini dibatasi maksimal **1 kali per hari** untuk membuka sesi hari (`OPEN`).
  - Penambahan atau pengurangan nominal jatah selama sesi masih `OPEN` dilakukan melalui fitur **Sesuaikan Jatah** (`PUT /api/v1/sessions/today/allowance/:id`), bukan dengan memanggil `POST` berulang kali.
  - Pesan error `422 INSUFFICIENT_ALLOWANCE` dan alur shortcut UI diperbarui agar mengarahkan pengguna ke **Sesuaikan Jatah**.
  - Dokumen yang diselaraskan: `AGENTS.md`, `agents/PRD.md`, `agents/DATA_MODEL.md`, `agents/API_CONTRACT.md`, `agents/ARCHITECTURE.md`, `agents/ROADMAP_BACKEND.md`, dan `agents/ROADMAP_FRONTEND.md`.

### Added
- Error code baru `409 ALLOWANCE_ALREADY_TAKEN` ketika pengguna mencoba memanggil `POST /api/v1/sessions/today/allowance` lagi pada hari yang jatahnya sudah diambil.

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
