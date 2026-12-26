# API_CONTRACT — GoFinance

Kontrak resmi **Request & Response JSON** untuk seluruh endpoint **GoFinance** (`net/http` + `httprouter`). Menjadi acuan sinkron antara **Backend (Golang)** dan **Frontend (React + TypeScript)**.

Acuan terkait:
- [PRD.md](file:///D:/PROJECT/GoFinance/agents/PRD.md)
- [ARCHITECTURE.md](file:///D:/PROJECT/GoFinance/agents/ARCHITECTURE.md)
- [DATA_MODEL.md](file:///D:/PROJECT/GoFinance/agents/DATA_MODEL.md)

---

## 1. Konvensi Umum

- **Base URL (Lokal)**: `http://localhost:8080/api/v1`
- **Header Standar Request**:
  - `Content-Type: application/json` *(untuk `POST` / `PUT`)*
  - `Authorization: Bearer <jwt_token>` *(wajib untuk seluruh endpoint selain `/api/v1/health` dan `/api/v1/auth/*`)*
  - `X-Timezone: Asia/Jakarta` *(dikirim otomatis oleh frontend; backend fallback ke `Asia/Jakarta` jika kosong/invalid)*
- **Format Nilai**:
  - **Nominal uang (`IDR`)**: bilangan bulat integer (`1000000`, `20000`, `5000`), bukan string atau float.
  - **Timestamp**: UTC ISO-8601 / RFC3339 (`"2026-12-25T03:30:00Z"`). Frontend memformatnya ke zona waktu lokal pengguna (`"10:30 WIB"`).
  - **Tanggal sesi**: `"YYYY-MM-DD"` (`"2026-12-25"`).

### Format Envelope Response (4 Field Standar)
Seluruh response API (sukses maupun error) **selalu** mengembalikan tepat 4 key tingkat atas:
- `code`: HTTP status code integer (`200`, `201`, `400`, `401`, `404`, `409`, `422`, `500`)
- `status`: `"OK"` (untuk `2xx`) atau `"error"` (untuk `4xx` / `5xx`)
- `message`: pesan ringkas yang jelas untuk pengguna atau developer
- `data`: `object` (payload data saat sukses, atau info error terstruktur saat butuh detail seperti validasi field / sisa jatah) atau `null` (saat error tidak membutuhkan detail tambahan)

**Contoh Sukses (`200` / `201`)**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Berhasil mengambil data.",
  "data": {}
}
```

**Contoh Error Sederhana (`401` / `404` / `409`)**:
```json
{
  "code": 404,
  "status": "error",
  "message": "Data transaksi tidak ditemukan.",
  "data": null
}
```

**Contoh Error dengan Detail (`422`)**:
```json
{
  "code": 422,
  "status": "error",
  "message": "Sisa jatah hari ini tidak cukup.",
  "data": {
    "error_code": "INSUFFICIENT_ALLOWANCE",
    "details": {}
  }
}
```

### Daftar Kode Error Bisnis (`data.error_code`)

| HTTP `code` | `error_code` | `data` | Kapan Terjadi |
|---|---|---|---|
| `400` | `INVALID_JSON` | `null` | Body JSON rusak / format tanggal `:date` atau `:id` tidak valid |
| `401` | `UNAUTHORIZED` | `null` | Token JWT tidak ada, rusak, atau sudah kedaluwarsa |
| `401` | `INVALID_CREDENTIALS` | `null` | Email atau password salah saat login |
| `404` | `NOT_FOUND` | `null` | Item `:id` atau riwayat `:date` tidak ada / bukan milik user login |
| `409` | `EMAIL_ALREADY_EXISTS` | `null` | Email sudah terdaftar saat register atau saat edit profil |
| `409` | `NO_ACTIVE_SESSION` | `null` | Mencatat transaksi atau menutup hari sebelum mengambil jatah hari ini |
| `409` | `ALLOWANCE_ALREADY_TAKEN` | `null` | Mencoba mengambil jatah lagi via `POST` saat jatah hari ini sudah diambil (gunakan `PUT` untuk **Sesuaikan Jatah**) |
| `409` | `SESSION_ALREADY_CLOSED` | `null` | Mencoba ambil jatah, sesuaikan jatah, catat, edit, atau hapus pada hari yang sudah selesai (`CLOSED_MANUAL` / `CLOSED_AUTO`) |
| `413` | `FILE_TOO_LARGE` | `{ error_code, details }` | Ukuran file foto profil melebihi batas maksimal (`2 MB`) |
| `422` | `VALIDATION_ERROR` | `{ error_code, details }` | Input gagal validasi (`validator/v10`), rincian per field ada di `details` |
| `422` | `INVALID_CURRENT_PASSWORD` | `{ error_code, details }` | Password lama tidak cocok saat mengganti password di profil |
| `422` | `INVALID_FILE_TYPE` | `{ error_code, details }` | Format file unggahan bukan gambar yang diizinkan (`image/jpeg`, `image/png`, `image/webp`) |
| `422` | `INSUFFICIENT_MAIN_BALANCE` | `{ error_code, details }` | Nominal ambil jatah atau kurangi saldo melebihi `main_balance` |
| `422` | `INSUFFICIENT_ALLOWANCE` | `{ error_code, details }` | Nominal transaksi (atau kenaikan edit) melebihi `remaining_allowance` |
| `422` | `ALLOWANCE_BELOW_SPENT` | `{ error_code, details }` | Edit turun / hapus jatah membuat total jatah lebih kecil dari total transaksi yang sudah tercatat |

---

## 2. Publik & Autentikasi

### `GET /api/v1/health` *(Publik)*
Mengecek status server Go dan koneksi database MySQL.

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Server GoFinance sehat.",
  "data": {
    "database": "connected",
    "server_time_utc": "2026-12-25T05:30:00Z"
  }
}
```

---

### `POST /api/v1/auth/register` *(Publik)*
Mendaftarkan akun baru sekaligus menginisialisasi dompet awal (`main_balance = 0`, `savings_balance = 0`) di backend, lalu frontend mengarahkan ke `/login`.

**Request Body**:
```json
{
  "name": "Budi Santoso",
  "email": "budi@example.com",
  "password": "password123"
}
```

**Response `201 Created`**:
```json
{
  "code": 201,
  "status": "OK",
  "message": "Pendaftaran berhasil. Silakan login.",
  "data": {
    "user": {
      "id_users": 1,
      "name": "Budi Santoso",
      "email": "budi@example.com",
      "avatar_url": null,
      "timezone": "Asia/Jakarta",
      "created_at": "2026-12-25T03:00:00Z"
    }
  }
}
```

**Error `422` (`VALIDATION_ERROR`)**:
```json
{
  "code": 422,
  "status": "error",
  "message": "Data pendaftaran belum valid.",
  "data": {
    "error_code": "VALIDATION_ERROR",
    "details": {
      "email": "format email tidak valid",
      "password": "minimal 6 karakter"
    }
  }
}
```

**Error `409` (Email Duplikat)**:
```json
{
  "code": 409,
  "status": "error",
  "message": "Email sudah terdaftar.",
  "data": null
}
```

---

### `POST /api/v1/auth/login` *(Publik)*
Memverifikasi kredensial dan menerbitkan token JWT `HS256`.

**Request Body**:
```json
{
  "email": "budi@example.com",
  "password": "password123"
}
```

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Login berhasil.",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer",
    "expires_at": "2027-01-01T03:05:00Z",
    "user": {
      "id_users": 1,
      "name": "Budi Santoso",
      "email": "budi@example.com",
      "avatar_url": null,
      "timezone": "Asia/Jakarta"
    }
  }
}
```

**Error `401` (Kredensial Salah)**:
```json
{
  "code": 401,
  "status": "error",
  "message": "Email atau password salah.",
  "data": null
}
```

---

## 3. Dashboard, Saldo Utama & Tabungan *(JWT Wajib)*

### `GET /api/v1/dashboard`
Menjalankan *catch-up auto-close* jika ada sesi hari sebelumnya yang melewati `00:00`, lalu mengembalikan posisi `Saldo Utama`, `Tabungan`, dan sesi hari ini.

**Response `200 OK`** *(saat sesi hari ini `OPEN`)*:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Berhasil memuat dashboard.",
  "data": {
    "active_timezone": "Asia/Jakarta",
    "today_date": "2026-12-25",
    "server_time_utc": "2026-12-25T05:30:00Z",
    "wallet": {
      "main_balance": 980000,
      "savings_balance": 5000
    },
    "last_auto_closed": null,
    "today_session": {
      "id_daily_sessions": 12,
      "session_date": "2026-12-25",
      "timezone": "Asia/Jakarta",
      "status": "OPEN",
      "total_allowance": 20000,
      "total_expense": 10000,
      "total_manual_saving": 5000,
      "remaining_allowance": 5000,
      "swept_to_savings": 0,
      "closed_at": null,
      "allowance_entries": [
        {
          "id_allowance_entries": 18,
          "amount": 20000,
          "note": "Jatah harian",
          "occurred_at": "2026-12-25T03:30:00Z"
        }
      ],
      "transactions": [
        {
          "id_daily_transactions": 41,
          "type": "EXPENSE",
          "amount": 10000,
          "note": "Makan siang",
          "occurred_at": "2026-12-25T05:00:00Z"
        },
        {
          "id_daily_transactions": 42,
          "type": "MANUAL_SAVING",
          "amount": 5000,
          "note": "Nabung siang",
          "occurred_at": "2026-12-25T05:10:00Z"
        }
      ]
    }
  }
}
```
> Catatan: jika user **belum ambil jatah hari ini**, `today_session` bernilai `null`. Jika baru saja terjadi *catch-up auto-close* dari hari kemarin, `last_auto_closed` terisi ringkasan tanggal yang baru ditutup (`session_date`, `swept_to_savings`, `closed_at`) agar UI bisa menampilkan notifikasi singkat.

