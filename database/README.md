# Database PostgreSQL — Inventaris Desa Campaka Mulya (V2)

Direktori ini berisi skema migrasi PostgreSQL dan data awal (*seeder*) untuk aplikasi inventaris, peminjaman, penyewaan, dan pengembalian barang Desa Campaka Mulya.

## Struktur Direktori

```text
database/
├── migrations/
│   ├── 000001_init_helpers.up.sql
│   ├── 000001_init_helpers.down.sql
│   ├── 000002_create_users_table.up.sql
│   ├── 000002_create_users_table.down.sql
│   ├── 000003_create_items_table.up.sql
│   ├── 000003_create_items_table.down.sql
│   ├── 000004_create_transactions_table.up.sql
│   ├── 000004_create_transactions_table.down.sql
│   ├── 000005_create_borrowings_table.up.sql
│   ├── 000005_create_borrowings_table.down.sql
│   ├── 000006_create_public_returns_table.up.sql
│   ├── 000006_create_public_returns_table.down.sql
│   ├── 000007_create_public_config_table.up.sql
│   └── 000007_create_public_config_table.down.sql
├── seeds/
│   └── 001_initial_seed.sql
└── README.md
```

## Ringkasan Skema Tabel

1. **`users`** — Akun admin/petugas pengelola inventaris (`password_hash` menggunakan `bcrypt`).
2. **`items`** — Master barang desa beserta stok, stok minimum, lokasi, harga sewa, URL foto, dan `service_mode` (`borrow` atau `rent`, satu barang satu layanan).
3. **`transactions`** — Catatan histori barang masuk (`in`) dan keluar (`out`).
4. **`borrowings`** — Pengajuan peminjaman/penyewaan warga, status persetujuan, status pembayaran QRIS, notifikasi WhatsApp, serta status pelacakan publik.
5. **`public_returns`** — Pengajuan pengembalian barang dari portal publik (terkait pengajuan maupun pengembalian mandiri) beserta foto kondisi barang.
6. **`public_config`** — Pengaturan publik tunggal (`id = 1`) untuk informasi QRIS dan gateway WhatsApp admin.

## Cara Menjalankan Migrasi & Seeder

### Menggunakan `psql`
Jalankan seluruh file `*.up.sql` secara berurutan lalu jalankan seeder:

```bash
# 1. Buat database (jika belum ada)
createdb -U postgres inventory_campakamulya_v2

# 2. Jalankan migrasi naik (up) secara berurutan
for f in database/migrations/*.up.sql; do
  psql -U postgres -d inventory_campakamulya_v2 -v ON_ERROR_STOP=1 -f "$f"
done

# 3. Jalankan seeder awal
psql -U postgres -d inventory_campakamulya_v2 -v ON_ERROR_STOP=1 -f database/seeds/001_initial_seed.sql
```

### Menggunakan PowerShell (Windows)

```powershell
Get-ChildItem database\migrations\*.up.sql | Sort-Object Name | ForEach-Object {
    psql -U postgres -d inventory_campakamulya_v2 -v ON_ERROR_STOP=1 -f $_.FullName
}
psql -U postgres -d inventory_campakamulya_v2 -v ON_ERROR_STOP=1 -f database\seeds\001_initial_seed.sql
```

### Menggunakan `golang-migrate`

```bash
migrate -path database/migrations -database "postgres://postgres:postgres@localhost:5432/inventory_campakamulya_v2?sslmode=disable" up
```

## Akun Admin Default (Development)

- **Username**: `admin`
- **Password**: `admin123`

> **Penting:** Segera ubah password akun `admin` setelah deployment atau login pertama kali melalui endpoint/halaman ganti password.
