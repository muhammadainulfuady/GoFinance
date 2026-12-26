# DATA_MODEL — GoFinance

Dokumen skema database **MySQL**, relasi antar entitas, aturan tipe data, dan mekanisme mutasi saldo untuk **GoFinance**.

---

## 1. Prinsip Desain Data

1. **Primary Key & Foreign Key Konsisten (`id_<nama_tabel>`)**:
   - Seluruh tabel memakai **`id_<nama_tabel> BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`** (contoh: `id_users`, `id_daily_sessions`, `id_daily_transactions`), dan setiap **Foreign Key** memakai nama kolom yang sama persis (`id_<nama_tabel>` tabel induknya).
   - Isolasi keamanan antar user dijaga lewat **JWT** dan pengecekan wajib `id_users` di setiap query yang menerima parameter `:id`.
2. **Presisi Bilangan Bulat (Integer IDR)**:
   - Seluruh nominal uang menggunakan **`BIGINT`** (Rupiah bulat, tanpa desimal/floating-point).
3. **Standar Waktu UTC + Timezone Sesi**:
   - Seluruh kolom timestamp disimpan dalam **UTC (`DATETIME(3)`)** dengan koneksi MySQL `parseTime=true&loc=UTC`.
   - Sesi harian menyimpan `session_date` (`DATE`) dan `timezone` aktif (contoh: `Asia/Jakarta`) untuk menentukan batas pergantian hari `00:00`.

---

## 2. Entity Relationship Diagram (ERD)

```mermaid
erDiagram
    users ||--|| wallets : owns
    users ||--o{ wallet_mutations : records
    users ||--o{ daily_sessions : opens
    users ||--o{ savings_ledger : accumulates
    daily_sessions ||--o{ allowance_entries : contains
    daily_sessions ||--o{ daily_transactions : contains
    daily_sessions ||--o{ savings_ledger : sweeps
    daily_transactions ||--o{ savings_ledger : sources

    users {
        bigint id_users PK
        varchar name
        varchar email UK
        varchar password
        varchar avatar_url
        varchar timezone
        datetime created_at
        datetime updated_at
    }

    wallets {
        bigint id_wallets PK
        bigint id_users UK
        bigint main_balance
        bigint savings_balance
        datetime updated_at
    }

    wallet_mutations {
        bigint id_wallet_mutations PK
        bigint id_users FK
        bigint id_daily_sessions FK
        enum type
        bigint amount
        bigint balance_after
        varchar note
        datetime occurred_at
        datetime created_at
    }

    daily_sessions {
        bigint id_daily_sessions PK
        bigint id_users FK
        date session_date
        varchar timezone
        enum status
        bigint total_allowance
        bigint total_expense
        bigint total_manual_saving
        bigint swept_to_savings
        datetime closed_at
        datetime created_at
        datetime updated_at
    }

    allowance_entries {
        bigint id_allowance_entries PK
        bigint id_daily_sessions FK
        bigint id_users FK
        bigint amount
        varchar note
        datetime occurred_at
        datetime created_at
        datetime updated_at
    }

    daily_transactions {
        bigint id_daily_transactions PK
        bigint id_daily_sessions FK
        bigint id_users FK
        enum type
        bigint amount
        varchar note
        datetime occurred_at
        datetime created_at
        datetime updated_at
    }

    savings_ledger {
        bigint id_savings_ledger PK
        bigint id_users FK
        bigint id_daily_sessions FK
        bigint id_daily_transactions FK
        enum source
        bigint amount
        bigint balance_after
        varchar note
        datetime occurred_at
        datetime created_at
    }
```

---

## 3. Spesifikasi Tabel MySQL & Kegunaan Kolom

### 3.1 `users`

Menyimpan data akun pengguna untuk autentikasi JWT dan preferensi zona waktu terakhir yang dipakai.