---

### `POST /api/v1/wallet/adjust`
Menambah (`TOPUP`) atau mengurangi (`DEDUCT`) **Saldo Utama** secara manual.

**Request Body**:
```json
{
  "type": "TOPUP",
  "amount": 1000000,
  "note": "Saldo awal gajian"
}
```

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Saldo utama berhasil diperbarui.",
  "data": {
    "main_balance": 1000000,
    "mutation": {
      "id_wallet_mutations": 10,
      "type": "TOPUP",
      "amount": 1000000,
      "balance_after": 1000000,
      "note": "Saldo awal gajian",
      "occurred_at": "2026-12-25T03:00:00Z"
    }
  }
}
```
*(Kemungkinan error: `422 INSUFFICIENT_MAIN_BALANCE`, `422 VALIDATION_ERROR`)*

---

### `GET /api/v1/wallet/mutations`
Mengambil riwayat mutasi **Saldo Utama** milik user login (terbaru di atas).

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Berhasil memuat riwayat mutasi saldo.",
  "data": {
    "main_balance": 980000,
    "items": [
      {
        "id_wallet_mutations": 11,
        "id_daily_sessions": 12,
        "type": "ALLOWANCE_OUT",
        "amount": 20000,
        "balance_after": 980000,
        "note": "Jatah harian",
        "occurred_at": "2026-12-25T03:30:00Z"
      },
      {
        "id_wallet_mutations": 10,
        "id_daily_sessions": null,
        "type": "TOPUP",
        "amount": 1000000,
        "balance_after": 1000000,
        "note": "Saldo awal gajian",
        "occurred_at": "2026-12-25T03:00:00Z"
      }
    ]
  }
}
```

