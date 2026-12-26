# PRD — GoFinance (SemiMobile Web)

## 1. Latar Belakang & Masalah

Mencatat keuangan harian sering terasa merepotkan ketika harus menghitung manual:

- Berapa jatah uang yang diambil hari ini dari saldo utama.
- Berapa yang sudah dipakai jajan/makan dan berapa yang disisihkan untuk menabung.
- Memindahkan sisa uang hari ini ke tabungan setiap malam sebelum tidur.

Akibatnya, pengeluaran harian sering tidak terkontrol dan sisa uang harian ikut tercampur atau habis terpakai. **GoFinance** hadir dengan konsep amplop harian yang sederhana, tegas, dan otomatis menutup hari pada pukul `00:00` (sesuai zona waktu pengguna, default WIB).

---

## 2. Konsep Inti: Tiga Kantong Terpisah

Sistem memisahkan keuangan pengguna menjadi 3 bagian yang independen:

1. **Saldo Utama (Saldo Besar)**
   - Modal/dana induk pengguna (contoh awal: `Rp 1.000.000`).
   - Dapat ditambah (pemasukan/top-up) atau dikurangi secara manual.
   - Berkurang otomatis ketika pengguna melakukan **Ambil Jatah**.

2. **Jatah Hari Ini**
   - Uang operasional untuk hari berjalan yang diambil dari Saldo Utama (contoh: `Rp 20.000`).
   - Fleksibel: dalam hari yang sama pengguna dapat menambah/mengambil jatah lagi jika darurat (selama sesi masih berjalan); setiap pengambilan dicatat beserta waktu sesuai zona waktu aktif (default WIB).

3. **Tabungan**
   - Berdiri sendiri dan terpisah dari Saldo Utama (_"saldo ya saldo, nabung ya nabung"_).
   - Bertambah dari dua sumber di hari berjalan:
     - **Nabung Manual** dari jatah hari ini (langsung masuk ke Tabungan saat dicatat).
     - **Sisa Jatah Otomatis** saat klik **Selesai Hari Ini** atau auto-close pukul `00:00` (sesuai zona waktu aktif, default WIB).
   - **Terkunci dari Pengambilan Manual**: Tidak ada fitur tarik atau kurangi Tabungan secara manual dan tidak otomatis terpotong oleh alokasi jatah harian agar tabungan tetap utuh (_"gak perlu diotak-atik"_). Nilai Tabungan hanya bisa berkurang sebagai penyesuaian otomatis bila transaksi **Nabung Manual** di sesi hari yang masih berjalan diedit turun atau dihapus.

---

## 3. Kebutuhan Fungsional (Functional Requirements)

### FR-01: Manajemen Saldo Utama

- Pengguna dapat mengatur/mengisi Saldo Utama awal.
- Pengguna dapat melakukan **Tambah Saldo** atau **Kurangi Saldo** secara manual dengan catatan opsional.
- Setiap perubahan manual dan pemotongan untuk jatah harian tercatat di riwayat mutasi Saldo Utama.

### FR-02: Ambil & Sesuaikan Jatah Harian

- Pengguna dapat menekan **Ambil Jatah** untuk memindahkan dana dari Saldo Utama ke Jatah Hari Ini.
- Tersedia pilihan nominal cepat (misal `10.000`, `20.000`, `50.000`) dan input nominal bebas.
- Pengambilan jatah **ditolak** jika nominal melebihi Saldo Utama saat ini.
- Dalam satu hari (`00:00–23:59` waktu aktif), pengguna hanya dapat **mengambil jatah 1 kali** untuk membuka sesi hari; perubahan atau penambahan nominal darurat dilakukan melalui fitur **Sesuaikan Jatah** **selama sesi hari masih berjalan**.
- Sistem mencatat waktu pengambilan hingga menit sesuai zona waktu aktif (contoh: `25 Des 2026, 10:30 WIB`).

### FR-03: Transaksi Jatah Harian (Pengeluaran & Nabung)

Di dalam sesi Jatah Hari Ini, pengguna dapat mencatat:

