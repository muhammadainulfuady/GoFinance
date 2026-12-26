# MASTER ROADMAP & PETA DOKUMENTASI — GoFinance

Dokumen induk yang merangkum **status keseluruhan GoFinance (`v1.0.0` LIVE)**, tautan ke roadmap detail, serta **urutan standar file `.md`** yang dipakai untuk membangun proyek secara terarah dan minim halusinasi.

---

## Status Rilis Saat Ini (`v1.0.0`)

| Jalur | Dokumen Detail | Status | Ringkasan |
| :--- | :--- | :---: | :--- |
| **Backend (Go + MySQL/TiDB)** | [ROADMAP_BACKEND.md](./ROADMAP_BACKEND.md) | ✅ Selesai | `Phase B01`–`B17` + Security Hardening (`SecurityHeaders`, `RateLimiter`, `JWT_SECRET >= 32`, `crypto/rand` avatar) + Cross-Region Performance (`InterpolateParams`, lock-free catch-up, parallel reads). 8/8 paket test lulus. |
| **Frontend (React + Vite + Tailwind)** | [ROADMAP_FRONTEND.md](./ROADMAP_FRONTEND.md) | ✅ Selesai | `Phase F01`–`F13` + Claymorphism `size="sm"`, `InfoTooltip`, `/mutasi`, `/tentang`, logo resmi PNG, Hamburger + Right Drawer, jam realtime `WIB`, uji E2E responsif (`375px`/`768px`/`1280px`). |
| **Deployment Produksi** | [DEPLOYMENT.md](./DEPLOYMENT.md) | ✅ Live | Vercel (`https://gofinance.karyaku.art`) + Railway (`https://api-gofinance.up.railway.app`) + TiDB Cloud Serverless (`ap-southeast-1`) + Hostinger DNS (`karyaku.art`). |
| **Rilis GitHub** | [CHANGELOG.md](../CHANGELOG.md) | ✅ Terbit | Tag & Release [`v1.0.0`](https://github.com/muhammadainulfuady/GoFinance/releases/tag/v1.0.0). |

---

## Urutan Pembuatan File `.md` yang Baik & Benar (Spec-Driven Workflow)

Alur 12 dokumen dalam 4 gelombang berikut terbukti menjaga konsistensi antara ide produk, backend, frontend, hingga deployment produksi:

### Gelombang 1 — Pondasi & Kontrak *(Wajib selesai sebelum menulis kode)*
1. **[AGENTS.md](../AGENTS.md)** — Visi produk, **Aturan Bisnis Wajib (*Domain Invariants*)**, pedoman UI/UX, dan batasan kerja AI agent.
2. **[agents/PRD.md](./PRD.md)** — Masalah, target pengguna, *user stories*, alur utama, dan batasan MVP vs *Non-Goals*.
3. **[agents/DATA_MODEL.md](./DATA_MODEL.md)** — Skema tabel SQL, tipe presisi angka (`BIGINT` untuk Rupiah), relasi, indeks, dan aturan transaksi.
4. **[agents/API_CONTRACT.md](./API_CONTRACT.md)** — Daftar endpoint, format amplop response standar, payload, dan katalog *error code* spesifik.
5. **[agents/ARCHITECTURE.md](./ARCHITECTURE.md)** — Stack teknologi, struktur folder, batasan layer (`handler -> service -> repository`), keamanan, dan *background job*.

### Gelombang 2 — Sistem Desain & Peta Eksekusi *(Sebelum mulai build fitur)*
6. **[agents/DESIGN_SYSTEM.md](./DESIGN_SYSTEM.md)** — Token warna, tipografi, skala komponen, aturan kartu minimalis (*progressive disclosure* dengan tooltip `(i)`), dan aksesibilitas.
7. **[agents/COMPONENT_ARCHITECTURE.md](./COMPONENT_ARCHITECTURE.md)** — Pemisahan UI primitives (`components/ui/`) vs komponen fitur, custom hooks, dan peta routing.
8. **[agents/ROADMAP_BACKEND.md](./ROADMAP_BACKEND.md)** — Eksekusi backend per fase (`B01`–`B17`) lengkap dengan checklist & target unit test.
9. **[agents/ROADMAP_FRONTEND.md](./ROADMAP_FRONTEND.md)** — Eksekusi frontend per fase (`F01`–`F13`) lengkap dengan checklist, lint/build, & uji responsif.
- *(Indeks)* **[agents/ROADMAP.md](./ROADMAP.md)** — Ringkasan induk yang menghubungkan seluruh roadmap & urutan dokumen ini.

### Gelombang 3 — Deployment Produksi & Tracking Belajar
10. **[agents/DEPLOYMENT.md](./DEPLOYMENT.md)** — Peta koneksi produksi, checklist langkah-demi-langkah (`Langkah 0–6`) yang disesuaikan kondisi platform terbaru, kolom catatan/kritik pribadi, dan verifikasi live.

### Gelombang 4 — Rilis & Etalase Portofolio
11. **[CHANGELOG.md](../CHANGELOG.md)** — Catatan perubahan per versi (`[0.1.0]`, `[1.0.0]`) sebagai sumber langsung GitHub Release.
12. **[README.md](../README.md)** — Halaman depan repositori GitHub untuk pembaca, pengguna, dan recruiter.

---

## Backlog Ide Versi Berikutnya (`v1.1.0+` — Opsional)

- [ ] Halaman panduan/modul interaktif cara penggunaan GoFinance *(ditunda dari v1.0.0 agar fokus pada alur inti)*.
- [ ] Ekspor laporan riwayat/mutasi bulanan (CSV / PDF).
- [ ] Ringkasan tren pengeluaran & tabungan mingguan/bulanan (grafik sederhana).
- [ ] Notifikasi pengingat sebelum penutupan otomatis `00:00`.
