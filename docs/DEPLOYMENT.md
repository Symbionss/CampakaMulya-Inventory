# Panduan Operasional Server, Migrasi Data & Deployment

Dokumen ini menjelaskan cara menjalankan sistem Inventaris Barang Desa Campaka Mulya (V2) di server produksi menggunakan Docker Compose serta cara memigrasi data dari database PostgreSQL lama.

---

## 1. Persiapan Environment Produksi

Salin contoh konfigurasi dan sesuaikan nilainya sebelum menjalankan layanan:

```bash
cp .env.example .env
```

Variabel penting yang **wajib** diubah di lingkungan produksi (`.env`):
- `POSTGRES_PASSWORD`: Gunakan kata sandi database yang kuat.
- `JWT_SECRET`: Isi dengan string acak minimal 32 karakter (contoh: `openssl rand -hex 32`).
- `CORS_ALLOWED_ORIGINS`: Domain resmi portal (contoh: `https://inventaris.campakamulya.desa.id`).
- `RUN_SEED`: Set `true` saat instalasi awal baru agar akun `admin` default & data awal terisi. Seeder hanya berjalan pada database kosong (set `false` jika memigrasi data lama).

---

## 2. Menjalankan Aplikasi dengan Docker Compose

Jalankan seluruh stack (**PostgreSQL + Backend Go + Static Frontend Nginx**):

```bash
docker compose up -d --build
```

Verifikasi status kontainer dan kesehatan server:

```bash
docker compose ps
curl http://localhost/api/health
```

> **Login Awal (jika `RUN_SEED=true`)**: `username: admin`, `password: admin123`. Segera ubah password melalui menu **Ganti Password** di panel admin setelah login pertama kali.

---

## 3. Migrasi Data dari PostgreSQL Lama

Tersedia tool CLI `migrate-legacy` di `backend/cmd/migrate-legacy` untuk memindahkan data `users`, `items`, `transactions`, `borrowings`, `public_returns`, dan `public_config` dari database lama ke skema baru, termasuk:
- Mengonversi password lama yang belum berbentuk hash `bcrypt` menjadi hash `bcrypt`.
- Mengekstrak gambar base64 (`data:image/...`) menjadi file statis aman di `UPLOAD_DIR` dan memperbarui URL-nya menjadi `/uploads/...`.
- Menyelaraskan nilai sequence `id` PostgreSQL (`setval`).

### Menjalankan Simulasi (*Dry Run*)
Jalankan dari folder `backend/`:

```bash
OLD_DATABASE_URL="postgres://user:pass@host-lama:5432/db_lama?sslmode=disable" \
DATABASE_URL="postgres://postgres:postgres@localhost:5432/inventory_campakamulya_v2?sslmode=disable" \
go run ./cmd/migrate-legacy -dry-run
```

### Menjalankan Migrasi Penuh
1. Pastikan migrasi skema sudah diterapkan (`go run ./cmd/migrate-schema`).
2. Jalankan migrasi data tanpa `-dry-run`:

```bash
OLD_DATABASE_URL="postgres://user:pass@host-lama:5432/db_lama?sslmode=disable" \
DATABASE_URL="postgres://postgres:postgres@localhost:5432/inventory_campakamulya_v2?sslmode=disable" \
go run ./cmd/migrate-legacy
```

Jika menggunakan Docker container `backend`:

```bash
docker compose exec backend /app/migrate-legacy -old-db "postgres://user:pass@host-lama:5432/db_lama?sslmode=disable"
```

---

## 4. Backup & Pemulihan Rutin

### Backup Database PostgreSQL
```bash
docker compose exec -T postgres pg_dump -U postgres inventory_campakamulya_v2 > backup_$(date +%Y%m%d).sql
```

### Backup Folder Gambar Upload (`backend_uploads`)
```bash
docker run --rm -v campakamulya-inventory_backend_uploads:/data -v "$(pwd)":/backup alpine \
  tar czf /backup/uploads_$(date +%Y%m%d).tar.gz -C /data .
```

### Melihat Log Server
```bash
docker compose logs -f backend
docker compose logs -f frontend
```