- **Pengeluaran (Jajan/Makan/Lainnya)**: mengisi nominal dan keterangan singkat -> mengurangi `Sisa Jatah`.
- **Nabung Manual**: mengisi nominal (dan keterangan opsional) -> mengurangi `Sisa Jatah` dan **langsung menambah `Tabungan`**.
- **Validasi Ketat (Anti-Minus)**: jika nominal transaksi lebih besar dari `Sisa Jatah`, transaksi **ditolak** dan sistem menampilkan opsi cepat **"Sesuaikan Jatah"** dari Saldo Utama.
- **Edit & Hapus (Selama Sesi Berjalan)**: Selama hari masih aktif (belum ditutup), pengguna dapat **mengedit** nominal/keterangan (contoh: salah catat makan `9.000` padahal `10.000`) maupun **menghapus** transaksi atau pengambilan jatah.
  - Perubahan otomatis menyinkronkan `Sisa Jatah`, `Tabungan` (untuk transaksi nabung), dan `Saldo Utama` (untuk pengambilan jatah).
  - Tetap berlaku aturan anti-minus: edit kenaikan nominal tidak boleh melebihi `Sisa Jatah` (atau `Saldo Utama` untuk jatah), dan pengurangan/hapus jatah tidak boleh membuat total jatah lebih kecil dari transaksi yang sudah tercatat.
  - Setelah hari ditutup (`Selesai Hari Ini` atau auto-close `00:00`), catatan hari tersebut terkunci dan tidak dapat diubah.

### FR-04: Penutupan Hari Manual ("Selesai Hari Ini")

- Pengguna dapat menekan tombol **Selesai Hari Ini** kapan saja selama masih ada sesi hari berjalan.
- Sistem memindahkan seluruh `Sisa Jatah` (> 0) ke **Tabungan** dengan keterangan _"Sisa jatah otomatis (Selesai manual)"_.
- Sesi hari tersebut ditandai selesai, terkunci, dan masuk ke arsip riwayat harian per tanggal (contoh: `25 Des 2026`).

### FR-05: Auto-Selesai Pukul `00:00`

- Jika pengguna lupa menekan **Selesai Hari Ini** hingga pergantian tanggal **`00:00`** (berdasarkan zona waktu pengguna, default `Asia/Jakarta`):
  - **Saat aplikasi terbuka**: tepat pukul `00:00`, sistem otomatis menutup sesi hari sebelumnya dan memindahkan `Sisa Jatah` ke **Tabungan**.
  - **Saat aplikasi tertutup**: ketika pengguna membuka kembali aplikasi di keesokan harinya (atau beberapa hari kemudian), sistem mendeteksi sesi hari sebelumnya yang belum ditutup, lalu langsung mengeksekusi penutupan otomatis per `00:00` di hari berikutnya dan memindahkan sisanya ke **Tabungan**.
- Jika ada hari tanpa pengambilan jatah sama sekali, sistem tidak perlu membuat catatan tutup hari kosong.

### FR-06: Tampilan Tabungan & Riwayat

- **Kartu Tabungan**: menampilkan total Tabungan saat ini beserta log sumber masuknya (dari Nabung Manual vs Sisa Jatah Otomatis).
- **Timeline Hari Ini**: menampilkan urutan kronologis aktivitas hari ini lengkap dengan jam (`HH:mm` sesuai zona waktu aktif).
- **Riwayat Harian & Halaman Detail per Tanggal**: halaman riwayat menampilkan daftar rekap ringkas per tanggal (contoh: `25 Des 2026` — total jatah diambil, total pengeluaran, total masuk tabungan, serta status tutup hari `Manual` atau `Auto 00:00`). Setiap tanggal memiliki tombol/opsi **Detail** untuk membuka halaman rincian khusus hari tersebut secara lengkap (timeline ambil jatah, daftar transaksi, dan rincian masuk tabungan), sehingga daftar riwayat utama tetap ringkas.

### FR-07: Manajemen Profil Pengguna (`/profil`)

- **Edit Nama & Email**: pengguna dapat mengubah nama tampilan maupun alamat email akun (validasi email unik agar tidak bentrok dengan pengguna lain).
- **Ganti Password**: pengguna dapat mengganti password dengan wajib memasukkan **password lama** untuk verifikasi `bcrypt`, serta password baru minimal 6 karakter.
- **Upload & Hapus Foto Profil**: pengguna dapat mengunggah/mengganti foto profil (`JPEG`, `PNG`, atau `WebP`, maksimal `2 MB`) atau menghapus foto untuk kembali ke avatar inisial otomatis.
- Perubahan profil langsung tersinkron ke header aplikasi (`AppShell` / `ProfileChip`) tanpa perlu logout.

