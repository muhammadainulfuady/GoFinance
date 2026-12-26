# DEPLOYMENT — GoFinance (`karyaku.art`)

Panduan deploy **GoFinance** secara aman, terstruktur, dan mudah dipahami untuk arsitektur:
- **Database**: **TiDB Cloud Serverless** (Gratis 5 GB, MySQL-compatible + wajib TLS)
- **Backend**: **Railway** (Root Directory `backend/`, Docker Multi-Stage -> **1 file binary Go `/app/gofinance`** + Persistent Volume avatar)
- **Frontend**: **Vercel** (Root Directory `frontend/`, React + Vite SPA)
- **Domain**: **`karyaku.art`** (DNS di Hostinger hPanel)

---

## Cerita & Pilihan Arsitektur

> - **Backend**: Railway memanggil folder `backend/` dengan Docker yang mem-build Go menjadi **1 file binary** (`/app/gofinance`), karena 1 project Railway bisa menampung beberapa service sekaligus.
> - **Frontend**: Vercel (`https://gofinance.karyaku.art`).
> - **Database**: TiDB Cloud Serverless gratis 5 GB (`DB_DSN` dengan TLS).

---

## 1. Peta Subdomain & Alur Koneksi

```text
Browser Pengguna
   │
   ├── https://gofinance.karyaku.art       ──► Vercel (React SPA + vercel.json)
   │
   └── https://api-gofinance.karyaku.art   ──► Railway (Docker 1 binary Go + Volume /app/uploads)
                                                  │
                                                  ▼ (TLS encrypted)
                                           TiDB Cloud Serverless (MySQL 5 GB Free)
```

> **Kenapa `api-gofinance.karyaku.art` dan bukan `api.gofinance.karyaku.art`?**
> Subdomain 1 tingkat (`*.karyaku.art`) otomatis didukung sertifikat SSL gratis standar di Railway, Vercel, dan Cloudflare tanpa perlu konfigurasi wildcard multi-level.

---

## 2. File Persiapan Deploy yang Sudah Disiapkan di Repo

