# ROADMAP BACKEND — GoFinance

Peta kerja bertahap untuk **Backend GoFinance** (**Golang + `httprouter` + MySQL Raw SQL + JWT**). Dipecah menjadi **16 fase kecil (`B01`–`B16`)** agar tiap konsep Go mudah diulas, diuji, dan diverifikasi satu per satu.

Acuan dokumen:
- [PRD.md](file:///D:/PROJECT/GoFinance/agents/PRD.md)
- [ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/ARCHITECTURE.md)
- [DATA_MODEL.md](file:///D:/PROJECT/GoFinance/agents/DATA_MODEL.md)
- [API_CONTRACT.md](file:///D:/PROJECT/GoFinance/agents/API_CONTRACT.md)
- [ROADMAP_FRONTEND.md](file:///D:/PROJECT/GoFinance/agents/ROADMAP_FRONTEND.md)

---

## Phase B01 — Inisialisasi Module Go, `.env` & Config Loader
**Fokus Belajar**: Struktur project Go (`cmd/` vs `internal/`), `go.mod`, parsing environment variable dengan `godotenv`.

**Target File**:
- `.gitignore`
- `backend/go.mod`, `backend/.env.example`, `backend/.env`
- `backend/internal/config/config.go`, `backend/internal/config/config_test.go`

**Checklist**:
- [x] Inisialisasi `backend/go.mod` (`go 1.27+`) dan install dependensi inti (`httprouter`, `go-sql-driver/mysql`, `golang-migrate/v4`, `godotenv`, `validator/v10`, `golang-jwt/jwt/v5`, `golang.org/x/crypto`, `testify`).
- [x] Buat `.gitignore`, `.env.example`, dan `.env` lokal berisi `APP_ENV`, `APP_PORT`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `JWT_SECRET`, `JWT_TTL_HOURS`, `DEFAULT_TIMEZONE`, dan `CORS_ALLOWED_ORIGINS`.
- [x] Implementasi `config.Load()` di `config.go` (merakit `DBDSN` dengan `parseTime=true&loc=UTC` dan mengembalikan error jelas jika `DB_NAME` / `JWT_SECRET` kosong atau `DEFAULT_TIMEZONE` tidak valid).

**Done**: `go mod tidy` bersih dan unit test sederhana `config.Load()` lulus.

---

## Phase B02 — Koneksi MySQL, `time/tzdata` & Helper Transaksi `sql.Tx`
**Fokus Belajar**: `database/sql`, connection pooling, timezone database embed untuk Windows, dan pola wrapper `WithTx` agar rollback otomatis aman.

**Target File**:
- `backend/internal/database/mysql.go`
- `backend/internal/database/tx.go`

**Checklist**:
- [x] Buat `NewMySQL(dsn string) (*sql.DB, error)` dengan `parseTime=true&loc=UTC` + konfigurasi `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`, dan `PingContext`.
- [x] Buat helper `WithTx(ctx, db, fn func(tx *sql.Tx) error) error` di `tx.go` (otomatis `Rollback` jika `fn` return error atau panic, `Commit` jika sukses).
- [x] Pastikan `import _ "time/tzdata"` disiapkan untuk entry point agar `time.LoadLocation("Asia/Jakarta")` selalu berhasil di Windows.

**Done**: Koneksi ke MySQL lokal berhasil teruji dan helper `WithTx` siap dipakai repository/service.

---

## Phase B03 — SQL Migration (`golang-migrate`) untuk 7 Tabel
**Fokus Belajar**: Skema MySQL raw DDL, foreign key `id_<nama_tabel>`, constraint unik, index, dan migrasi `up`/`down`.

**Target File**:
- `backend/migrations/000001_init.up.sql`
- `backend/migrations/000001_init.down.sql`
- `backend/migrations/embed.go`
- `backend/cmd/migrate/main.go` *(runner migrasi ringan memakai `golang-migrate`)*

**Checklist**:
- [x] Tulis `000001_init.up.sql` untuk 7 tabel sesuai [DATA_MODEL.md](file:///D:/PROJECT/GoFinance/agents/DATA_MODEL.md): `users` (kolom `password`), `wallets`, `wallet_mutations`, `daily_sessions`, `allowance_entries`, `daily_transactions`, `savings_ledger`.
- [x] Pastikan seluruh PK & FK mengikuti pola `id_<nama_tabel>`, nominal uang bertipe `BIGINT`, dan timestamp `DATETIME(3)`.
- [x] Tulis `000001_init.down.sql` dengan urutan `DROP TABLE` terbalik dari child ke parent.
- [x] Buat command runner `up` dan `down` agar migrasi mudah dijalankan dari CLI.

**Done**: Menjalankan migrasi `up` sukses membuat 7 tabel di MySQL lokal, `down` menghapus bersih, dan `up` ulang berjalan tanpa error.

---

## Phase B04 — HTTP Server `httprouter`, JSON Response Helper & Health Check
**Fokus Belajar**: `net/http`, `julienschmidt/httprouter`, encoding/decoding JSON standar, dan struktur error response yang konsisten.

**Target File**:
- `backend/internal/handler/response.go`, `backend/internal/handler/response_test.go`
- `backend/internal/handler/health.go`, `backend/internal/handler/health_test.go`
- `backend/cmd/api/main.go`

**Checklist**:
- [x] Buat helper `WriteSuccess(w, code, message, data)` (`status: "OK"`), `WriteError(w, code, message, data)` (`status: "error"`, `data` berupa `nil` atau `{ error_code, details }`), dan `DecodeJSON` sesuai format 4 field di [API_CONTRACT.md](file:///D:/PROJECT/GoFinance/agents/API_CONTRACT.md).
- [x] Buat `HealthHandler` untuk `GET /api/v1/health` yang mengecek `db.PingContext`.
- [x] Rakit `httprouter.New()` dan `http.Server` di `cmd/api/main.go` dengan timeout (`ReadTimeout`, `WriteTimeout`, `IdleTimeout`).

**Done**: `go run ./cmd/api` menyala dan `GET /api/v1/health` mengembalikan `200 OK` JSON 4 field (`code`, `status`, `message`, `data`).

---

## Phase B05 — Middleware Logging (`log/slog`) & CORS (`OPTIONS` Preflight)
**Fokus Belajar**: Pola pembungkus `http.Handler` di luar `*httprouter.Router` agar `OPTIONS` preflight tidak bentrok dengan routing.

**Target File**:
- `backend/internal/middleware/logger.go`, `backend/internal/middleware/logger_test.go`
- `backend/internal/middleware/cors.go`, `backend/internal/middleware/cors_test.go`

**Checklist**:
- [x] Buat `Logger` middleware memakai `log/slog` untuk mencatat method, path, status code, durasi, dan `X-Timezone`.
- [x] Buat `CORS` middleware yang mengizinkan origin dari `.env`, method `GET, POST, PUT, DELETE, OPTIONS`, dan header `Content-Type, Authorization, X-Timezone`, lalu membalas `204 No Content` untuk preflight `OPTIONS`.
- [x] Pasang `CORS(Logger(router))` di `cmd/api/main.go`.

**Done**: Request `OPTIONS` ke endpoint mana pun langsung lolos CORS (`204`), dan log request tercetak rapi di terminal.

---

## Phase B06 — Model Auth, Validasi (`validator/v10`) & User Repository
**Fokus Belajar**: Struct tag validation dengan `go-playground/validator` dan query raw SQL (`QueryRowContext` / `ExecContext`) di Go.

**Target File**:
- `backend/internal/model/auth.go`, `backend/internal/model/validator.go`, `backend/internal/model/auth_test.go`
- `backend/internal/repository/errors.go`, `backend/internal/repository/user_repo.go`, `backend/internal/repository/user_repo_test.go`

**Checklist**:
- [x] Definisikan `RegisterRequest` (`name`, `email`, `password`) dan `LoginRequest` (`email`, `password`) lengkap dengan tag `validate` + helper menerjemahkan error validasi ke field-level JSON.
- [x] Implementasi `UserRepository`: `CreateUser(ctx, tx, user)` (return `id_users`), `FindByEmail(ctx, email)`, `FindByID(ctx, idUsers)`, dan `UpdateTimezone(ctx, idUsers, tz)`.

**Done**: Fungsi repository teruji dengan query raw SQL dan tag validator berjalan akurat.

---

## Phase B07 — Register (`bcrypt`) & Inisialisasi Dompet Atomik
**Fokus Belajar**: Password hashing `bcrypt` dan menjaga integritas 2 tabel (`users` + `wallets`) dalam 1 `sql.Tx`.

**Target File**:
- `backend/internal/service/errors.go`, `backend/internal/service/auth_service.go`, `backend/internal/service/auth_service_test.go`
- `backend/internal/handler/auth_handler.go`, `backend/internal/handler/auth_handler_test.go`
- `backend/internal/repository/wallet_repo.go` *(method `CreateInitialWallet` & `FindByUserID`)*

**Checklist**:
- [x] Implementasi `AuthService.Register`: cek email duplikat (`409 EMAIL_ALREADY_EXISTS`), hash password dengan `bcrypt.DefaultCost`.
- [x] Jalankan `WithTx`: insert ke `users` (kolom `password`) + insert ke `wallets` (`main_balance = 0`, `savings_balance = 0`).
- [x] Daftarkan `POST /api/v1/auth/register` di `httprouter`.

**Done**: Hit `POST /api/v1/auth/register` membuat akun dan baris `wallets` bernilai `0` secara atomik di MySQL (`201 Created`).

---

## Phase B08 — Login JWT (`golang-jwt/jwt/v5`) & Auth Middleware
**Fokus Belajar**: Pembuatan & verifikasi token JWT `HS256`, menyimpan claim `id_users` ke `context.Context`, dan proteksi route `httprouter`.

**Target File**:
- `backend/internal/model/auth.go`
- `backend/internal/service/auth_service.go`, `backend/internal/service/auth_service_test.go`
- `backend/internal/handler/auth_handler.go`, `backend/internal/handler/auth_handler_test.go`
- `backend/internal/middleware/auth.go`, `backend/internal/middleware/auth_test.go`

**Checklist**:
- [x] Implementasi `AuthService.Login`: verifikasi email & `bcrypt.CompareHashAndPassword`, lalu terbitkan JWT `HS256` berisi `id_users`, `email`, `exp`, `iat`.
- [x] Daftarkan `POST /api/v1/auth/login`.
- [x] Implementasi `RequireAuth(next httprouter.Handle) httprouter.Handle`: baca `Authorization: Bearer <token>`, validasi token, simpan `id_users` ke `r.Context()`, dan balas `401` bila tidak valid.
- [x] Tulis unit test di `auth_service_test.go` (register, duplikat email, login sukses/gagal, verifikasi token valid/expired).

**Done**: Login mengembalikan JWT valid dan unit test auth (`go test ./internal/service -run TestAuth`) lulus.

---

## Phase B09 — Utilitas Zona Waktu (`X-Timezone`) & Perhitungan Batas `00:00`
**Fokus Belajar**: Paket `time` di Go, `*time.Location`, konversi UTC <-> waktu lokal user, serta cara menghitung tepat pukul `00:00:00` hari berikutnya.

**Target File**:
- `backend/internal/timezone/timezone.go`
- `backend/internal/timezone/timezone_test.go`

**Checklist**:
- [x] Implementasi `Resolve(tzName string) (*time.Location, string)` -> fallback ke `"Asia/Jakarta"` jika kosong atau invalid.
- [x] Implementasi `LocalDate(nowUTC time.Time, loc *time.Location) string` (`YYYY-MM-DD`).
- [x] Implementasi `NextMidnightUTC(sessionDate string, loc *time.Location) (time.Time, error)` untuk menghitung batas `00:00:00` hari berikutnya secara presisi (termasuk lintas tahun/kabisat).
- [x] Tulis `timezone_test.go` untuk berbagai timezone (`Asia/Jakarta`, `Asia/Makassar`, `Asia/Jayapura`, timezone invalid fallback).

**Done**: `go test ./internal/timezone/...` lulus untuk seluruh kasus tanggal dan pergantian `00:00`.

---

## Phase B10 — Manajemen Saldo Utama & Buku Besar Tabungan
**Fokus Belajar**: Row-level locking (`SELECT ... FOR UPDATE`) di dalam `sql.Tx` dan audit ledger (`wallet_mutations` & `savings_ledger`).

**Target File**:
- `backend/internal/model/wallet.go`
- `backend/internal/repository/wallet_repo.go`
- `backend/internal/service/wallet_service.go`, `backend/internal/service/wallet_service_test.go`
- `backend/internal/handler/wallet_handler.go`, `backend/internal/handler/wallet_handler_test.go`

**Checklist**:
- [x] Implementasi `AdjustMainBalance` (`POST /api/v1/wallet/adjust`): dukung `TOPUP` dan `DEDUCT` (`amount > 0`).
- [x] Lock baris `wallets` dengan `SELECT ... FOR UPDATE` untuk `id_users`; tolak `DEDUCT` jika `main_balance < amount` (`422 INSUFFICIENT_MAIN_BALANCE`).
- [x] Update `wallets.main_balance` + catat baris ke `wallet_mutations` lengkap dengan `balance_after`.
- [x] Implementasi `GET /api/v1/wallet/mutations` dan `GET /api/v1/savings/ledger` terurut `occurred_at DESC` milik `id_users`.

**Done**: Tambah/kurangi Saldo Utama tercatat rapi beserta `balance_after`, dan `Tabungan` tetap tidak punya fitur tarik manual.

---

## Phase B11 — Ambil Jatah Harian (`1x per Hari`) (`daily_sessions` + `allowance_entries`)
**Fokus Belajar**: Pembuatan sesi harian kondisional (`INSERT` jika belum ada, tolak duplikasi saat `OPEN`) dan penegakan kunci disiplin sesi tertutup.

**Target File**:
- `backend/internal/model/session.go`
- `backend/internal/repository/session_repo.go`
- `backend/internal/service/session_service.go`, `backend/internal/service/session_allowance_test.go` *(bagian Ambil Jatah)*
- `backend/internal/handler/session_handler.go`, `backend/internal/handler/session_handler_test.go`

**Checklist**:
- [x] Implementasi `TakeAllowance` (`POST /api/v1/sessions/today/allowance`):
  - Jalankan catch-up auto-close terlebih dahulu.
  - Lock `wallets` (`FOR UPDATE`) dan cek `daily_sessions` untuk `session_date` lokal hari ini.
  - Jika sesi hari ini sudah berstatus `CLOSED_MANUAL` / `CLOSED_AUTO` -> tolak (`409 SESSION_ALREADY_CLOSED`).
  - Jika sesi hari ini sudah `OPEN` dan sudah punya entri jatah aktif -> tolak (`409 ALLOWANCE_ALREADY_TAKEN`, perubahan nominal wajib lewat endpoint `PUT` Sesuaikan Jatah).
  - Jika belum ada -> buat `daily_sessions` berstatus `OPEN` dengan `timezone` aktif.
  - Validasi `main_balance >= amount` (`422 INSUFFICIENT_MAIN_BALANCE`).
  - Kurangi `main_balance`, set `total_allowance`, insert `allowance_entries` dan `wallet_mutations(ALLOWANCE_OUT)`.

**Done**: Ambil jatah hanya dapat dilakukan 1x untuk membuka sesi hari, tercatat lengkap dengan `occurred_at`, menolak pengambilan ulang di hari yang sama (`ALLOWANCE_ALREADY_TAKEN`), dan terkunci jika hari sudah selesai.

---

## Phase B12 — Catat Transaksi Harian (`EXPENSE` & `MANUAL_SAVING`) + Anti-Minus
**Fokus Belajar**: Percabangan mutasi antar kantong dalam 1 `sql.Tx` dan desain error detail untuk *actionable UI shortcut*.

**Target File**:
- `backend/internal/repository/transaction_repo.go`
- `backend/internal/service/session_service.go`, `backend/internal/service/session_transaction_test.go` *(bagian Catat Transaksi)*
- `backend/internal/handler/session_handler.go`, `backend/internal/handler/session_handler_test.go`

**Checklist**:
- [x] Implementasi `RecordTransaction` (`POST /api/v1/sessions/today/transactions`) untuk `type` = `EXPENSE` | `MANUAL_SAVING`.
- [x] Pastikan ada sesi `OPEN` hari ini (`409 NO_ACTIVE_SESSION` jika belum ambil jatah; `409 SESSION_ALREADY_CLOSED` jika sudah ditutup).
- [x] Hitung `remaining = total_allowance - total_expense - total_manual_saving`. Jika `amount > remaining` -> tolak (`422 INSUFFICIENT_ALLOWANCE`, sertakan `error_code` dan `details.remaining_allowance` di `data`).
- [x] Jika `EXPENSE`: tambah `daily_sessions.total_expense`, insert `daily_transactions`.
- [x] Jika `MANUAL_SAVING`: tambah `daily_sessions.total_manual_saving`, tambah `wallets.savings_balance`, insert `daily_transactions`, dan insert `savings_ledger(MANUAL_SAVING)` dengan `balance_after`.

**Done**: `EXPENSE` mengurangi sisa jatah; `MANUAL_SAVING` mengurangi sisa jatah sekaligus langsung menambah Tabungan; transaksi > sisa jatah ditolak rapi.

---

## Phase B13 — Edit & Hapus Item (`allowance_entries` & `daily_transactions`)
**Fokus Belajar**: Perhitungan `delta` saat mutasi edit/hapus, validasi parameter `:id` + kepemilikan `id_users`, dan menjaga semua invariant tanpa minus.

**Target File**:
- `backend/internal/service/session_service.go`, `backend/internal/service/session_edit_delete_test.go` *(bagian Edit & Hapus)*
- `backend/internal/handler/session_handler.go`, `backend/internal/handler/session_handler_test.go`

**Checklist**:
- [x] Implementasi `PUT /api/v1/sessions/today/transactions/:id` dan `DELETE /api/v1/sessions/today/transactions/:id`:
  - Validasi `:id` integer positif + filter `id_users` (`404` jika tidak ditemukan).
  - Tolak jika sesi bukan `OPEN` (`409 SESSION_ALREADY_CLOSED`).
  - Hitung `delta = newAmount - oldAmount` (`0 - oldAmount` untuk hapus); tolak jika `delta > remaining`.
  - Sinkronkan `total_expense` / `total_manual_saving`, serta jika `MANUAL_SAVING` ikut ubah `wallets.savings_balance += delta` dan catat `savings_ledger(SAVING_EDIT_ADJUSTMENT)`.
- [x] Implementasi **Sesuaikan Jatah** (`PUT /api/v1/sessions/today/allowance/:id`) dan hapus jatah (`DELETE /api/v1/sessions/today/allowance/:id`):
  - Cek sesi `OPEN` dan kepemilikan `id_users`.
  - Cek `(total_allowance + delta) >= (total_expense + total_manual_saving)` (`422 ALLOWANCE_BELOW_SPENT`).
  - Cek `main_balance >= delta` jika `delta > 0` (`422 INSUFFICIENT_MAIN_BALANCE`).
  - Sinkronkan `total_allowance`, `wallets.main_balance`, dan `wallet_mutations` (`ALLOWANCE_OUT` / `ALLOWANCE_REFUND`).

**Done**: Salah catat `9.000` -> edit `10.000` maupun hapus item menyinkronkan semua saldo secara atomik dan menolak perubahan jika sesi sudah ditutup.

---

## Phase B14 — Penutupan Hari Manual & Auto-Close `00:00` (2 Lapis + Goroutine)
**Fokus Belajar**: Goroutine background ticker, `context.Context` cancellation untuk graceful shutdown, dan *catch-up reconciliation*.

**Target File**:
- `backend/internal/service/close_service.go`, `backend/internal/service/close_service_test.go`
- `backend/cmd/api/main.go` *(ticker goroutine + `signal.NotifyContext`)*

**Checklist**:
- [x] Implementasi `CloseTodayManual` (`POST /api/v1/sessions/today/close`):
  - Lock `wallets` & `daily_sessions` (`FOR UPDATE`).
  - Hitung `remaining`; jika `remaining > 0`, pindahkan ke `wallets.savings_balance`, isi `swept_to_savings`, dan insert `savings_ledger(AUTO_SWEEP)`.
  - Set `status = 'CLOSED_MANUAL'` dan `closed_at = nowUTC`.
- [x] Implementasi `CatchUpOpenSessions(ctx, idUsers, nowUTC)` (Lapis 1):
  - Sweep setiap sesi `OPEN` yang `nowUTC >= NextMidnightUTC(session_date, session.timezone)` menjadi `CLOSED_AUTO` dengan `closed_at = midnightUTC`.
  - Jika `remaining == 0`, tutup sesi tanpa menulis baris `savings_ledger` bernilai nol.
- [x] Implementasi goroutine `time.NewTicker(1 * time.Minute)` di `cmd/api/main.go` (Lapis 2) untuk sweep otomatis saat server aktif melewati tengah malam, lengkap dengan graceful shutdown saat `SIGINT`/`SIGTERM`.

**Done**: Klik selesai manual maupun melewati `00:00` (baik server hidup maupun catch-up setelah mati berhari-hari) menyapu sisa jatah ke Tabungan tepat satu kali.

---

## Phase B15 — Dashboard, Riwayat Ringkas, Detail `:date` & Suite Test `testify`
**Fokus Belajar**: Query agregasi & detail per tanggal, serta penulisan test suite end-to-end logika bisnis dengan `testify`.

**Target File**:
- `backend/internal/service/dashboard_service.go`
- `backend/internal/handler/dashboard_handler.go`, `backend/internal/handler/dashboard_handler_test.go`
- `backend/internal/handler/history_handler.go`, `backend/internal/handler/history_handler_test.go`
- `backend/internal/service/session_service_test.go`

**Checklist**:
- [x] Implementasi `GET /api/v1/dashboard`: jalankan catch-up auto-close, kembalikan `main_balance`, `savings_balance`, `active_timezone`, dan status + detail sesi hari ini (`NONE` / `OPEN` / `CLOSED_*`, daftar `allowance_entries`, `daily_transactions`, `remaining_allowance`).
- [x] Implementasi `GET /api/v1/history`: daftar ringkas per `session_date DESC` (total jatah, pengeluaran, nabung manual, swept sisa, total masuk tabungan, status tutup hari).
- [x] Implementasi `GET /api/v1/history/:date`: validasi format `YYYY-MM-DD`, kembalikan rincian lengkap hari tersebut (`allowance_entries`, `daily_transactions`, `savings_ledger`) atau `404` bila kosong.
- [x] Tulis test lengkap di `session_service_test.go`:
  1. Skenario referensi PRD (`1.000.000` -> `20.000` -> `10.000` + `5.000` -> tutup hari -> Saldo `980.000`, Tabungan `10.000`).
  2. Validasi anti-minus (transaksi > sisa jatah & ambil jatah > saldo utama).
  3. Sesuaikan jatah & edit/hapus (`EXPENSE`, `MANUAL_SAVING`, `allowance_entries`) saat `OPEN` & penolakan bila membuat minus.
  4. Penolakan `POST` ambil jatah kedua pada hari yang sama (`ALLOWANCE_ALREADY_TAKEN`) & kunci disiplin setelah `Selesai Hari Ini` (`SESSION_ALREADY_CLOSED`).
  5. Auto-close tepat `00:00` & catch-up lintas beberapa hari.
  6. Isolasi data antar user (`id_users` A vs B).
- [x] Jalankan `go test -v ./...` dan `go build ./...`.

**Done**: Seluruh test `testify` lulus 100%, `go build ./...` bersih, dan seluruh API GoFinance siap dikonsumsi frontend.

---

## Phase B16 — Kontrak API `.json` (`openapi.json`, Postman Collection) & Uji Coba di Bruno
**Fokus Belajar**: Standarisasi kontrak API machine-readable (OpenAPI 3.0 & Collection JSON), manajemen environment variable (`baseUrl`, `token`, `timezone`), dan uji coba API end-to-end menggunakan **Bruno**.

**Target File**:
- `backend/docs/openapi.json`
- `backend/docs/gofinance.postman_collection.json`

**Checklist**:
- [x] Susun `backend/docs/openapi.json` (OpenAPI 3.0.3) untuk seluruh 16 endpoint `/api/v1/*` sesuai [API_CONTRACT.md](file:///D:/PROJECT/GoFinance/agents/API_CONTRACT.md), lengkap dengan `BearerAuth` security scheme, header `X-Timezone`, schema request body, dan schema response 4 field (`code`, `status`, `message`, `data`).
- [x] Susun `backend/docs/gofinance.postman_collection.json` (format Collection v2.1 yang kompatibel di-import langsung ke **Bruno** maupun Postman), berisi variabel `{{baseUrl}}` (`http://localhost:8080/api/v1`), `{{token}}`, `{{timezone}}` (`Asia/Jakarta`), serta contoh payload untuk semua skenario sukses dan error.
- [x] Perbarui `backend/docs/openapi.json` & `backend/docs/gofinance.postman_collection.json` untuk aturan 1x `POST` (`409 ALLOWANCE_ALREADY_TAKEN`), **Sesuaikan Jatah** (`PUT`), dan pesan shortcut `INSUFFICIENT_ALLOWANCE`.
- [x] Import `openapi.json` / `gofinance.postman_collection.json` ke **Bruno** dan jalankan uji coba berurutan:
  1. `GET /health` -> `200 OK`
  2. `POST /auth/register` -> `201 Created`
  3. `POST /auth/login` -> `200 OK` (simpan JWT ke environment variable `token` di Bruno)
  4. `POST /wallet/adjust` (`TOPUP 1.000.000`) -> `200 OK`
  5. `POST /sessions/today/allowance` (`20.000`) -> `201 Created`
  6. `POST /sessions/today/transactions` (`EXPENSE 10.000`, `MANUAL_SAVING 5.000`, uji edit `PUT`, dan uji tolak `INSUFFICIENT_ALLOWANCE` `422`)
  7. `POST /sessions/today/close` -> `200 OK` (verifikasi kunci `409 SESSION_ALREADY_CLOSED` saat coba ambil jatah lagi)
  8. `GET /dashboard`, `GET /history`, dan `GET /history/:date` -> `200 OK`

**Done**: File `openapi.json` dan `gofinance.postman_collection.json` valid JSON, sukses di-import ke Bruno, dan seluruh skenario API lolos uji langsung ke server Go + MySQL lokal.

---

## Phase B17 — Manajemen Profil Pengguna (Foto Avatar, Edit Nama/Email, Ganti Password)
**Fokus Belajar**: Migrasi skema tambahan (`000002`), parsing `multipart/form-data` di Go `net/http`, deteksi MIME magic bytes (`http.DetectContentType`), manajemen file lokal aman, dan verifikasi `bcrypt` password lama.

**Target File**:
- `backend/migrations/000002_add_user_avatar.up.sql`, `backend/migrations/000002_add_user_avatar.down.sql`
- `backend/internal/model/auth.go` *(tambah `avatar_url`, `UpdateProfileRequest`, `ChangePasswordRequest`, `ProfileDTO`)*
- `backend/internal/repository/user_repo.go` *(tambah `UpdateProfile`, `UpdatePassword`, `UpdateAvatar`)*
- `backend/internal/service/profile_service.go`, `backend/internal/service/profile_service_test.go`
- `backend/internal/handler/profile_handler.go`, `backend/internal/handler/profile_handler_test.go`
- `backend/cmd/api/main.go` *(route `/api/v1/profile*` dan static serve `/uploads/avatars/*filepath`)*
- `backend/docs/openapi.json`, `backend/docs/gofinance.postman_collection.json`

**Checklist**:
- [x] Tambah migrasi `000002_add_user_avatar` (`ALTER TABLE users ADD COLUMN avatar_url VARCHAR(255) NULL AFTER password`) dan jalankan `go run ./cmd/migrate up`.
- [x] Sertakan `avatar_url` pada response `register`, `login`, dan `GET /api/v1/profile`.
- [x] Implementasi `PUT /api/v1/profile` (ubah `name` & `email`, validasi unik `409 EMAIL_ALREADY_EXISTS`).
- [x] Implementasi `PUT /api/v1/profile/password` (wajib verifikasi `current_password` dengan `bcrypt` -> `422 INVALID_CURRENT_PASSWORD` bila salah, hash `new_password`).
- [x] Implementasi `POST /api/v1/profile/avatar` (maks `2 MB` -> `413 FILE_TOO_LARGE`, cek MIME `JPEG`/`PNG`/`WebP` -> `422 INVALID_FILE_TYPE`, simpan ke `backend/uploads/avatars/`, hapus foto lama) dan `DELETE /api/v1/profile/avatar`.
- [x] Sajikan `GET /uploads/avatars/*filepath` secara aman dan perbarui `openapi.json` serta `gofinance.postman_collection.json`.
- [x] Tulis unit & service test lengkap (`profile_service_test.go`, `profile_handler_test.go`) lalu jalankan `go vet ./...`, `go test -count=1 ./...`, dan `go build ./...`.

**Done**: Seluruh fitur profil (lihat, edit nama/email, ganti password, upload/hapus avatar) lulus unit test dan siap dipakai di frontend `/profil`.