---

### `GET /api/v1/savings/ledger`
Mengambil log seluruh dana masuk **Tabungan** (terpisah dari Saldo Utama).

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Berhasil memuat buku besar tabungan.",
  "data": {
    "savings_balance": 10000,
    "items": [
      {
        "id_savings_ledger": 22,
        "id_daily_sessions": 12,
        "id_daily_transactions": null,
        "source": "AUTO_SWEEP",
        "amount": 5000,
        "balance_after": 10000,
        "note": "Sisa jatah otomatis (Selesai manual)",
        "occurred_at": "2026-12-25T14:30:00Z"
      },
      {
        "id_savings_ledger": 21,
        "id_daily_sessions": 12,
        "id_daily_transactions": 42,
        "source": "MANUAL_SAVING",
        "amount": 5000,
        "balance_after": 5000,
        "note": "Nabung siang",
        "occurred_at": "2026-12-25T05:10:00Z"
      }
    ]
  }
}
```

---

## 4. Jatah & Transaksi Hari Ini *(JWT Wajib)*

### `POST /api/v1/sessions/today/allowance`
Mengambil jatah harian **1 kali** untuk membuka sesi hari dengan status `OPEN`. Jika jatah hari ini sudah diambil, endpoint ini menolak permintaan dan perubahan nominal harus menggunakan `PUT /api/v1/sessions/today/allowance/:id` (**Sesuaikan Jatah**).

**Request Body**:
```json
{
  "amount": 20000,
  "note": "Jatah harian"
}
```

**Response `201 Created`**:
```json
{
  "code": 201,
  "status": "OK",
  "message": "Jatah harian berhasil diambil.",
  "data": {
    "main_balance": 980000,
    "entry": {
      "id_allowance_entries": 18,
      "amount": 20000,
      "note": "Jatah harian",
      "occurred_at": "2026-12-25T03:30:00Z"
    },
    "session": {
      "id_daily_sessions": 12,
      "session_date": "2026-12-25",
      "status": "OPEN",
      "total_allowance": 20000,
      "total_expense": 0,
      "total_manual_saving": 0,
      "remaining_allowance": 20000
    }
  }
}
```
*(Kemungkinan error: `409 ALLOWANCE_ALREADY_TAKEN`, `409 SESSION_ALREADY_CLOSED`, `422 INSUFFICIENT_MAIN_BALANCE`)*

---

### `PUT /api/v1/sessions/today/allowance/:id`
Menyesuaikan nominal atau catatan jatah hari ini (**Sesuaikan Jatah**) saat sesi masih `OPEN`.

**Request Body**:
```json
{
  "amount": 25000,
  "note": "Jatah harian + ongkos"
}
```

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Pengambilan jatah berhasil diperbarui.",
  "data": {
    "main_balance": 975000,
    "entry": {
      "id_allowance_entries": 18,
      "amount": 25000,
      "note": "Jatah harian + ongkos",
      "occurred_at": "2026-12-25T03:30:00Z"
    },
    "session": {
      "id_daily_sessions": 12,
      "session_date": "2026-12-25",
      "status": "OPEN",
      "total_allowance": 25000,
      "total_expense": 10000,
      "total_manual_saving": 5000,
      "remaining_allowance": 10000
    }
  }
}
```
*(Kemungkinan error: `404 NOT_FOUND`, `409 SESSION_ALREADY_CLOSED`, `422 ALLOWANCE_BELOW_SPENT`, `422 INSUFFICIENT_MAIN_BALANCE`)*

