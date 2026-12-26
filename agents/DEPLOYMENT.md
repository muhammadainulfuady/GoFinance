# DEPLOYMENT — GoFinance (`karyaku.art`)

Panduan sekaligus **tracker belajar langkah-demi-langkah** untuk deploy **GoFinance** secara aman dan rapi:

- **Database**: **TiDB Cloud Serverless** (Gratis 5 GB, MySQL-compatible + wajib TLS)
- **Backend**: **Railway** (Root Directory `backend/`, Docker Multi-Stage -> **1 file binary Go `/app/gofinance`** + Persistent Volume avatar)
- **Frontend**: **Vercel** (Root Directory `frontend/`, React + Vite SPA)
- **Domain**: **`karyaku.art`** (DNS di Hostinger hPanel)

---

## Peta Subdomain & Alur Koneksi

```text
Browser Pengguna
   │
   ├── https://gofinance.karyaku.art          ──► Vercel Free (React SPA + Custom Domain gratis)
   │
   └── https://api-gofinance.up.railway.app   ──► Railway Free (Docker 1 binary Go + Volume 505 MB)
                                                     │
                                                     ▼ (TLS encrypted)
                                              TiDB Cloud Serverless (MySQL 5 GB Free)
```

> **Catatan Paket Gratis 2026:**
> - **Vercel Free (Hobby)** mendukung Custom Domain gratis (`https://gofinance.karyaku.art`).
> - **Railway Free** tidak menyediakan Custom Domain, tetapi menyediakan domain HTTPS otomatis `*.up.railway.app` (`Generate Domain`) + 1 Persistent Volume (`505 MB`) + hingga 3 service dalam 1 project. *(Custom domain Railway tersedia mulai paket Hobby $5/bulan.)*

---

## Langkah 0 — Persiapan Kode & Push ke GitHub (`SELESAI`)

