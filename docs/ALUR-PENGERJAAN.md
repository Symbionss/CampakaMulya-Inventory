# Alur Pengerjaan: Rebuild Website Inventaris Desa Campaka Mulya (Go + Vue + PostgreSQL)

Dokumen ini menjadi panduan pengerjaan dari tahap perancangan hingga implementasi dan deployment, dengan mempertahankan konsep bisnis sistem lama namun menggunakan teknologi baru (**Golang + Vue 3 + PostgreSQL**) dan tampilan **UI minimalis yang ramah bagi orang awam teknologi**.

---

## Arsitektur & Stack yang Dipilih
| Lapisan | Teknologi | Alasan |
|---|---|---|
| **Frontend** | Vue 3 (Composition API), Vite, Vue Router, Pinia, Tailwind CSS, Lucide Icons | Ringan, reaktif, struktur komponen rapi, dan mudah dirawat |
| **Backend** | Golang 1.23+, Gin / Chi Router, `pgx/v5` (driver PostgreSQL), `bcrypt`, `golang-jwt` | Performa tinggi, *type-safe*, transaksi database aman, binary tunggal saat deploy |
| **Database** | PostgreSQL | Relasional kuat, mendukung *ACID transaction* untuk menjaga akurasi stok |
| **Storage File** | Penyimpanan lokal terkelola (`backend/uploads/`) + URL statis | Menggantikan base64 besar di database agar aplikasi jauh lebih cepat |

---

## Prinsip UI/UX Minimalis untuk Pengguna Awam
1. **Bahasa Manusia, Bukan Istilah Teknis**: Gunakan label jelas seperti *"Pinjam Gratis"*, *"Sewa Barang"*, *"Ajukan Pengembalian"*, *"Menunggu Persetujuan Admin"*.
2. **Satu Fokus per Layar / Modal**: Formulir panjang dipecah menjadi langkah singkat dengan petunjuk pengisian (*placeholder* dan contoh nyata).
3. **Hierarki Visual Jelas**: Tombol aksi utama besar dan kontras tinggi; warna status konsisten (Kuning = Menunggu, Biru = Dipinjam, Hijau = Selesai, Merah = Ditolak/Stok Menipis).
4. **Ramah HP untuk Warga**: Katalog publik dan form pengajuan/pengembalian dirancang *mobile-first* agar warga mudah mengakses dari ponsel.
5. **Umpan Balik Langsung**: Pesan konfirmasi dan error ditulis dengan kalimat yang mudah dipahami beserta langkah solusinya.

---

## Fase Pengerjaan (Tahap 1 s.d. Tahap 7)

### Tahap 1: Perancangan Database & Migrasi PostgreSQL
- Menyusun ulang skema dari sistem lama menjadi file migrasi terstruktur di `database/migrations/`:
  1. `users`: `id`, `username`, `password_hash`, `role`, `full_name`, `email`, `status`, `join_date`, `created_at`
  2. `items`: `id`, `name`, `code` (unik), `category`, `stock`, `min_stock`, `condition`, `location`, `price`, `image_url`, `service_mode` (`borrow` / `rent` / `both`), `created_at`, `updated_at`
  3. `transactions`: `id`, `item_id`, `item_name`, `type` (`in` / `out`), `quantity`, `date`, `user_id`, `user_name`, `notes`, `total_price`, `created_at`
  4. `borrowings`: `id`, `borrow_type` (`peminjaman` / `penyewaan`), `item_id`, `item_name`, `borrower_name`, `borrower_phone`, `borrower_address`, `quantity`, `status`, `notes`, `submitted_at`, `requested_borrow_date`, `approved_at`, `borrow_date`, `expected_return`, `return_date`, `duration_days`, `rental_duration_days`, `rental_total_price`, `linked_return_id`, `return_request_status`, `return_requested_at`, `return_verified_at`, `return_verified_by`, `return_photo_url`, `condition_on_return`, `return_notes`, `payment_proof_url`, `payment_proof_name`, `payment_status`, `whatsapp_status`, `whatsapp_response`, `hidden_from_tracking_at`, `created_at`, `updated_at`
  5. `public_returns`: `id`, `type`, `borrowing_id`, `item_id`, `item_name`, `borrow_type`, `returner_name`, `returner_phone`, `condition_on_return`, `return_notes`, `return_photo_url`, `submitted_at`, `status`, `verified_at`, `verified_by`, `created_at`, `updated_at`
  6. `public_config`: `id`, `rental_qris_link`, `rental_qris_image_url`, `admin_whatsapp_number`, `whatsapp_api_url`, `whatsapp_api_token`, `whatsapp_message_template`
- Membuat skrip *seeder* awal (admin default dengan password ter-hash `bcrypt` + data barang awal).