---

## 4. Skenario Uji Utama (Reference Case)

Berdasarkan contoh kasus pengguna:

| Waktu (WIB)                              | Aksi                                         |    Saldo Utama | Jatah Diambil |  Sisa Jatah |        Tabungan | Keterangan                           |
| ---------------------------------------- | -------------------------------------------- | -------------: | ------------: | ----------: | --------------: | ------------------------------------ |
| Awal                                     | Set saldo awal                               | `Rp 1.000.000` |        `Rp 0` |      `Rp 0` |          `Rp 0` | Kondisi awal                         |
| 25 Des 2026 `10:30`                      | Ambil jatah harian `20.000`                  |   `Rp 980.000` |   `Rp 20.000` | `Rp 20.000` |          `Rp 0` | Log jam `10:30 WIB`                  |
| 25 Des 2026                              | Catat makan `10.000`                         |   `Rp 980.000` |   `Rp 20.000` | `Rp 10.000` |          `Rp 0` | Pengeluaran jatah                    |
| 25 Des 2026                              | Catat nabung manual `5.000`                  |   `Rp 980.000` |   `Rp 20.000` |  `Rp 5.000` |      `Rp 5.000` | Langsung masuk Tabungan              |
| 25 Des 2026 _(atau Auto `26 Des 00:00`)_ | Klik **Selesai Hari Ini** _(atau lupa klik)_ |   `Rp 980.000` |   `Rp 20.000` |      `Rp 0` | **`Rp 10.000`** | Sisa `5.000` otomatis masuk Tabungan |

**Hasil Akhir:**

- **Saldo Utama**: `Rp 980.000`
- **Total Pengeluaran Hari Ini**: `Rp 10.000`
- **Total Masuk Tabungan Hari Ini**: `Rp 10.000` (`Rp 5.000` nabung manual + `Rp 5.000` sisa otomatis)
- **Status Hari**: Selesai

---

## 5. Edge Cases & Aturan Tambahan

1. **Jajan melebihi sisa jatah**: Misal sisa jatah `Rp 5.000` lalu ingin catat makan `Rp 8.000` -> sistem menolak dan memberi tombol cepat **"Sesuaikan Jatah dari Saldo Utama"**.
2. **Selesai Hari Ini diklik dengan sisa `Rp 0`**: Sesi tetap ditutup rapi tanpa membuat mutasi tabungan `Rp 0`.
3. **Kunci Disiplin Setelah "Selesai Hari Ini"**: Penyesuaian nominal jatah hanya boleh dilakukan selama sesi hari tersebut **masih berjalan**. Setelah pengguna menekan **Selesai Hari Ini** (atau hari ditutup otomatis pukul `00:00`), sesi hari itu **terkunci total** — tidak boleh mengambil atau menyesuaikan jatah lagi di tanggal yang sama sampai pergantian hari berikutnya (`00:00`).
4. **Aplikasi tidak dibuka beberapa hari**: Hanya sesi terakhir yang masih terbuka yang di-auto-close per `00:00` setelah tanggal sesi tersebut; hari-hari kosong di antaranya tidak menghasilkan log palsu.

---

## 6. Kebutuhan Non-Fungsional & SemiMobile UX

- **SemiMobile Responsive Layout**: Tampilan adaptif menyesuaikan perangkat — ringkas dan penuh ala aplikasi mobile saat dibuka di ponsel, serta otomatis menyesuaikan tata letak (misalnya multi-kolom yang proporsional) saat dibuka di tablet atau desktop.
- **Akurasi Data**: Seluruh nominal menggunakan integer Rupiah (`IDR`); tidak ada selisih pembulatan.
- **Deteksi Zona Waktu Otomatis**: Sistem mendeteksi zona waktu perangkat pengguna secara otomatis untuk pencatatan jam transaksi dan batas pergantian hari `00:00`, dengan `Asia/Jakarta` (WIB) sebagai zona waktu default/fallback.