---

### `DELETE /api/v1/sessions/today/allowance/:id`
Menghapus item pengambilan jatah saat sesi `OPEN` dan mengembalikan nominal ke `Saldo Utama`.

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Pengambilan jatah berhasil dihapus.",
  "data": {
    "deleted_id": 18,
    "main_balance": 1000000,
    "session": {
      "id_daily_sessions": 12,
      "session_date": "2026-12-25",
      "status": "OPEN",
      "total_allowance": 0,
      "total_expense": 0,
      "total_manual_saving": 0,
      "remaining_allowance": 0
    }
  }
}
```
*(Kemungkinan error: `404 NOT_FOUND`, `409 SESSION_ALREADY_CLOSED`, `422 ALLOWANCE_BELOW_SPENT`)*

---

### `POST /api/v1/sessions/today/transactions`
Mencatat transaksi **Pengeluaran (`EXPENSE`)** atau **Nabung Manual (`MANUAL_SAVING`)** di dalam sesi aktif.

**Request Body**:
```json
{
  "type": "EXPENSE",
  "amount": 10000,
  "note": "Makan siang"
}
```

**Response `201 Created`**:
```json
{
  "code": 201,
  "status": "OK",
  "message": "Transaksi berhasil dicatat.",
  "data": {
    "savings_balance": 0,
    "transaction": {
      "id_daily_transactions": 41,
      "type": "EXPENSE",
      "amount": 10000,
      "note": "Makan siang",
      "occurred_at": "2026-12-25T05:00:00Z"
    },
    "session": {
      "id_daily_sessions": 12,
      "session_date": "2026-12-25",
      "status": "OPEN",
      "total_allowance": 20000,
      "total_expense": 10000,
      "total_manual_saving": 0,
      "remaining_allowance": 10000
    }
  }
}
```

**Error `422` (`INSUFFICIENT_ALLOWANCE` — Pemicu Shortcut Sesuaikan Jatah)**:
```json
{
  "code": 422,
  "status": "error",
  "message": "Sisa jatah hari ini tidak cukup. Sesuaikan jatah terlebih dahulu.",
  "data": {
    "error_code": "INSUFFICIENT_ALLOWANCE",
    "details": {
      "remaining_allowance": 5000,
      "requested_amount": 8000,
      "shortfall": 3000
    }
  }
}
```
*(Kemungkinan error lain: `409 NO_ACTIVE_SESSION`, `409 SESSION_ALREADY_CLOSED`, `422 VALIDATION_ERROR`)*

---

### `PUT /api/v1/sessions/today/transactions/:id`
Mengedit nominal atau catatan transaksi saat sesi masih `OPEN` *(contoh: ubah `9000` menjadi `10000`)*.

**Request Body**:
```json
{
  "amount": 10000,
  "note": "Makan siang (koreksi)"
}
```

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Transaksi berhasil diperbarui.",
  "data": {
    "savings_balance": 5000,
    "transaction": {
      "id_daily_transactions": 41,
      "type": "EXPENSE",
      "amount": 10000,
      "note": "Makan siang (koreksi)",
      "occurred_at": "2026-12-25T05:00:00Z"
    },
    "session": {
      "id_daily_sessions": 12,
      "session_date": "2026-12-25",
      "status": "OPEN",
      "total_allowance": 20000,
      "total_expense": 10000,
      "total_manual_saving": 5000,
      "remaining_allowance": 5000
    }
  }
}
```
*(Kemungkinan error: `404 NOT_FOUND`, `409 SESSION_ALREADY_CLOSED`, `422 INSUFFICIENT_ALLOWANCE`)*