- [x] Tambah dukungan fallback `PORT`, `AUTO_MIGRATE`, dan `UPLOAD_DIR` di [config.go](file:///D:/PROJECT/GoFinance/backend/internal/config/config.go).
- [x] Tambah auto-migrate TiDB-safe (`NoLock: true`) di [migrate.go](file:///D:/PROJECT/GoFinance/backend/internal/database/migrate.go) & [main.go](file:///D:/PROJECT/GoFinance/backend/cmd/api/main.go).
- [x] Perbarui `RateLimiter` agar membaca IP asli di belakang proxy Railway (`X-Forwarded-For`) di [ratelimit.go](file:///D:/PROJECT/GoFinance/backend/internal/middleware/ratelimit.go).
- [x] Buat [backend/Dockerfile](file:///D:/PROJECT/GoFinance/backend/Dockerfile) (multi-stage build 1 binary Linux `/app/gofinance` + `ca-certificates` untuk TLS TiDB) dan [backend/.dockerignore](file:///D:/PROJECT/GoFinance/backend/.dockerignore).
- [x] Buat [frontend/vercel.json](file:///D:/PROJECT/GoFinance/frontend/vercel.json) (SPA rewrite anti-404 + HTTP security headers).
- [x] Verifikasi `go vet`, `go test` (8 paket lulus), uji compile 1 binary Linux (`11.03 MB`), `tsc`, `oxlint`, `vite build`, lalu push ke GitHub `main` (`d780245`).

> **Catatan / Kritik saya (Langkah 0):** -

---

## Langkah 1 — Setup Database di TiDB Cloud Serverless (Gratis 5 GB)

**Kenapa ini penting?**

- Pilih region **Singapore (`ap-southeast-1`)** agar jarak jaringan dekat Indonesia -> query cepat.
- Wajib pakai `parseTime=true&loc=UTC&tls=true` agar timestamp Go akurat (untuk auto-close `00:00`) dan koneksi terenkripsi TLS.
- Tabel tidak perlu dibuat manual karena binary Go akan otomatis menjalankannya lewat `AUTO_MIGRATE=true`.

**Checklist Eksekusi:**

- [x] Daftar / login di **https://tidbcloud.com** (bisa pakai akun GitHub).
- [x] Klik **Create Cluster** -> pilih **Serverless (Free 5 GB)** -> Region **AWS Singapore (`ap-southeast-1`)** -> nama `gofinance-db` -> klik **Create**.
- [x] Tunggu status cluster **Available**, lalu buka **SQL Editor** dan jalankan:
  ```sql
  CREATE DATABASE IF NOT EXISTS gofinance;
  ```
- [x] Klik tombol **Connect** -> pilih **Go (go-sql-driver/mysql)** -> klik **Generate Password** lalu simpan password di tempat aman _(hanya muncul 1 kali!)_.
- [x] Susun 1 baris **`DB_DSN`** di catatan pribadimu _(jangan tulis password asli di file ini / GitHub)_:
  ```text
  <USERNAME>:<PASSWORD>@tcp(<HOST>:4000)/gofinance?parseTime=true&loc=UTC&tls=true
  ```

> **Catatan / Kritik saya (Langkah 1):** Sudah paham: tidak perlu copy-paste `mysql.RegisterTLSConfig("tidb", ...)`, cukup pakai `DB_DSN` dengan `?parseTime=true&loc=UTC&tls=true` untuk ditempel di Railway Variables pada Langkah 3. *(Username cluster disamarkan demi keamanan repo publik.)*

---

## Langkah 2 — Generate `JWT_SECRET` Produksi yang Kuat

**Kenapa ini penting?**

- `JWT_SECRET` adalah kunci tanda tangan token login pengguna. Jika pendek/mudah ditebak, orang luar bisa memalsukan token login.
- Backend GoFinance sudah kita kunci agar **menolak startup** bila `APP_ENV=production` dan `JWT_SECRET < 32` karakter.

**Checklist Eksekusi:**

- [x] Jalankan di PowerShell laptop kamu untuk membuat secret acak 64 karakter:
  ```powershell
  node -e "console.log(require('crypto').randomBytes(32).toString('hex'))"
  ```
- [x] Simpan hasilnya di catatan sementara/password manager untuk ditempel ke Railway di Langkah 3 _(jangan simpan di repo GitHub)_.

> **Catatan / Kritik saya (Langkah 2):** -

---

## Langkah 3 — Deploy Backend Go di Railway (`*.up.railway.app`)

**Kenapa ini penting?**

- Setting **Settings -> Source -> Root Directory = `/backend`** membuat Railway langsung memakai `backend/Dockerfile` untuk membangun 1 file binary Go yang ringan.
- Memasang **Persistent Volume** di `/app/uploads` (gratis `505 MB` di Railway Free) mencegah foto profil pengguna hilang saat redeploy.
- Tidak perlu mengisi `PORT` manual karena Railway menyuntikkan variabel `PORT` secara otomatis.

**Checklist Eksekusi (Sesuai UI `railway.com` 2026):**

- [x] Login ke **https://railway.com** memakai GitHub -> **New Project -> Deploy from GitHub repo** -> pilih `muhammadainulfuady/GoFinance`.
- [x] Klik kartu service di canvas -> buka tab **Settings**, lalu gunakan menu di sisi kanan:
  - [x] Menu **Source** -> isi **Root Directory** = **`/backend`** lalu simpan.
  - [x] Menu **Deploy** -> isi **Healthcheck Path** = **`/api/v1/health`**.
- [x] Buka tab **Variables** -> **RAW Editor**, tempel variabel berikut lalu simpan:
  - [x] `APP_ENV` = `production`
  - [x] `AUTO_MIGRATE` = `true`
  - [x] `UPLOAD_DIR` = `/app/uploads/avatars`
  - [x] `DEFAULT_TIMEZONE` = `Asia/Jakarta`
  - [x] `JWT_TTL_HOURS` = `168` _(atau `24` jika ingin sesi lebih pendek)_
  - [x] `JWT_SECRET` = _(hasil 64 karakter dari Langkah 2)_
  - [x] `DB_DSN` = _(string koneksi TiDB Cloud dari Langkah 1 dengan `?parseTime=true&loc=UTC&tls=true`)_
  - [x] `CORS_ALLOWED_ORIGINS` = `https://gofinance.karyaku.art`
- [x] Klik kanan area kosong di canvas -> pilih **Volume** -> hubungkan ke service -> isi **Mount Path** = **`/app/uploads`**.
- [x] Cek tab **Deployments -> Deploy Logs**: pastikan muncul `Database migrations are up to date` dan `GoFinance API listening`.
- [x] Buka **Settings -> Networking -> Public networking**:
  - [x] Klik **`Generate Domain`** -> URL aktif: **`https://api-gofinance.up.railway.app`**.
  - [x] Uji `https://api-gofinance.up.railway.app/api/v1/health` -> `200 OK` (`database: connected`).

> **Catatan / Kritik saya (Langkah 3):** Selesai! Sempat terkena `Error 8048` TiDB `SERIALIZABLE` saat auto-migrate dan sudah diperbaiki lewat `tidb_skip_isolation_level_check=1` di `migrate.go`.

---

## Langkah 4 — Deploy Frontend React di Vercel (`gofinance.karyaku.art`)

**Kenapa ini penting?**

- Vercel Free (Hobby) menyajikan file statis hasil `vite build` lewat CDN global secara gratis **termasuk Custom Domain + HTTPS gratis**.
- File `frontend/vercel.json` memastikan semua rute React (`/riwayat`, `/mutasi`, `/profil`, `/tentang`) tetap kembali ke `index.html` saat halaman di-refresh.

**Checklist Eksekusi:**

- [x] Login ke **https://vercel.com** memakai GitHub.
- [x] Klik **Add New -> Project** -> Import `muhammadainulfuady/GoFinance`.
- [x] Konfigurasi build:
  - [x] **Root Directory**: klik **Edit** -> pilih `frontend`
  - [x] **Framework Preset**: `Vite`
  - [x] **Build Command**: `npm run build`
  - [x] **Output Directory**: `dist`
- [x] Tambahkan Environment Variable:
  - [x] `VITE_API_BASE_URL` = `https://api-gofinance.up.railway.app/api/v1` *(tanpa garis miring `/` di akhir)*
- [x] Klik **Deploy** dan tunggu selesai.
- [x] Buka **Settings -> Domains** -> klik **Add Existing** -> tambahkan **`gofinance.karyaku.art`** -> catat target **CNAME** dari Vercel (`1cf533c5de4cf6ba.vercel-dns-017.com`).

> **Catatan / Kritik saya (Langkah 4):** Selesai! Deploy Vercel sukses di region Singapore (`sin1`) dan domain custom `gofinance.karyaku.art` sudah terpasang.

---

## Langkah 5 — Hubungkan DNS Subdomain di Hostinger (`karyaku.art`)

**Kenapa ini penting?**

- Karena backend memakai domain HTTPS otomatis Railway (`*.up.railway.app`), di Hostinger kamu cukup menambahkan **1 record CNAME** untuk `gofinance.karyaku.art` ke Vercel!

**Checklist Eksekusi:**

- [x] Login ke **hPanel Hostinger -> Domains -> `karyaku.art` -> DNS / Nameservers -> DNS Records**.
- [x] Tambahkan 1 record CNAME:
  - [x] `Type: CNAME` | `Name: gofinance` | `Target: 1cf533c5de4cf6ba.vercel-dns-017.com` | `TTL: 3600`
- [x] Tunggu propagasi DNS (5–15 menit) sampai status SSL/HTTPS di **Vercel** berubah menjadi **Valid / Active**.

> **Catatan / Kritik saya (Langkah 5):** Selesai! Sempat muncul pesan `NXDOMAIN` sesaat karena propagasi DNS baru saja tersimpan di Hostinger, lalu beberapa detik kemudian langsung valid dan sertifikat SSL/HTTPS aktif otomatis.

---

## Langkah 6 — Uji Live Produksi & Keamanan

**Checklist Verifikasi Akhir:**

- [x] Buka `https://api-gofinance.up.railway.app/api/v1/health` -> `200 OK`, `"database": "connected"`, dan header `X-Content-Type-Options: nosniff` + `X-Frame-Options: DENY` muncul di DevTools Network.
- [x] Buka `https://gofinance.karyaku.art` -> HTTPS aktif (ikon gembok), HSTS + Security Headers aktif, dan CORS dengan `https://api-gofinance.up.railway.app` tervalidasi (`204`).
- [x] Refresh (`F5`) langsung di `/riwayat`, `/mutasi`, `/profil`, `/tentang` -> semua mengembalikan `200 OK` (tidak error `404`).
- [x] Uji penuh: Register -> Login -> Top-Up -> Ambil Jatah 1x -> Pengeluaran & Nabung Manual -> Selesai Hari Ini -> Cek Riwayat & Mutasi.
- [x] Upload foto profil di `/profil` -> refresh halaman -> foto tetap tampil (tersimpan di Volume `/app/uploads`).
- [x] Uji Rate Limiter: percobaan login salah > 15x dalam 1 menit mengembalikan `429 Too Many Requests` (terverifikasi pada unit test `ratelimit_test.go` + aktif di middleware produksi).

> **Catatan / Kritik saya (Langkah 6):** Selesai! Aplikasi berjalan lancar di `https://gofinance.karyaku.art`, dan performa lintas-region Railway <-> TiDB Cloud sudah dioptimalkan (`InterpolateParams`, fast-path catch-up, dan parallel reads).
