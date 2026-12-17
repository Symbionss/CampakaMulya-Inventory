# Inventaris Desa Campaka Mulya

Aplikasi web untuk mengelola inventaris, peminjaman, penyewaan, dan pengembalian barang milik **Desa Campaka Mulya, Kabupaten Bandung**. Warga bisa melihat katalog barang dan mengajukan peminjaman tanpa perlu akun; petugas desa mengelola semuanya lewat panel admin.

## Fitur

**Portal warga** (`/`)
- Katalog barang desa lengkap dengan foto, stok, lokasi, dan tarif sewa
- Pengajuan pinjam atau sewa barang, termasuk unggah bukti bayar QRIS
- Cek status pengajuan dengan memasukkan nomor HP yang dipakai saat mengajukan
- Pengajuan pengembalian barang beserta foto kondisinya

**Panel admin** (`/admin`)
- Dashboard ringkasan dan analitik bulanan
- Kelola data barang serta riwayat stok masuk/keluar
- Setujui atau tolak pengajuan, lalu verifikasi pengembalian
- Laporan yang bisa diunduh dalam format **Excel**, CSV, atau dicetak ke PDF, per bulan, per tahun, atau rentang tanggal tertentu
- Pengaturan nomor WhatsApp admin dan notifikasi pengajuan baru

**Privasi data warga**
- Pengunjung hanya bisa melihat pengajuan miliknya sendiri, berdasarkan nomor HP
- Nomor HP disamarkan (contoh `0812*****890`); alamat, catatan, dan bukti bayar tidak ditampilkan ke publik
- Pengajuan pengembalian hanya diterima jika nomor HP cocok dengan pemohon

Tampilan dibuat responsif untuk HP, tablet, dan laptop 14–16 inci.

## Teknologi

| Bagian | Teknologi |
|---|---|
| Backend | Go 1.23, Chi Router, pgx/v5, bcrypt, JWT |
| Frontend | Vue 3, Vite, Pinia, Vue Router, Tailwind CSS, Lucide Icons, ExcelJS |
| Database | PostgreSQL 16 |
| Deploy | Docker Compose (Nginx untuk frontend) |

## Menjalankan dengan Docker (disarankan)

Butuh [Docker Desktop](https://www.docker.com/products/docker-desktop/).

```bash
cp .env.example .env
docker compose up -d --build
```

Setelah semua container berstatus *healthy*:

| Alamat | Isi |
|---|---|
| http://localhost | Portal warga |
| http://localhost/login | Login panel admin |
| http://localhost/api/health | Cek status backend |

Saat pertama kali jalan, backend otomatis membuat tabel dan mengisi data awal (8 contoh barang dan akun admin).

**Akun admin bawaan:** `admin` / `admin123`

> ⚠️ Sebelum dipakai sungguhan, segera ganti password admin dari panel admin dan ganti `JWT_SECRET` di file `.env` dengan teks acak yang panjang.

Perintah yang sering dipakai:

```bash
docker compose ps                       # lihat status container
docker compose logs -f backend          # lihat log backend
docker compose up -d --build frontend   # terapkan perubahan frontend
docker compose down                     # matikan (data tetap tersimpan)
```

## Menjalankan untuk Pengembangan (tanpa Docker)

Butuh Go 1.23+, Node.js 20+, dan PostgreSQL yang sudah berjalan.

```bash
# 1. Backend (port 8080)
cd backend
cp .env.example .env        # sesuaikan DATABASE_URL
go run ./cmd/migrate-schema -migrations ../database/migrations -with-seed -seed ../database/seeds/001_initial_seed.sql
go run ./cmd/api

# 2. Frontend (port 5173, /api diteruskan ke backend)
cd frontend
npm install
npm run dev
```

## Pengaturan (`.env`)

| Variabel | Keterangan |
|---|---|
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Akun dan nama database PostgreSQL |
| `JWT_SECRET` | Kunci rahasia login admin — **wajib diganti** |
| `JWT_EXPIRY_HOURS` | Lama sesi login admin (jam) |
| `MAX_UPLOAD_MB` | Batas ukuran unggahan foto/bukti bayar |
| `APP_PORT` | Port portal di komputer (bawaan `80`) |
| `RUN_SEED` | Isi data awal saat backend pertama kali jalan |

File `.env` berisi rahasia dan tidak ikut di-commit ke Git.

## Struktur Folder

```
backend/    REST API Go, logika bisnis, tes, dan perintah migrasi
frontend/   Aplikasi Vue (portal warga dan panel admin) serta tes Playwright
database/   Skema, migrasi, dan data awal PostgreSQL
docs/       Dokumentasi alur, API, arsitektur, dan deployment
```

## Pengujian

```bash
# Backend
cd backend && go test ./...

# Tes integrasi butuh database PostgreSQL kosong khusus tes
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/campakamulya_test?sslmode=disable" go test ./...

# Frontend: build dan tes end-to-end (memakai Google Chrome)
cd frontend && npm run build && npm run test:e2e
```

## Dokumentasi Lain

- [Alur Pengerjaan](./docs/ALUR-PENGERJAAN.md)
- [Spesifikasi API](./docs/API-SPEC.md)
- [Arsitektur Backend](./docs/ARSITEKTUR-BACKEND.md)
- [Database & Migrasi](./database/README.md)
- [Deployment ke Server](./docs/DEPLOYMENT.md)

## Tim Pengembang

- Sheren Aulia Azahra
- Kevin Aldrik Jonathan Tandjongga
- Anggel Agustina Gultom

Dikembangkan bersama **Telkom University** dan **Adaptive Network Laboratory**.

Foto contoh barang berasal dari Flickr dan Wikimedia Commons (lisensi CC BY 2.0, CC0, dan domain publik); nama fotografer tercantum pada masing-masing foto di katalog.
