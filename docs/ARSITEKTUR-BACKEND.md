# Arsitektur Backend Go — Inventaris Desa Campaka Mulya (V2)

Dokumen ini menjelaskan struktur modul, alur ketergantungan (*dependency flow*), penanganan transaksi database, dan aturan keamanan untuk layanan backend Golang.

---

## 1. Struktur Folder Backend (`backend/`)

Menggunakan pola **Clean / Layered Architecture** yang sederhana, idiomatis di Go, dan mudah dirawat:

```text
backend/
├── cmd/
│   └── api/
│       └── main.go              # Entry point: load config, init pgxpool, wire dependencies, start HTTP server
├── internal/
│   ├── config/
│   │   └── config.go            # Parsing environment variables (.env)
│   ├── database/
│   │   └── postgres.go          # Inisialisasi pgxpool & helper transaction (WithTx)
│   ├── models/
│   │   ├── user.go
│   │   ├── item.go
│   │   ├── transaction.go
│   │   ├── borrowing.go
│   │   ├── public_return.go
│   │   └── public_config.go
│   ├── repository/              # Akses SQL murni ke PostgreSQL via pgx/v5
│   │   ├── user_repo.go
│   │   ├── item_repo.go
│   │   ├── transaction_repo.go
│   │   ├── borrowing_repo.go
│   │   ├── public_return_repo.go
│   │   └── config_repo.go
│   ├── service/                 # Aturan bisnis, kalkulasi sewa, transaksi stok, notifikasi WA
│   │   ├── auth_service.go
│   │   ├── item_service.go
│   │   ├── transaction_service.go
│   │   ├── borrowing_service.go
│   │   ├── return_service.go
│   │   ├── config_service.go
│   │   └── whatsapp_service.go
│   ├── handler/                 # HTTP handler (validasi input, binding multipart/JSON, panggil service)
│   │   ├── health_handler.go
│   │   ├── auth_handler.go
│   │   ├── item_handler.go
│   │   ├── transaction_handler.go
│   │   ├── borrowing_handler.go
│   │   ├── return_handler.go
│   │   ├── config_handler.go
│   │   └── dashboard_handler.go
│   ├── middleware/
│   │   ├── auth.go              # Validasi JWT & injeksi claims ke context
│   │   ├── cors.go              # Pengaturan CORS untuk frontend Vite / domain produksi
│   │   └── recovery.go          # Panic recovery & request logging terstruktur
│   └── router/
│       └── router.go            # Registrasi seluruh route /api/* dan static /uploads/*
├── pkg/
│   ├── response/
│   │   └── response.go          # Helper JSON envelope standar (Success / Error)
│   └── upload/
│       └── upload.go            # Validasi ekstensi + MIME sniffing & penyimpanan file aman
└── uploads/
    ├── items/
    ├── payments/
    ├── returns/
    └── qris/
```

---

## 2. Aliran Ketergantungan (*Layering Rules*)

```text
HTTP Request
   │
   ▼
[ middleware ]  (CORS, Logger/Recovery, Optional/Required JWT)
   │
   ▼
[ handler ]     (Parse JSON/Multipart, validasi bentuk input, konversi ke DTO service)
   │
   ▼
[ service ]     (Logika bisnis, kalkulasi biaya, orkestrasi transaksi DB, notifikasi WA)
   │
   ▼
[ repository ]  (Query SQL parameterized via pgxpool / pgx.Tx)
   │
   ▼
PostgreSQL
```

Aturan ketat antar lapisan:
1. **`handler`** tidak boleh menulis query SQL dan tidak boleh berisi logika bisnis (seperti menghitung total sewa atau mengurangi stok).
2. **`service`** mengelola batas transaksi database (`txManager.WithTx(ctx, func(tx pgx.Tx) error { ... })`) ketika operasi menyentuh lebih dari satu tabel atau mengubah stok.
3. **`repository`** menerima `DBTX` (interface yang dipenuhi oleh `*pgxpool.Pool` maupun `pgx.Tx`) sehingga query yang sama dapat dijalankan di dalam maupun di luar transaksi.

---

## 3. Penanganan Konkurensi & Integritas Stok

Untuk mencegah *race condition* (misalnya dua admin menyetujui peminjaman barang yang sama secara bersamaan saat stok tinggal 1):

1. Semua mutasi stok (`transactions/in`, `transactions/out`, `borrowings/:id/approve`, `borrowings/:id/verify-return`, `returns-public/:id/verify`) **wajib** berjalan di dalam transaksi database (`BEGIN ... COMMIT`).
2. Baris `items` dikunci terlebih dahulu menggunakan:
   ```sql
   SELECT id, name, stock, price, service_mode
   FROM items
   WHERE id = $1
   FOR UPDATE;
   ```
3. Validasi stok (`stock >= quantity`) dilakukan setelah baris dikunci.
4. Perubahan stok selalu disertai entri pada tabel `transactions` agar riwayat keluar/masuk barang selalu sinkron dengan saldo stok akhir.

---

## 4. State Machine Peminjaman & Pengembalian

### Status `borrowings.status`
```text
pending ──(admin approve)──▶ borrowed ──(admin verify return)──▶ returned
   │
   └──(admin reject)───────▶ rejected
```

### Status `borrowings.return_request_status`
```text
none ──(warga request-return)──▶ pending ──(verify approved)──▶ verified
   ▲                                │
   └────(verify rejected)───────────┴──▶ rejected (bisa ajukan ulang)
```

---

## 5. Keamanan & Penanganan Error

1. **Password**: Hash menggunakan `golang.org/x/crypto/bcrypt` (`DefaultCost`). `password_hash` tidak pernah dimapping ke JSON response (`json:"-"`).
2. **JWT**: Menggunakan `github.com/golang-jwt/jwt/v5` dengan `JWT_SECRET` dari environment. Masa berlaku token standar 24 jam.
3. **Upload File**:
   - Batas ukuran dibaca dari `MAX_UPLOAD_MB` dengan `http.MaxBytesReader`.
   - Validasi tipe konten nyata menggunakan `http.DetectContentType` (hanya `image/jpeg`, `image/png`, `image/webp`) bukan hanya mengandalkan ekstensi nama file.
   - Nama file disimpan menggunakan UUID acak (`<uuid>.<ext>`) untuk mencegah *path traversal* dan bentrokan nama.
4. **Konfigurasi Sensitif**: `whatsapp_api_token` disimpan di database dan tidak pernah diekspos ke endpoint publik (`GET /api/public-config`) maupun respons mentah admin.
5. **Pesan Ramah Pengguna**: Setiap error domain diterjemahkan menjadi pesan bahasa Indonesia yang jelas pada field `message` agar frontend dapat langsung menampilkannya kepada pengguna awam.