Semua persiapan kode sudah siap pakai dan teruji:
- [x] **[backend/Dockerfile](file:///D:/PROJECT/GoFinance/backend/Dockerfile)** & **[backend/.dockerignore](file:///D:/PROJECT/GoFinance/backend/.dockerignore)**:
  - **Stage 1 (`builder`)**: compile Go dengan `CGO_ENABLED=0 GOOS=linux -trimpath -ldflags="-s -w"` menjadi **1 file binary statis `/app/gofinance`** (sudah menyertakan `migrations` via `//go:embed` dan `tzdata`).
  - **Stage 2 (`alpine:3.21`)**: image produksi sangat ramping (~20 MB) yang memasang `ca-certificates` (**wajib** agar koneksi `tls=true` ke TiDB Cloud tidak kena error `x509`).
- [x] **Auto-Migrate & Fallback `PORT`** ([config.go](file:///D:/PROJECT/GoFinance/backend/internal/config/config.go), [migrate.go](file:///D:/PROJECT/GoFinance/backend/internal/database/migrate.go), [main.go](file:///D:/PROJECT/GoFinance/backend/cmd/api/main.go)):
  - Membaca `APP_PORT` -> fallback ke `PORT` (disuntikkan otomatis oleh Railway) -> `8080`.
  - Saat `AUTO_MIGRATE=true` (default di Docker), binary `/app/gofinance` otomatis menjalankan migrasi tabel ke TiDB Cloud (`NoLock: true` agar 100% kompatibel dengan TiDB Serverless) sebelum membuka port HTTP.
  - `RateLimiter` membaca IP asli pengguna dari `X-Forwarded-For` di belakang proxy Railway.
- [x] **[frontend/vercel.json](file:///D:/PROJECT/GoFinance/frontend/vercel.json)**:
  - SPA rewrite `/(.*)` -> `/index.html` agar refresh di `/riwayat`, `/mutasi`, `/profil`, `/tentang` tidak 404, plus header keamanan (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`).

---

## 3. Panduan Eksekusi Langkah Demi Langkah

Ikuti urutan ini persis dari Langkah 1 ke Langkah 5 agar setiap komponen langsung terhubung mulus.

### Langkah 1 — Buat Database di TiDB Cloud Serverless (Gratis 5 GB)
1. Daftar / login ke **https://tidbcloud.com**.
2. Klik **Create Cluster** -> pilih **Serverless** (Free, 5 GB) -> pilih Region terdekat (misal **Singapore (`ap-southeast-1`)** agar latency dari Indonesia rendah).
3. Setelah cluster siap, klik **SQL Editor** (atau **Connect**), lalu buat database bernama `gofinance`:
   ```sql
   CREATE DATABASE IF NOT EXISTS gofinance;
   ```
4. Klik tombol **Connect** -> pilih bahasa **Go (go-sql-driver/mysql)** -> klik **Generate Password** lalu **simpan password-nya** (hanya muncul sekali!).
5. Catat parameter koneksi (`Host`, `Port` biasanya `4000`, `User`, `Password`), lalu susun menjadi 1 baris **`DB_DSN`**:
   ```text
   <USER>:<PASSWORD>@tcp(<HOST>:4000)/gofinance?parseTime=true&loc=UTC&tls=true
   ```
   > **Penting:** Wajib ada `parseTime=true&loc=UTC&tls=true`. Tanpa `tls=true`, TiDB Cloud akan menolak koneksi demi keamanan.

---

### Langkah 2 — Generate `JWT_SECRET` Produksi yang Kuat
Di mode produksi (`APP_ENV=production`), backend GoFinance **wajib** menolak secret di bawah 32 karakter. Jalankan perintah ini di PowerShell laptop kamu untuk membuat secret acak 64 karakter:

```powershell
node -e "console.log(require('crypto').randomBytes(32).toString('hex'))"
```

Simpan hasilnya di tempat aman (password manager / catatan sementara) — **jangan pernah ditulis ke kode atau GitHub**.

---

### Langkah 3 — Deploy Backend Go di Railway (`api-gofinance.karyaku.art`)
1. Login ke **https://railway.app** dengan akun GitHub.
2. Klik **New Project** -> **Deploy from GitHub repo** -> pilih `muhammadainulfuady/GoFinance`.
3. Sebelum/sesudah service terbuat, buka tab **Settings** pada service tersebut:
   - **Service Name**: ubah menjadi `gofinance-backend` (supaya rapi saat nanti menambah service lain di project yang sama).
   - **Root Directory**: isi **`backend`** *(penting agar Railway langsung mendeteksi `backend/Dockerfile`!)*.
   - **Healthcheck Path**: isi **`/api/v1/health`** (opsional, direkomendasikan agar Railway otomatis tahu kapan server sehat).
4. Buka tab **Variables**, tambahkan variabel berikut satu per satu:
   | Variable | Nilai |
   |---|---|
   | `APP_ENV` | `production` |
   | `AUTO_MIGRATE` | `true` |
   | `UPLOAD_DIR` | `/app/uploads/avatars` |
   | `DEFAULT_TIMEZONE` | `Asia/Jakarta` |
   | `JWT_TTL_HOURS` | `168` *(atau `24` bila ingin sesi login lebih singkat)* |
   | `JWT_SECRET` | *(paste hasil 64 karakter dari Langkah 2)* |
   | `DB_DSN` | *(paste string TiDB Cloud dari Langkah 1)* |
   | `CORS_ALLOWED_ORIGINS` | `https://gofinance.karyaku.art` |
   *(Tidak perlu isi `PORT` atau `APP_PORT` — Railway menyuntikkan `PORT` secara otomatis.)*
5. **Pasang Persistent Volume untuk Foto Profil (Penting!):**
   - Di halaman project Railway, klik kanan canvas (atau klik **+ New -> Volume**) -> hubungkan ke service `gofinance-backend`.
   - Set **Mount Path** = **`/app/uploads`**.
   - Dengan ini, foto profil yang diunggah user ke `/app/uploads/avatars` **tidak akan hilang** saat kamu melakukan redeploy!
6. Tunggu build Docker & deploy selesai (cek tab **Deploy Logs** — pastikan muncul `Database migrations are up to date` dan `GoFinance API listening`).
7. Buka tab **Settings -> Networking**:
   - Klik **Generate Domain** untuk uji cepat: buka `https://<domain-railway>/api/v1/health` dan pastikan keluar `{"code":200,"status":"OK",...,"database":"connected"}`.
   - Klik **+ Custom Domain** -> ketik **`api-gofinance.karyaku.art`** -> salin target **CNAME** yang diberikan Railway (misal `xxxx.up.railway.app`).

---

### Langkah 4 — Deploy Frontend React di Vercel (`gofinance.karyaku.art`)
1. Login ke **https://vercel.com** dengan akun GitHub.
2. Klik **Add New -> Project** -> Import `muhammadainulfuady/GoFinance`.
3. Atur konfigurasi build:
   - **Project Name**: `gofinance`
   - **Framework Preset**: `Vite`
   - **Root Directory**: klik **Edit** -> pilih **`frontend`**
   - **Build Command**: `npm run build`
   - **Output Directory**: `dist`
4. Buka bagian **Environment Variables**, tambahkan:
   | Name | Value |
   |---|---|
   | `VITE_API_BASE_URL` | `https://api-gofinance.karyaku.art/api/v1` |
5. Klik **Deploy** dan tunggu selesai (~30 detik).
6. Setelah sukses, buka tab **Settings -> Domains** -> ketik **`gofinance.karyaku.art`** -> klik **Add** -> salin target **CNAME** dari Vercel (biasanya `cname.vercel-dns.com` atau target khusus dari Vercel).

---

### Langkah 5 — Hubungkan DNS Subdomain di Hostinger (`karyaku.art`)
1. Login ke **hPanel Hostinger** -> menu **Domains** -> klik **Manage** pada **`karyaku.art`**.
2. Buka menu **DNS / Nameservers** -> tab **DNS Records**.
3. Tambahkan **2 record CNAME** baru:

| Type | Name | Target / Points to | TTL |
|---|---|---|---|
| `CNAME` | `gofinance` | *(target CNAME dari Vercel)* | `3600` (atau default) |
| `CNAME` | `api-gofinance` | *(target CNAME dari Railway)* | `3600` (atau default) |

4. Tunggu propagasi DNS (biasanya 5–15 menit). Kembali ke dashboard **Railway** & **Vercel** sampai keduanya menampilkan status **Valid / SSL Active (HTTPS)**.

---

## 4. Checklist Verifikasi Live Produksi (Wajib Dicek Setelah Domain Aktif)

- [ ] **Health & Security Headers**: Buka `https://api-gofinance.karyaku.art/api/v1/health` -> `200 OK`, `"database": "connected"`, dan di DevTools -> Network Response Headers muncul `X-Content-Type-Options: nosniff` & `X-Frame-Options: DENY`.
- [ ] **HTTPS & Nol Error CORS**: Buka `https://gofinance.karyaku.art` -> icon gembok HTTPS aktif, DevTools Console 0 error CORS.
- [ ] **SPA Refresh Aman**: Buka `/riwayat`, `/mutasi`, `/profil`, `/tentang` lalu tekan `F5` (refresh) -> tidak muncul `404`.
- [ ] **Alur Penuh & Isolasi Data**: Register akun baru -> Login -> Top-Up Saldo Utama -> Ambil Jatah 1x -> Catat Pengeluaran & Nabung Manual -> Selesai Hari Ini -> Cek Riwayat & Mutasi.
- [ ] **Persistent Avatar Volume**: Upload foto profil di `/profil` -> refresh halaman -> pastikan foto tetap tampil (dan tetap ada setelah 1x redeploy di Railway).
- [ ] **Rate Limiter Aktif**: Percobaan login salah > 15x dalam 1 menit mengembalikan `429 Too Many Requests`.

---

## 5. Catatan Progres Deploy

- **TiDB Cloud Serverless:** `[ ]` Belum / `[ ]` Selesai
- **Railway (`api-gofinance.karyaku.art` + Volume `/app/uploads`):** `[ ]` Belum / `[ ]` Selesai
- **Vercel (`gofinance.karyaku.art`):** `[ ]` Belum / `[ ]` Selesai
- **Hostinger DNS (`karyaku.art`):** `[ ]` Belum / `[ ]` Selesai
- **Catatan / Error yang ditemui:** *(tulis di sini kalau ada error saat eksekusi, langsung kita bedah bersama)*