---

### `DELETE /api/v1/sessions/today/transactions/:id`
Menghapus transaksi saat sesi masih `OPEN` dan menyinkronkan kembali `remaining_allowance` (serta `savings_balance` jika tipenya `MANUAL_SAVING`).

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Transaksi berhasil dihapus.",
  "data": {
    "deleted_id": 42,
    "savings_balance": 0,
    "session": {
      "id_daily_sessions": 12,
      "session_date": "2026-12-25",
      "status": "OPEN",
      "total_allowance": 20000,
      "total_expense": 10000,
      "total_manual_saving": 0,
      "remaining_allowance": 10000
    }
  }
}
```
*(Kemungkinan error: `404 NOT_FOUND`, `409 SESSION_ALREADY_CLOSED`)*

---

### `POST /api/v1/sessions/today/close`
Menutup sesi hari ini secara manual (**Selesai Hari Ini**), menyapu seluruh sisa jatah ke Tabungan, dan mengunci sesi.

**Request Body**: *(Kosong / `{}`)*

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Sesi hari ini selesai. Sisa jatah dipindahkan ke tabungan.",
  "data": {
    "savings_balance": 10000,
    "session": {
      "id_daily_sessions": 12,
      "session_date": "2026-12-25",
      "timezone": "Asia/Jakarta",
      "status": "CLOSED_MANUAL",
      "total_allowance": 20000,
      "total_expense": 10000,
      "total_manual_saving": 5000,
      "remaining_allowance": 0,
      "swept_to_savings": 5000,
      "closed_at": "2026-12-25T14:30:00Z"
    }
  }
}
```
*(Kemungkinan error: `409 NO_ACTIVE_SESSION`, `409 SESSION_ALREADY_CLOSED`)*

---

## 5. Riwayat Harian *(JWT Wajib)*