| Kolom           | Tipe & Constraint                             | Kegunaan                                                                                                                                |
| --------------- | --------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `id_users`      | `BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`  | Identitas unik internal pengguna (dipakai sebagai `user_id` di claim JWT dan FK di tabel lain).                                         |
| `name`          | `VARCHAR(100) NOT NULL`                       | Nama tampilan pengguna di dashboard dan profil.                                                                                         |
| `email`         | `VARCHAR(191) NOT NULL UNIQUE`                | Kredensial login pengguna; dipaksa unik agar satu email hanya untuk satu akun.                                                          |
| `password`      | `VARCHAR(255) NOT NULL`                       | Hash password menggunakan `bcrypt` (password asli tidak pernah disimpan).                                                               |
| `avatar_url`    | `VARCHAR(255) NULL`                           | Path relatif foto profil unggahan pengguna (misal `/uploads/avatars/u1_1735123456.webp`); bernilai `NULL` jika memakai avatar inisial. *(Ditambahkan pada migrasi `000002_add_user_avatar`.)* |
| `timezone`      | `VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta'` | Zona waktu IANA terakhir yang terdeteksi dari perangkat pengguna (`X-Timezone`), dipakai background ticker saat mengecek batas `00:00`. |
| `created_at`    | `DATETIME(3) NOT NULL`                        | Waktu akun pertama kali didaftarkan (UTC).                                                                                              |
| `updated_at`    | `DATETIME(3) NOT NULL`                        | Waktu terakhir profil/timezone akun diperbarui (UTC).                                                                                   |

---

### 3.2 `wallets`

Menyimpan posisi **Saldo Utama** dan **Tabungan** yang terpisah per user (`1:1` dengan `users`), dibuat otomatis bernilai `0` saat register.

| Kolom             | Tipe & Constraint                                            | Kegunaan                                                                                                                                                                                                                      |
| ----------------- | ------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `id_wallets`      | `BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`                 | Primary key tabel dompet.                                                                                                                                                                                                     |
| `id_users`        | `BIGINT UNSIGNED NOT NULL UNIQUE` _(FK -> `users.id_users`)_ | Pemilik dompet; dibuat `UNIQUE` agar 1 pengguna hanya punya tepat 1 dompet utama & tabungan.                                                                                                                                  |
| `main_balance`    | `BIGINT NOT NULL DEFAULT 0`                                  | Posisi **Saldo Utama (Saldo Besar)** saat ini dalam Rupiah bulat. Berkurang saat ambil jatah, bertambah/berkurang saat adjust manual.                                                                                         |
| `savings_balance` | `BIGINT NOT NULL DEFAULT 0`                                  | Posisi **Tabungan** saat ini yang terpisah penuh dari Saldo Utama. Tidak memiliki fitur tarik manual; hanya bertambah dari Nabung Manual & sisa auto-close (atau terkoreksi bila Nabung Manual hari berjalan diedit/dihapus). |
| `updated_at`      | `DATETIME(3) NOT NULL`                                       | Waktu terakhir `main_balance` atau `savings_balance` berubah (UTC).                                                                                                                                                           |

---

### 3.3 `wallet_mutations`

Log audit seluruh pergerakan **Saldo Utama** agar pengguna bisa melacak kapan saldo ditambah, dikurangi, atau dipakai untuk jatah harian.

| Kolom                 | Tipe & Constraint                                                       | Kegunaan                                                                                                                                                                                                                      |
| --------------------- | ----------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `id_wallet_mutations` | `BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`                            | Primary key catatan mutasi saldo utama.                                                                                                                                                                                       |
| `id_users`            | `BIGINT UNSIGNED NOT NULL` _(FK -> `users.id_users`)_                   | Pemilik mutasi saldo untuk isolasi query per user.                                                                                                                                                                            |
| `id_daily_sessions`   | `BIGINT UNSIGNED NULL` _(FK -> `daily_sessions.id_daily_sessions`)_     | Menghubungkan mutasi ke sesi harian jika mutasi berasal dari ambil/edit/hapus jatah (`NULL` bila top-up/kurangi saldo manual).                                                                                                |
| `type`                | `ENUM('TOPUP', 'DEDUCT', 'ALLOWANCE_OUT', 'ALLOWANCE_REFUND') NOT NULL` | Jenis pergerakan Saldo Utama: `TOPUP` (tambah manual), `DEDUCT` (kurangi manual), `ALLOWANCE_OUT` (keluar jadi jatah harian), `ALLOWANCE_REFUND` (kembali ke saldo utama karena jatah diedit turun/dihapus saat sesi `OPEN`). |
| `amount`              | `BIGINT NOT NULL`                                                       | Besar nominal mutasi (selalu positif `> 0`; arah tambah/kurang dibaca dari `type`).                                                                                                                                           |
| `balance_after`       | `BIGINT NOT NULL`                                                       | Snapshot nilai `main_balance` tepat setelah mutasi ini terjadi, untuk audit riwayat tanpa perlu hitung ulang dari awal.                                                                                                       |
| `note`                | `VARCHAR(255) NOT NULL DEFAULT ''`                                      | Keterangan opsional (misal _"Gajian"_, _"Ambil jatah pagi"_).                                                                                                                                                                 |
| `occurred_at`         | `DATETIME(3) NOT NULL`                                                  | Waktu kejadian mutasi sebenarnya (UTC, ditampilkan ke user sesuai zona waktu aktif).                                                                                                                                          |
| `created_at`          | `DATETIME(3) NOT NULL`                                                  | Waktu baris record disimpan ke database (UTC).                                                                                                                                                                                |