### Tahap 2: Perancangan Kontrak API & Struktur Backend Go
Menyusun arsitektur modular (*Clean/Layered Architecture*: `config` → `database` → `models` → `repository` → `service` → `handler` → `middleware`):
- **Publik**:
  - `GET /api/health` — Cek status server & PostgreSQL
  - `GET /api/public-config` — Ambil info QRIS & kontak WA (tanpa membocorkan token rahasia API WA)
  - `GET /api/items` — Daftar katalog barang publik
  - `GET /api/borrowings` — Daftar tracking peminjaman publik (mengecualikan yang di-hide dari tracking)
  - `POST /api/borrowings` — Pengajuan pinjam/sewa + upload bukti bayar (multipart form) + pemicu notifikasi WA
  - `POST /api/borrowings/:id/request-return` & `POST /api/returns-public` — Pengajuan pengembalian + upload foto kondisi
- **Auth & Admin (JWT Middleware)**:
  - `POST /api/auth/login`, `POST /api/auth/change-password`, `GET /api/auth/me`
  - `POST/PUT/DELETE /api/items` (+ upload gambar barang)
  - `GET /api/transactions`, `POST /api/transactions/in`, `POST /api/transactions/out`
  - `PATCH /api/borrowings/:id/approve`, `PATCH /api/borrowings/:id/reject`, `PATCH /api/borrowings/:id/hide-from-tracking`
  - `GET /api/returns-public`, `POST /api/borrowings/:id/verify-return`, `POST /api/returns-public/:id/verify`
  - `PUT /api/public-config` — Pengaturan QRIS & gateway WhatsApp

### Tahap 3: Setup Proyek Backend (Go) & Frontend (Vue 3)
1. Inisialisasi `backend/go.mod`, konfigurasi `.env`, koneksi pool PostgreSQL (`pgxpool`), dan folder upload statis.
2. Inisialisasi `frontend/` dengan Vite + Vue 3 + Tailwind CSS + Vue Router + Pinia + Axios.
3. Setup proxy API di Vite (`vite.config.js`) agar komunikasi frontend ↔ backend mulus saat pengembangan lokal.

### Tahap 4: Implementasi Backend Go (Bertahap per Modul)
1. **Core & Upload Handler**: Middleware CORS, JWT Auth, dan upload gambar aman (validasi ekstensi JPG/PNG/WEBP & batas ukuran file).
2. **Master Barang & Transaksi Stok**: CRUD `items`, transaksi masuk/keluar dengan *DB transaction* (`BEGIN ... COMMIT`) dan kunci baris (`SELECT ... FOR UPDATE`) agar stok tidak balapan (*race condition*).
3. **Alur Peminjaman, Sewa & Pengembalian**: Kalkulasi otomatis durasi & biaya sewa, proses approve/reject, pengajuan pengembalian, serta verifikasi pengembalian yang otomatis mengembalikan stok dan mencatat transaksi masuk.
4. **Pengaturan & Gateway WhatsApp**: Simpan QRIS & kirim notifikasi WA ke nomor admin saat pengajuan baru masuk.

### Tahap 5: Implementasi Frontend Vue 3 (UI Minimalis)
1. **Design System & Komponen Dasar**: Tombol, Input, Badge Status, Modal Konfirmasi, Toast Notifikasi, dan Empty State yang jelas.
2. **Portal Publik (`/`)**:
   - Header sederhana dengan tombol cepat: *"Ajukan Pinjam/Sewa"*, *"Kembalikan Barang"*, *"Cek Status"*, dan *"Login Admin"*.
   - Pencarian & filter kategori yang ringkas (*Semua*, *Bisa Dipinjam*, *Bisa Disewa*).
   - Kartu barang bersih (Foto, Nama, Stok Tersedia, Harga Sewa/Hari jika disewa, 1 tombol aksi jelas).
   - Formulir pengajuan langkah demi langkah (Pilih Barang → Isi Identitas → Pembayaran QRIS jika sewa → Konfirmasi).
   - Daftar tracking status peminjaman yang mudah dibaca warga.
3. **Panel Admin (`/admin/*`)**:
   - Layout sidebar minimalis yang bisa dilipat + topbar bersih.
   - Halaman: **Dashboard Ringkas**, **Data Barang**, **Barang Masuk**, **Barang Keluar**, **Kelola Peminjaman & Pengembalian**, **Laporan (Cetak/Export PDF)**, **Analitik Grafik**, dan **Pengaturan**.

### Tahap 6: Pengujian (*Testing & QA*)
1. **Unit & Integration Test Backend**: Menguji transaksi stok, validasi stok tidak cukup, alur approve/reject/verify return, dan otorisasi JWT.
2. **Uji End-to-End (E2E) UI**:
   - Warga mengajukan pinjam/sewa → Admin approve → Stok berkurang → Warga ajukan pengembalian → Admin verifikasi → Stok kembali.
   - Uji tampilan di layar HP (360px) dan desktop (1280px+).

### Tahap 7: Migrasi Data & Deployment
1. Menjalankan skrip migrasi data dari PostgreSQL lama ke skema baru (mengonversi password ke hash `bcrypt` dan gambar jika diperlukan).
2. Menyusun `Dockerfile` / `docker-compose.yml` (PostgreSQL + Backend Go + Static Frontend Vue) dan panduan operasional server.