### `GET /api/v1/history`
Menampilkan daftar ringkas rekap harian per tanggal untuk halaman `/riwayat`.

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Berhasil memuat riwayat harian.",
  "data": {
    "items": [
      {
        "id_daily_sessions": 12,
        "session_date": "2026-12-25",
        "timezone": "Asia/Jakarta",
        "status": "CLOSED_MANUAL",
        "total_allowance": 20000,
        "total_expense": 10000,
        "total_manual_saving": 5000,
        "swept_to_savings": 5000,
        "total_saved_today": 10000,
        "closed_at": "2026-12-25T14:30:00Z"
      }
    ]
  }
}
```

---

### `GET /api/v1/history/:date`
Menampilkan rincian lengkap satu tanggal (`YYYY-MM-DD`, contoh: `/api/v1/history/2026-12-25`) untuk halaman detail `/riwayat/:date`.

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Berhasil memuat detail riwayat harian.",
  "data": {
    "session": {
      "id_daily_sessions": 12,
      "session_date": "2026-12-25",
      "timezone": "Asia/Jakarta",
      "status": "CLOSED_MANUAL",
      "total_allowance": 20000,
      "total_expense": 10000,
      "total_manual_saving": 5000,
      "remaining_allowance": 0,
      "swept_to_savings": 5000,
      "total_saved_today": 10000,
      "closed_at": "2026-12-25T14:30:00Z"
    },
    "allowance_entries": [
      {
        "id_allowance_entries": 18,
        "amount": 20000,
        "note": "Jatah harian",
        "occurred_at": "2026-12-25T03:30:00Z"
      }
    ],
    "transactions": [
      {
        "id_daily_transactions": 41,
        "type": "EXPENSE",
        "amount": 10000,
        "note": "Makan siang",
        "occurred_at": "2026-12-25T05:00:00Z"
      },
      {
        "id_daily_transactions": 42,
        "type": "MANUAL_SAVING",
        "amount": 5000,
        "note": "Nabung siang",
        "occurred_at": "2026-12-25T05:10:00Z"
      }
    ],
    "savings_ledger": [
      {
        "id_savings_ledger": 21,
        "source": "MANUAL_SAVING",
        "amount": 5000,
        "balance_after": 5000,
        "note": "Nabung siang",
        "occurred_at": "2026-12-25T05:10:00Z"
      },
      {
        "id_savings_ledger": 22,
        "source": "AUTO_SWEEP",
        "amount": 5000,
        "balance_after": 10000,
        "note": "Sisa jatah otomatis (Selesai manual)",
        "occurred_at": "2026-12-25T14:30:00Z"
      }
    ]
  }
}
```
*(Kemungkinan error: `400 INVALID_DATE_FORMAT`, `404 NOT_FOUND`)*

---

## 6. Profil Pengguna *(JWT Wajib)*

### `GET /api/v1/profile`
Mengambil detail profil pengguna yang sedang login.

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Berhasil memuat profil pengguna.",
  "data": {
    "id_users": 1,
    "name": "Budi Santoso",
    "email": "budi@example.com",
    "avatar_url": "/uploads/avatars/u1_1735123456.webp",
    "timezone": "Asia/Jakarta",
    "created_at": "2026-12-25T03:00:00Z",
    "updated_at": "2026-12-26T06:20:00Z"
  }
}
```

---

### `PUT /api/v1/profile`
Memperbarui nama dan alamat email pengguna.

**Request Body**:
```json
{
  "name": "Budi Santoso Pratama",
  "email": "budi.baru@example.com"
}
```

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Profil berhasil diperbarui.",
  "data": {
    "id_users": 1,
    "name": "Budi Santoso Pratama",
    "email": "budi.baru@example.com",
    "avatar_url": "/uploads/avatars/u1_1735123456.webp",
    "timezone": "Asia/Jakarta",
    "created_at": "2026-12-25T03:00:00Z",
    "updated_at": "2026-12-26T06:25:00Z"
  }
}
```
*(Kemungkinan error: `409 EMAIL_ALREADY_EXISTS`, `422 VALIDATION_ERROR`)*

---

### `PUT /api/v1/profile/password`
Mengganti password akun dengan wajib memverifikasi password lama (`bcrypt`).

**Request Body**:
```json
{
  "current_password": "password123",
  "new_password": "passwordBaru456"
}
```

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Password berhasil diperbarui.",
  "data": null
}
```
*(Kemungkinan error: `422 INVALID_CURRENT_PASSWORD`, `422 VALIDATION_ERROR`)*

---

### `POST /api/v1/profile/avatar`
Mengunggah atau mengganti foto profil pengguna (`multipart/form-data`, field `avatar`, format `JPEG`/`PNG`/`WebP`, maksimal `2 MB`). Foto lama otomatis dihapus dari penyimpanan lokal.

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Foto profil berhasil diperbarui.",
  "data": {
    "avatar_url": "/uploads/avatars/u1_1735123456.webp"
  }
}
```
*(Kemungkinan error: `400 INVALID_JSON`, `413 FILE_TOO_LARGE`, `422 INVALID_FILE_TYPE`)*

---

### `DELETE /api/v1/profile/avatar`
Menghapus foto profil pengguna sehingga kembali menampilkan avatar inisial.

**Response `200 OK`**:
```json
{
  "code": 200,
  "status": "OK",
  "message": "Foto profil berhasil dihapus.",
  "data": {
    "avatar_url": null
  }
}
```

---

### `GET /uploads/avatars/:filename` *(Statis)*
Menyajikan file gambar foto profil yang tersimpan di direktori lokal `backend/uploads/avatars/`.