- **Index**: `(id_users, occurred_at DESC)` — mempercepat tampilan daftar riwayat mutasi Saldo Utama terbaru.

---

### 3.4 `daily_sessions`

Rekap amplop jatah per tanggal untuk satu user. Menjadi sumber utama untuk **Dashboard Hari Ini**, daftar **Riwayat Ringkas**, dan kunci disiplin **`Selesai Hari Ini` / `00:00`**.

| Kolom                 | Tipe & Constraint                                                      | Kegunaan                                                                                                                                                                                  |
| --------------------- | ---------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `id_daily_sessions`   | `BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`                           | Primary key sesi harian.                                                                                                                                                                  |
| `id_users`            | `BIGINT UNSIGNED NOT NULL` _(FK -> `users.id_users`)_                  | Pemilik sesi harian.                                                                                                                                                                      |
| `session_date`        | `DATE NOT NULL`                                                        | Tanggal lokal sesi berdasarkan `timezone` saat sesi dibuka (contoh: `2026-12-25`), dipakai juga sebagai `:date` di halaman detail riwayat.                                                |
| `timezone`            | `VARCHAR(64) NOT NULL`                                                 | Zona waktu aktif saat sesi dimulai (contoh: `Asia/Jakarta`), menjadi acuan pasti kapan pukul `00:00` hari berikutnya jatuh untuk auto-close sesi ini.                                     |
| `status`              | `ENUM('OPEN', 'CLOSED_MANUAL', 'CLOSED_AUTO') NOT NULL DEFAULT 'OPEN'` | Status kunci sesi: `OPEN` (masih berjalan, boleh sesuaikan jatah/catat transaksi/edit/hapus), `CLOSED_MANUAL` (ditutup tombol _Selesai Hari Ini_), `CLOSED_AUTO` (ditutup otomatis pukul `00:00`). |
| `total_allowance`     | `BIGINT NOT NULL DEFAULT 0`                                            | Total jatah harian pada tanggal ini (sinkron dengan entri aktif pada `allowance_entries`).                                                                                                |
| `total_expense`       | `BIGINT NOT NULL DEFAULT 0`                                            | Total seluruh pengeluaran jajan/makan pada tanggal ini (akumulasi `EXPENSE` dari `daily_transactions`).                                                                                   |
| `total_manual_saving` | `BIGINT NOT NULL DEFAULT 0`                                            | Total seluruh nabung manual dari jatah pada tanggal ini (akumulasi `MANUAL_SAVING` dari `daily_transactions`).                                                                            |
| `swept_to_savings`    | `BIGINT NOT NULL DEFAULT 0`                                            | Nominal sisa jatah yang otomatis disapu ke Tabungan saat sesi ditutup (`CLOSED_MANUAL` atau `CLOSED_AUTO`).                                                                               |
| `closed_at`           | `DATETIME(3) NULL`                                                     | Waktu sesi ditutup (UTC): waktu klik tombol saat manual, atau tepat pukul `00:00:00` hari berikutnya saat auto-close (`NULL` selama masih `OPEN`).                                        |
| `created_at`          | `DATETIME(3) NOT NULL`                                                 | Waktu sesi hari tersebut pertama kali dibuat saat pengambilan jatah pertama (UTC).                                                                                                        |
| `updated_at`          | `DATETIME(3) NOT NULL`                                                 | Waktu terakhir ringkasan sesi diperbarui (UTC).                                                                                                                                           |

