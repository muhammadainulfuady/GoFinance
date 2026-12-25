# AGENTS.md — GoFinance

Panduan konteks dan aturan wajib bagi AI coding agent saat menganalisis, merancang, membangun, dan menguji aplikasi **GoFinance**.

## 1. Visi Produk

**GoFinance** adalah aplikasi web **SemiMobile** untuk menjaga disiplin keuangan harian. Pengguna menyiapkan **Saldo Utama**, mengambil **Jatah Harian** saat butuh, mencatat pengeluaran & tabungan dari jatah tersebut, lalu sistem memindahkan sisa jatah hari itu ke **Tabungan** saat hari selesai (manual atau otomatis pukul `00:00` sesuai zona waktu aktif, default `Asia/Jakarta`).

## 2. Aturan Bisnis Wajib (Domain Invariants)

Setiap perubahan kode wajib menjaga aturan berikut tanpa pengecualian:

1. **Pemisahan Tiga Kantong Dana**
   - **Saldo Utama (Saldo Besar)**: Sumber dana induk. Bisa ditambah (top-up) atau dikurangi secara manual. Berkurang otomatis setiap kali pengguna mengambil jatah harian.
   - **Jatah Hari Ini**: Amplop operasional harian yang diambil dari Saldo Utama. Dalam hari yang sama, pengguna **hanya boleh mengambil jatah 1 kali** melalui tombol **Ambil Jatah** untuk membuka sesi hari; jika perlu menambah atau mengubah nominal saat darurat, pengguna melakukannya lewat fitur **Sesuaikan Jatah** **selama sesi hari masih berjalan**, dan setiap aktivitas wajib mencatat timestamp.
   - **Tabungan**: Kantong terpisah sepenuhnya dari Saldo Utama (_"saldo ya saldo, nabung ya nabung"_). Tabungan **tidak boleh** tercampur dengan perhitungan Saldo Utama, tidak otomatis terpotong untuk jatah harian, dan **tidak memiliki fitur tarik/kurangi manual** (_"gak perlu diotak-atik"_). Nilai Tabungan hanya dapat berkurang otomatis jika transaksi Nabung Manual pada sesi hari berjalan diedit turun atau dihapus.

2. **Transaksi di Dalam Jatah Harian**
   - **Pengeluaran / Jajan**: Mengurangi sisa jatah hari ini.
   - **Nabung Manual**: Mengurangi sisa jatah hari ini dan **langsung menambah Tabungan** saat transaksi dicatat.
   - **Aturan Anti-Minus (Strict Allowance)**: Jika nominal pengeluaran atau nabung manual melebihi sisa jatah hari ini, sistem **wajib menolak** transaksi dan menawarkan shortcut untuk **Sesuaikan Jatah** dari Saldo Utama terlebih dahulu.
   - **Validasi Saldo Utama**: Pengambilan jatah tidak boleh melebihi Saldo Utama yang tersedia.
   - **Edit & Hapus (Hanya Saat Sesi Berjalan)**: Pengeditan atau penghapusan transaksi dan pengambilan jatah hanya diperbolehkan selama sesi hari masih aktif (belum ditutup). Perubahan wajib menyinkronkan `Sisa Jatah`, `Tabungan`, dan `Saldo Utama` secara konsisten tanpa melanggar aturan anti-minus.

3. **Penutupan Hari & Auto-Selesai `00:00`**
   - **Selesai Manual**: Saat pengguna menekan **"Selesai Hari Ini"**, seluruh sisa jatah hari ini otomatis dipindahkan (_sweep_) ke **Tabungan**, dan sesi hari tersebut ditutup serta **terkunci total**.
   - **Kunci Disiplin Hari Selesai**: Setelah hari ditutup (manual maupun auto-close `00:00`), pengguna **tidak boleh** mengambil atau menambah jatah lagi di tanggal yang sama sampai pergantian hari berikutnya (`00:00`).
   - **Auto-Selesai `00:00`**: Jika pengguna lupa menekan tombol selesai sampai berganti hari, sistem otomatis menutup sesi tepat pada pukul **`00:00`** (zona waktu aktif) dan memindahkan sisa jatah ke **Tabungan**.
   - **Catch-up Reconciliation**: Jika aplikasi sedang tidak dibuka saat melewati `00:00`, sistem wajib mendeteksi sesi hari sebelumnya yang masih terbuka saat aplikasi dibuka kembali, lalu langsung mengeksekusi penutupan otomatis per `00:00` di hari pergantian tersebut.

4. **Zona Waktu & Presisi Angka**
   - Sistem mendeteksi zona waktu perangkat pengguna secara otomatis untuk tanggal, jam log transaksi, dan batas pergantian hari (`00:00`), dengan **`Asia/Jakarta` (WIB)** sebagai fallback default.
   - Nominal uang dalam Rupiah (`IDR`) disimpan dan dihitung sebagai **bilangan bulat (integer)** — hindari operasi floating-point pada perhitungan saldo.

## 3. Pedoman UI/UX SemiMobile

- **Layout Responsif Adaptif**: Tampilan ringkas ala aplikasi mobile di ponsel, dan otomatis menyesuaikan tata letak secara proporsional saat dibuka di tablet atau desktop.
- **Kejelasan Visual**: Kartu **Saldo Utama** dan **Tabungan** harus ditampilkan sebagai dua entitas yang jelas terpisah agar tidak membingungkan pengguna.
- **Riwayat Ringkas & Halaman Detail**: Daftar riwayat menampilkan ringkasan per tanggal, dengan halaman **Detail** terpisah untuk rincian lengkap hari tersebut.
- **Kecepatan Input**: Pengambilan jatah dan pencatatan transaksi harian harus ringkas (preset nominal cepat + input custom).

## 4. Batasan Kerja Agent

- Jangan mengubah aturan pemisahan Saldo Utama vs Tabungan, penguncian hari selesai, atau logika auto-close `00:00` tanpa konfirmasi pengguna.
- Setiap logika mutasi saldo dan auto-close harus disertai pengujian unit (_unit tests_) untuk skenario normal maupun _edge cases_.