- **Constraint & Index**:
  - `UNIQUE KEY uq_daily_sessions_user_date (id_users, session_date)` — menjamin 1 user hanya punya 1 sesi per tanggal (kunci disiplin agar setelah selesai tidak bisa buka sesi ganda di hari yang sama).
  - `INDEX idx_daily_sessions_status (id_users, status, session_date)` — mempercepat pencarian sesi `OPEN` untuk catch-up & background ticker `00:00`.

---

### 3.5 `allowance_entries`

Catatan pengambilan jatah harian beserta jam kejadiannya (`HH:mm`). Dalam satu sesi hari hanya dibuat 1 entri pengambilan jatah awal (`POST`); apabila ada perubahan nominal darurat selama sesi masih `OPEN`, nominal entri tersebut diperbarui melalui fitur **Sesuaikan Jatah** (`PUT`) dan riwayat selisih dananya tercatat di `wallet_mutations`.

| Kolom                  | Tipe & Constraint                                                       | Kegunaan                                                                                                   |
| ---------------------- | ----------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `id_allowance_entries` | `BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`                            | Primary key item jatah harian; dipakai sebagai `:id` di endpoint `PUT` (**Sesuaikan Jatah**) / `DELETE` saat sesi masih `OPEN`. |
| `id_daily_sessions`    | `BIGINT UNSIGNED NOT NULL` _(FK -> `daily_sessions.id_daily_sessions`)_ | Sesi hari tempat pengambilan jatah ini tercatat.                                                           |
| `id_users`             | `BIGINT UNSIGNED NOT NULL` _(FK -> `users.id_users`)_                   | Pemilik data; wajib dicek bersama `:id` pada endpoint edit/hapus untuk mencegah akses lintas user.         |
| `amount`               | `BIGINT NOT NULL`                                                       | Nominal jatah hari ini (`> 0`).                                                                            |
| `note`                 | `VARCHAR(255) NOT NULL DEFAULT ''`                                      | Catatan opsional pengambilan/penyesuaian jatah (misal _"Jatah harian"_).                                   |
| `occurred_at`          | `DATETIME(3) NOT NULL`                                                  | Jam pengambilan jatah terjadi (UTC, ditampilkan ke user misal `10:30 WIB`).                                |
| `created_at`           | `DATETIME(3) NOT NULL`                                                  | Waktu baris record dibuat (UTC).                                                                           |
| `updated_at`           | `DATETIME(3) NOT NULL`                                                  | Waktu terakhir baris ini diedit selama sesi masih `OPEN` (UTC).                                            |

- **Index**: `(id_daily_sessions, occurred_at ASC)` — mengurutkan timeline pengambilan jatah secara kronologis di halaman Beranda dan Detail Riwayat.

---

### 3.6 `daily_transactions`

Catatan transaksi **Pengeluaran** dan **Nabung Manual** yang memotong sisa jatah harian.

| Kolom                   | Tipe & Constraint                                                       | Kegunaan                                                                                                                                                                   |
| ----------------------- | ----------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `id_daily_transactions` | `BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`                            | Primary key transaksi harian; dipakai sebagai `:id` di endpoint `PUT/DELETE` saat sesi masih `OPEN`.                                                                       |
| `id_daily_sessions`     | `BIGINT UNSIGNED NOT NULL` _(FK -> `daily_sessions.id_daily_sessions`)_ | Sesi hari tempat transaksi ini dicatat.                                                                                                                                    |
| `id_users`              | `BIGINT UNSIGNED NOT NULL` _(FK -> `users.id_users`)_                   | Pemilik data; wajib dicek bersama `:id` untuk isolasi multi-user.                                                                                                          |
| `type`                  | `ENUM('EXPENSE', 'MANUAL_SAVING') NOT NULL`                             | Tipe transaksi: `EXPENSE` (makan/jajan, hanya mengurangi Sisa Jatah) atau `MANUAL_SAVING` (nabung dari jatah, mengurangi Sisa Jatah sekaligus langsung menambah Tabungan). |
| `amount`                | `BIGINT NOT NULL`                                                       | Nominal transaksi dalam Rupiah bulat (`> 0`).                                                                                                                              |
| `note`                  | `VARCHAR(255) NOT NULL DEFAULT ''`                                      | Keterangan transaksi (contoh: _"Makan siang"_, _"Nabung receh"_).                                                                                                          |
| `occurred_at`           | `DATETIME(3) NOT NULL`                                                  | Jam transaksi terjadi (UTC, untuk kronologi timeline harian).                                                                                                              |
| `created_at`            | `DATETIME(3) NOT NULL`                                                  | Waktu baris record dibuat (UTC).                                                                                                                                           |
| `updated_at`            | `DATETIME(3) NOT NULL`                                                  | Waktu terakhir nominal/catatan transaksi ini diedit selama sesi `OPEN` (UTC).                                                                                              |

- **Index**: `(id_daily_sessions, occurred_at ASC)` — mengurutkan daftar transaksi harian secara kronologis.

---

### 3.7 `savings_ledger`

Buku besar seluruh pergerakan **Tabungan** yang terpisah 100% dari Saldo Utama, mencatat asal dana masuk dari Nabung Manual maupun Sisa Jatah Otomatis.

| Kolom                   | Tipe & Constraint                                                                                 | Kegunaan                                                                                                                                                                                                                                              |
| ----------------------- | ------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `id_savings_ledger`     | `BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY`                                                      | Primary key catatan buku besar tabungan.                                                                                                                                                                                                              |
| `id_users`              | `BIGINT UNSIGNED NOT NULL` _(FK -> `users.id_users`)_                                             | Pemilik catatan tabungan.                                                                                                                                                                                                                             |
| `id_daily_sessions`     | `BIGINT UNSIGNED NOT NULL` _(FK -> `daily_sessions.id_daily_sessions`)_                           | Sesi hari asal dana tabungan ini berasal.                                                                                                                                                                                                             |
| `id_daily_transactions` | `BIGINT UNSIGNED NULL` _(FK -> `daily_transactions.id_daily_transactions`, `ON DELETE SET NULL`)_ | Referensi ke transaksi `MANUAL_SAVING` terkait (`NULL` jika berasal dari `AUTO_SWEEP` atau jika transaksi sumbernya dihapus saat sesi masih `OPEN`).                                                                                                  |
| `source`                | `ENUM('MANUAL_SAVING', 'AUTO_SWEEP', 'SAVING_EDIT_ADJUSTMENT') NOT NULL`                          | Sumber pergerakan Tabungan: `MANUAL_SAVING` (nabung manual dari jatah), `AUTO_SWEEP` (sisa jatah otomatis saat Selesai / `00:00`), `SAVING_EDIT_ADJUSTMENT` (penyesuaian otomatis jika transaksi Nabung Manual pada sesi `OPEN` diedit atau dihapus). |
| `amount`                | `BIGINT NOT NULL`                                                                                 | Nominal perubahan Tabungan (positif saat dana masuk; hanya bisa negatif melalui `SAVING_EDIT_ADJUSTMENT` saat Nabung Manual hari berjalan dikurangi/dihapus).                                                                                         |
| `balance_after`         | `BIGINT NOT NULL`                                                                                 | Snapshot nilai `savings_balance` tepat setelah catatan ini disimpan, untuk audit riwayat Tabungan.                                                                                                                                                    |
| `note`                  | `VARCHAR(255) NOT NULL DEFAULT ''`                                                                | Keterangan sumber tabungan (misal _"Sisa jatah otomatis 25 Des 2026"_).                                                                                                                                                                               |
| `occurred_at`           | `DATETIME(3) NOT NULL`                                                                            | Waktu kejadian (UTC; untuk `AUTO_SWEEP` mengikuti `closed_at`, misal tepat `00:00:00`).                                                                                                                                                               |
| `created_at`            | `DATETIME(3) NOT NULL`                                                                            | Waktu baris record disimpan ke database (UTC).                                                                                                                                                                                                        |

- **Index**: `(id_users, occurred_at DESC)` — mempercepat query riwayat dana masuk Tabungan terbaru.

---

## 4. State Machine Sesi Harian

```mermaid
stateDiagram-v2
    [*] --> OPEN : Ambil Jatah pertama pada tanggal hari ini
    OPEN --> OPEN : Tambah jatah / Catat transaksi / Edit & Hapus item
    OPEN --> CLOSED_MANUAL : Klik "Selesai Hari Ini" (sweep sisa ke Tabungan)
    OPEN --> CLOSED_AUTO : Melewati 00:00 zona waktu sesi (sweep sisa ke Tabungan)
    CLOSED_MANUAL --> [*] : Terkunci total sampai hari berikutnya
    CLOSED_AUTO --> [*] : Terkunci total sampai hari berikutnya
```

---

## 5. Rumus Invariant & Aturan Mutasi (`sql.Tx`)

Semua operasi di bawah dijalankan di dalam `sql.Tx` dengan mengunci baris `wallets` (`SELECT ... FOR UPDATE`) dan baris `daily_sessions` terkait:

1. **Sisa Jatah Harian**:
   $$\text{remaining\_allowance} = \text{total\_allowance} - \text{total\_expense} - \text{total\_manual\_saving}$$
   Nilai `remaining_allowance` **wajib $\ge 0$** di setiap akhir transaksi.

2. **Adjust Saldo Utama (`TOPUP` / `DEDUCT`)**:
   - `TOPUP`: `main_balance += amount`
   - `DEDUCT`: tolak jika `main_balance < amount`; jika cukup, `main_balance -= amount`.

3. **Ambil Jatah Harian (1x per Hari)**:
   - Tolak jika sesi tanggal hari ini sudah berstatus `CLOSED_MANUAL` atau `CLOSED_AUTO` _(kunci disiplin: `409 SESSION_ALREADY_CLOSED`)_.
   - Tolak jika untuk tanggal hari ini sudah ada entri jatah (`OPEN` dengan jatah sudah diambil) _(arahkan ke **Sesuaikan Jatah** `PUT`, status `409 ALLOWANCE_ALREADY_TAKEN`)_.
   - Tolak jika `main_balance < amount`.
   - Kurangi `wallets.main_balance -= amount`, buat `daily_sessions` berstatus `OPEN` dengan `total_allowance = amount`, sisipkan baris `allowance_entries` dan `wallet_mutations(ALLOWANCE_OUT)`.

4. **Catat Transaksi (`EXPENSE` / `MANUAL_SAVING`)**:
   - Tolak jika belum ada sesi `OPEN` atau sesi sudah ditutup.
   - Tolak jika `amount > remaining_allowance` _(berikan sinyal ke frontend untuk menawarkan shortcut **Sesuaikan Jatah**)_.
   - Jika `EXPENSE`: tambah `total_expense += amount`.
   - Jika `MANUAL_SAVING`: tambah `total_manual_saving += amount`, tambah `wallets.savings_balance += amount`, dan sisipkan `savings_ledger(MANUAL_SAVING)`.

5. **Sesuaikan Jatah & Edit/Hapus Item (Hanya Saat `status = 'OPEN'`)**:
   - **Edit/Hapus `daily_transactions`** (`delta = new_amount - old_amount`; untuk hapus `new_amount = 0`):
     - Jika `delta > remaining_allowance`, tolak (anti-minus).
     - Jika tipe `EXPENSE`: `total_expense += delta`.
     - Jika tipe `MANUAL_SAVING`: `total_manual_saving += delta`, `wallets.savings_balance += delta`, dan catat selisihnya di `savings_ledger(SAVING_EDIT_ADJUSTMENT)`.
   - **Sesuaikan / Hapus `allowance_entries`** (`delta = new_amount - old_amount`; untuk hapus `new_amount = 0`):
     - Cek `total_allowance + delta >= total_expense + total_manual_saving` (agar sisa jatah tidak minus).
     - Jika `delta > 0`, cek `main_balance >= delta`.
     - Perbarui `daily_sessions.total_allowance += delta`, `wallets.main_balance -= delta`, dan catat mutasi di `wallet_mutations`.

6. **Penutupan Hari (`CLOSED_MANUAL` / `CLOSED_AUTO`)**:
   - Hitung `remaining = remaining_allowance`.
   - Jika `remaining > 0`:
     - `wallets.savings_balance += remaining`
     - `daily_sessions.swept_to_savings = remaining`
     - Sisipkan `savings_ledger(AUTO_SWEEP)` dengan `occurred_at = closed_at`.
   - Set `daily_sessions.status` (`CLOSED_MANUAL` atau `CLOSED_AUTO`) dan `closed_at` (waktu klik saat manual, atau tepat `00:00:00` hari berikutnya saat auto-close).
