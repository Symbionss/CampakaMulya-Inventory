# Spesifikasi Kontrak API — Inventaris Desa Campaka Mulya (V2)

Dokumen ini mendefinisikan kontrak REST API antara Frontend (Vue 3) dan Backend (Golang) untuk sistem inventaris, peminjaman, penyewaan, dan pengembalian barang Desa Campaka Mulya.

---

## 1. Konvensi Umum

- **Base URL**: `/api` (pengembangan lokal: `http://localhost:8080/api`)
- **Static Upload URL**: `/uploads/{subdir}/{filename}` (`items`, `payments`, `returns`, `qris`)
- **Format Waktu**:
  - Timestamp (`*_at`, `date`, `submitted_at`): ISO-8601 / RFC3339 (contoh: `2026-12-11T08:30:00Z`)
  - Tanggal (`join_date`, `requested_borrow_date`, `borrow_date`, `expected_return`, `return_date`): `YYYY-MM-DD`
- **Otentikasi**: JWT Bearer Token pada header:
  ```http
  Authorization: Bearer <token>
  ```
- **Validasi Upload File**:
  - Ekstensi & MIME diizinkan: `.jpg`, `.jpeg`, `.png`, `.webp`
  - Ukuran maksimum: `MAX_UPLOAD_MB` (default `5` MB)

### Format Respons Standar

**Sukses (`200 OK` / `201 Created`)**:
```json
{
  "success": true,
  "message": "Data berhasil dimuat.",
  "data": {},
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 100
  }
}
```
> Field `meta` bersifat opsional (disertakan pada endpoint daftar berhalaman).

**Gagal (`4xx` / `5xx`)**:
```json
{
  "success": false,
  "message": "Stok barang tidak mencukupi. Tersisa 2 unit.",
  "error": {
    "code": "INSUFFICIENT_STOCK",
    "details": {}
  }
}
```

### Kode Error Standar
| HTTP Status | `error.code` | Keterangan |
|---|---|---|
| `400` | `VALIDATION_ERROR` | Input tidak valid atau field wajib kosong |
| `400` | `INVALID_FILE_TYPE` | Format gambar bukan JPG/JPEG/PNG/WEBP |
| `401` | `UNAUTHORIZED` | Token tidak ada, tidak valid, atau kedaluwarsa |
| `401` | `INVALID_CREDENTIALS` | Username atau password salah |
| `403` | `FORBIDDEN` | Akun tidak aktif atau tidak memiliki hak akses |
| `404` | `NOT_FOUND` | Data tidak ditemukan |
| `409` | `DUPLICATE_CODE` | Kode barang atau username sudah digunakan |
| `409` | `INSUFFICIENT_STOCK` | Stok tidak mencukupi untuk transaksi/approval |
| `409` | `INVALID_STATE_TRANSITION` | Perubahan status tidak valid (mis. sudah di-approve/reject) |
| `413` | `FILE_TOO_LARGE` | Ukuran file melebihi batas `MAX_UPLOAD_MB` |
| `500` | `INTERNAL_ERROR` | Kesalahan internal server |

---

## 2. Endpoint Publik (Tanpa Login)

### 2.1 Cek Kesehatan Server
`GET /api/health`

**Response `200 OK`**:
```json
{
  "success": true,
  "message": "Server berjalan normal.",
  "data": {
    "status": "ok",
    "database": "connected",
    "timestamp": "2026-12-11T08:30:00Z"
  }
}
```
> Jika PostgreSQL tidak dapat dihubungi, kembalikan `503 Service Unavailable`.

---

### 2.2 Konfigurasi Publik (QRIS & Kontak WA)
`GET /api/public-config`

> **Keamanan**: Endpoint publik **tidak boleh** mengembalikan `whatsapp_api_url`, `whatsapp_api_token`, atau `whatsapp_message_template`.

**Response `200 OK`**:
```json
{
  "success": true,
  "message": "Konfigurasi publik berhasil diambil.",
  "data": {
    "rental_qris_link": "https://qris.example.com/campakamulya",
    "rental_qris_image_url": "/uploads/qris/qris-desa.png",
    "admin_whatsapp_number": "6281234567890"
  }
}
```

---

### 2.3 Katalog Barang Publik
`GET /api/items`

**Query Parameters (Opsional)**:
- `search` (string): Cari berdasarkan nama atau kode barang
- `category` (string): Filter kategori
- `service_mode` (`all` | `borrow` | `rent`)
- `available_only` (`true` | `false`): Jika `true`, hanya tampilkan `stock > 0`
- `page` (int, default `1`), `limit` (int, default `50`)

**Response `200 OK`**:
```json
{
  "success": true,
  "message": "Daftar barang berhasil diambil.",
  "data": [
    {
      "id": 1,
      "name": "Tenda Acara Desa (4x6m)",
      "code": "INV-CMG-001",
      "category": "Sarana Acara",
      "stock": 4,
      "min_stock": 1,
      "condition": "Baik",
      "location": "Gudang Balai Desa",
      "price": 75000,
      "image_url": "/uploads/items/tenda.jpg",
      "service_mode": "rent",
      "borrowed_quantity": 0,
      "created_at": "2026-12-11T08:00:00Z",
      "updated_at": "2026-12-11T08:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 50,
    "total": 8
  }
}
```

`GET /api/items/:id` — Mengambil detail satu barang berdasarkan `id`.

---

### 2.4 Tracking Peminjaman & Penyewaan Publik
`GET /api/borrowings`

**Akses publik (tanpa JWT Admin)** wajib menyertakan `phone`:
- `phone` (string): Nomor HP/WhatsApp pemohon, minimal 9 digit. Format `0812…`, `62812…`, dan `+62 812-…` dianggap sama. Hanya pengajuan milik nomor ini yang dikembalikan. Tanpa `phone`, server membalas `400 Validation`.

Admin (dengan JWT) boleh mengosongkan `phone` untuk melihat semua pengajuan, atau mengisinya sebagai filter.

**Query Parameters lain (Opsional)**:
- `search` (string): Cari nama peminjam, nama barang, atau nomor HP
- `status` (`pending` | `approved` | `borrowed` | `returned` | `rejected` | `cancelled`)
- `borrow_type` (`peminjaman` | `penyewaan`)
- `include_hidden` (`true` | `false`): **Hanya berlaku jika token JWT Admin valid**; akses publik selalu mengecualikan baris dengan `hidden_from_tracking_at IS NOT NULL`.
- `page` (int, default `1`), `limit` (int, default `20`)

**Response `200 OK`**:
```json
{
  "success": true,
  "message": "Daftar pengajuan berhasil diambil.",
  "data": [
    {
      "id": 12,
      "borrow_type": "penyewaan",
      "item_id": 1,
      "item_name": "Tenda Acara Desa (4x6m)",
      "borrower_name": "Budi Santoso",
      "borrower_phone": "08123456789",
      "borrower_address": "Dusun Krajan RT 02/RW 01",
      "quantity": 1,
      "status": "pending",
      "notes": "Untuk acara syukuran keluarga",
      "submitted_at": "2026-12-11T08:15:00Z",
      "requested_borrow_date": "2026-12-15",
      "approved_at": null,
      "borrow_date": null,
      "expected_return": "2026-12-17",
      "return_date": null,
      "duration_days": 2,
      "rental_duration_days": 2,
      "rental_total_price": 150000,
      "linked_return_id": null,
      "return_request_status": "none",
      "return_requested_at": null,
      "return_verified_at": null,
      "return_verified_by": null,
      "return_photo_url": null,
      "condition_on_return": null,
      "return_notes": "",
      "payment_proof_url": "/uploads/payments/bukti-12.jpg",
      "payment_proof_name": "bukti-transfer.jpg",
      "payment_status": "paid",
      "whatsapp_status": "sent",
      "hidden_from_tracking_at": null,
      "created_at": "2026-12-11T08:15:00Z",
      "updated_at": "2026-12-11T08:15:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 1
  }
}
```
> Contoh di atas adalah respons untuk Admin. Untuk akses publik, data pribadi disamarkan atau dikosongkan: `borrower_phone` disamarkan (mis. `"0812*****789"`), sedangkan `borrower_address`, `notes`, `return_notes` menjadi `""`, dan `payment_proof_url`, `payment_proof_name`, `return_photo_url`, `return_verified_by`, `whatsapp_response` menjadi `null`/tidak disertakan.

---

### 2.5 Ajukan Peminjaman atau Penyewaan
`POST /api/borrowings`

**Content-Type**: `multipart/form-data`

| Field | Tipe | Wajib | Keterangan |
|---|---|---|---|
| `borrow_type` | string | Ya | `'peminjaman'` atau `'penyewaan'` |
| `item_id` | integer | Ya | ID barang dari tabel `items` |
| `borrower_name` | string | Ya | Nama lengkap warga |
| `borrower_phone` | string | Ya | Nomor HP/WhatsApp aktif |
| `borrower_address` | string | Tidak | Alamat lengkap (RT/RW/Dusun) |
| `quantity` | integer | Ya | Minimal `1`, tidak boleh melebihi `items.stock` |
| `requested_borrow_date` | string | Ya | Format `YYYY-MM-DD`, tidak boleh sebelum hari ini (WIB) |
| `duration_days` | integer | Kondisional | Wajib jika `borrow_type = 'peminjaman'` (`>= 1`) |
| `rental_duration_days` | integer | Kondisional | Wajib jika `borrow_type = 'penyewaan'` (`>= 1`) |
| `notes` | string | Tidak | Keperluan peminjaman/sewa |
| `payment_proof` | file | Tidak | Bukti bayar QRIS (JPG/PNG/WEBP, maks `MAX_UPLOAD_MB`) |

**Aturan Bisnis**:
1. Validasi kesesuaian `borrow_type` terhadap `items.service_mode` (`borrow` ↔ `peminjaman`, `rent` ↔ `penyewaan`). Satu barang hanya punya satu layanan.
2. Hitung `rental_total_price` di server (`items.price * quantity * rental_duration_days` untuk `penyewaan`, `0` untuk `peminjaman`).
3. Simpan data dengan `status = 'pending'` dan **langsung kurangi stok** (`stock_reserved = true`), supaya barang yang masih berupa request tidak bisa diajukan orang lain melebihi stok. Jika pengajuan ditolak, stok dikembalikan; saat disetujui stok tidak dipotong lagi.
4. Kirim notifikasi WhatsApp ke `admin_whatsapp_number` (kegagalan gateway WA tidak menggagalkan pengajuan; status dicatat di `whatsapp_status` & `whatsapp_response`).
5. Per nomor HP maksimal `MAX_PENDING_PER_PHONE` (5) pengajuan pending dan `MAX_DAILY_REQUESTS_PER_PHONE` (10) pengajuan per 24 jam. Lebih dari itu ditolak `429 REQUEST_LIMIT_REACHED`.
6. Pengajuan yang tetap `pending` lebih dari `PENDING_EXPIRY_DAYS` (3) hari otomatis menjadi `cancelled` dan stoknya kembali (diperiksa tiap jam). Sewa yang sudah mengunggah bukti bayar tidak dibatalkan otomatis.

**Response `201 Created`**: Objek `borrowing` yang baru dibuat.

---

### 2.6 Ajukan Pengembalian dari Tracking Peminjaman
`POST /api/borrowings/:id/request-return`

**Content-Type**: `multipart/form-data`

| Field | Tipe | Wajib | Keterangan |
|---|---|---|---|
| `borrower_phone` | string | Ya | Nomor HP pemohon; harus sama dengan nomor saat pengajuan, jika tidak server membalas `404` |
| `condition_on_return` | string | Ya | Contoh: `'Baik'`, `'Rusak Ringan'`, `'Rusak Berat'` |
| `return_notes` | string | Tidak | Catatan kondisi barang saat dikembalikan |
| `return_photo` | file | Tidak | Foto kondisi barang (JPG/PNG/WEBP) |

**Aturan Bisnis**:
1. `borrowing` harus berstatus `'borrowed'` (atau `'approved'`) dan `return_request_status` bukan `'pending'` atau `'verified'`.
2. Mengubah `borrowings.return_request_status = 'pending'`, `return_requested_at = NOW()`, menyimpan `return_photo_url`, `condition_on_return`, `return_notes`.
3. Membuat baris baru di `public_returns` (`type = 'linked'`, `status = 'pending'`) dan menautkan `borrowings.linked_return_id`.

**Response `200 OK`**: Objek `borrowing` terbaru.

---

### 2.7 Ajukan Pengembalian Mandiri (Publik)
`POST /api/returns-public`

**Content-Type**: `multipart/form-data`

| Field | Tipe | Wajib | Keterangan |
|---|---|---|---|
| `borrowing_id` | integer | Tidak | Jika diisi, otomatis ditautkan ke pengajuan terkait |
| `item_id` | integer | Kondisional | Wajib jika `borrowing_id` kosong |
| `borrow_type` | string | Ya | `'peminjaman'` atau `'penyewaan'` |
| `returner_name` | string | Ya | Nama pengembali |
| `returner_phone` | string | Ya | Nomor HP pengembali |
| `condition_on_return` | string | Ya | Kondisi barang saat dikembalikan |
| `return_notes` | string | Tidak | Catatan tambahan |
| `return_photo` | file | Tidak | Foto kondisi barang (JPG/PNG/WEBP) |

**Response `201 Created`**: Objek `public_return` yang baru dibuat.

---

## 3. Endpoint Auth & Admin (Memerlukan JWT Middleware)

> Kecuali `POST /api/auth/login`, seluruh endpoint di bawah wajib menyertakan header `Authorization: Bearer <token>`.

### 3.1 Autentikasi

#### Login Admin
`POST /api/auth/login` *(Publik)*

**Request Body (`application/json`)**:
```json
{
  "username": "admin",
  "password": "password_anda"
}
```

**Response `200 OK`**:
```json
{
  "success": true,
  "message": "Login berhasil.",
  "data": {
    "token": "<jwt_token>",
    "user": {
      "id": 1,
      "username": "admin",
      "role": "admin",
      "full_name": "Administrator Desa Campaka Mulya",
      "email": "admin@campakamulya.desa.id",
      "status": "active",
      "join_date": "2026-12-11"
    }
  }
}
```

#### Profil Pengguna Saat Ini
`GET /api/auth/me`

**Response `200 OK`**: Data user yang sedang login (tanpa `password_hash`).

#### Ganti Password
`POST /api/auth/change-password`

**Request Body (`application/json`)**:
```json
{
  "current_password": "password_lama",
  "new_password": "password_baru_minimal_6_karakter"
}
```
**Response `200 OK`**: Konfirmasi password berhasil diperbarui.

---

### 3.2 Master Barang (`items`)

#### Tambah Barang
`POST /api/items`

**Content-Type**: `multipart/form-data` (mendukung `application/json` jika tanpa file gambar)

| Field | Tipe | Wajib | Keterangan |
|---|---|---|---|
| `name` | string | Ya | Nama barang |
| `code` | string | Ya | Kode unik barang (contoh: `INV-CMG-009`) |
| `category` | string | Ya | Kategori barang |
| `stock` | integer | Ya | Stok awal (`>= 0`); jika `> 0` otomatis tercatat sebagai transaksi `in` "Stok awal barang baru" |
| `min_stock` | integer | Tidak | Batas stok menipis (`>= 0`, default `0`) |
| `condition` | string | Tidak | Default `'Baik'` |
| `location` | string | Tidak | Lokasi penyimpanan |
| `price` | number | Tidak | Harga sewa/hari. Wajib `> 0` jika `service_mode` `'rent'`; selalu `0` untuk `'borrow'` |
| `service_mode` | string | Ya | `'borrow'` (pinjam) atau `'rent'` (sewa) |
| `image` | file | Tidak | Foto barang (JPG/PNG/WEBP) |

**Response `201 Created`**: Objek `item` yang baru dibuat.

#### Ubah Barang
`PUT /api/items/:id`

Field sama dengan `POST /api/items`, dengan perbedaan:

- `stock` **diabaikan**. Stok hanya berubah lewat Barang Masuk/Keluar, peminjaman, dan pengembalian supaya setiap perubahan tercatat di riwayat transaksi.
- `remove_image` (boolean, opsional): `true` untuk menghapus foto barang. Diabaikan jika file `image` baru ikut dikirim.

Jika foto diganti atau dihapus, file lama pada `uploads/items/` dibersihkan setelah pembaruan berhasil.

**Response `200 OK`**: Objek `item` terbaru.

#### Hapus Barang
`DELETE /api/items/:id`

- Ditolak (`409 Conflict`) jika masih terdapat `borrowings` aktif (`pending`, `approved`, `borrowed`).
- Jika aman, baris dihapus (FK pada `transactions` & `borrowings` historis otomatis `SET NULL` dengan mempertahankan snapshot `item_name`).

**Response `200 OK`**: Konfirmasi penghapusan.

---

### 3.3 Transaksi Stok (`transactions`)

#### Daftar Riwayat Transaksi
`GET /api/transactions`

**Query Parameters**: `type` (`in` | `out`), `item_id`, `date_from` (`YYYY-MM-DD`), `date_to` (`YYYY-MM-DD`), `search`, `page`, `limit`.

**Response `200 OK`**: Daftar objek `transaction` beserta `meta` pagination.

#### Catat Barang Masuk
`POST /api/transactions/in`

**Request Body (`application/json`)**:
```json
{
  "item_id": 2,
  "quantity": 10,
  "date": "2026-12-11T10:00:00Z",
  "notes": "Pengadaan tambahan APBDes",
  "total_price": 1500000
}
```
**Efek Transaksional (`BEGIN ... SELECT FOR UPDATE ... COMMIT`)**:
1. Tambah `items.stock += quantity`.
2. Simpan baris baru di `transactions` (`type = 'in'`).

**Response `201 Created`**: Objek `transaction` dan `item.stock` terbaru.

#### Catat Barang Keluar
`POST /api/transactions/out`

**Request Body (`application/json`)**: Sama seperti `/transactions/in`.

**Efek Transaksional (`BEGIN ... SELECT FOR UPDATE ... COMMIT`)**:
1. Jika `items.stock < quantity`, rollback dan kembalikan `409 Conflict` (`INSUFFICIENT_STOCK`).
2. Kurangi `items.stock -= quantity`.
3. Simpan baris baru di `transactions` (`type = 'out'`).

**Response `201 Created`**: Objek `transaction` dan `item.stock` terbaru.

---

### 3.4 Persetujuan Peminjaman, Penolakan & Verifikasi Pengembalian

#### Setujui Peminjaman / Sewa
`PATCH /api/borrowings/:id/approve`

**Request Body (`application/json`, opsional)**:
```json
{
  "borrow_date": "2026-12-11",
  "notes": "Barang sudah diambil di Balai Desa"
}
```
**Efek Transaksional (`BEGIN ... SELECT FOR UPDATE ... COMMIT`)**:
1. Pastikan `borrowing.status == 'pending'`.
2. Kunci baris `items` terkait; jika `items.stock < borrowing.quantity`, kembalikan `409 INSUFFICIENT_STOCK`.
3. Kurangi `items.stock -= borrowing.quantity` hanya jika stok belum dipotong saat pengajuan dibuat (`stock_reserved = false`).
4. Update `borrowing.status = 'borrowed'`, `approved_at = NOW()`, `borrow_date` (jika tidak dikirim: `requested_borrow_date`, atau hari ini bila tanggal itu sudah lewat), dan hitung ulang `expected_return`. Jika `penyewaan`, set `payment_status = 'verified'`.
5. Catat transaksi `out` di tabel `transactions` sebagai audit trail.

**Response `200 OK`**: Objek `borrowing` terbaru.

#### Tolak Peminjaman / Sewa
`PATCH /api/borrowings/:id/reject`

**Request Body (`application/json`, opsional)**:
```json
{
  "notes": "Barang sedang digunakan untuk kegiatan resmi desa."
}
```
**Efek**:
- Pastikan `borrowing.status == 'pending'`.
- Ubah `status = 'rejected'` (dan `payment_status = 'rejected'` jika `penyewaan`). Stok tidak berubah.

**Response `200 OK`**: Objek `borrowing` terbaru.

#### Sembunyikan dari Tracking Publik
`PATCH /api/borrowings/:id/hide-from-tracking`

**Efek**: Set `hidden_from_tracking_at = NOW()` agar entri tidak tampil di portal tracking warga, namun tetap tersimpan di database untuk arsip admin.

**Response `200 OK`**: Objek `borrowing` terbaru.

#### Verifikasi Pengembalian dari Data Peminjaman
`POST /api/borrowings/:id/verify-return`

**Request Body (`application/json`)**:
```json
{
  "approved": true,
  "condition_on_return": "Baik",
  "return_notes": "Barang lengkap dan bersih"
}
```
**Efek Transaksional (`BEGIN ... SELECT FOR UPDATE ... COMMIT`)**:
- Pastikan `borrowing.status IN ('approved', 'borrowed')`.
- Jika `approved = true`:
  1. Update `borrowing.status = 'returned'`, `return_date = CURRENT_DATE`, `return_request_status = 'verified'`, `return_verified_at = NOW()`, `return_verified_by = admin.full_name`.
  2. Kembalikan stok: `items.stock += borrowing.quantity` (jika `item_id` masih ada).
  3. Catat transaksi `in` pada `transactions`.
  4. Jika `linked_return_id` ada, update `public_returns.status = 'verified'`, `verified_at = NOW()`, `verified_by = admin.full_name`.
- Jika `approved = false`:
  1. Set `borrowing.return_request_status = 'rejected'` (status tetap `'borrowed'` agar warga dapat mengajukan ulang).
  2. Jika `linked_return_id` ada, update `public_returns.status = 'rejected'`.

**Response `200 OK`**: Objek `borrowing` terbaru.

---

### 3.5 Kelola Pengajuan Pengembalian Publik

#### Daftar Pengembalian Publik
`GET /api/returns-public`

**Query Parameters**: `status` (`pending` | `verified` | `rejected`), `search`, `page`, `limit`.

**Response `200 OK`**: Daftar objek `public_returns` + `meta` pagination.

#### Verifikasi Pengembalian Publik
`POST /api/returns-public/:id/verify`

**Request Body (`application/json`)**:
```json
{
  "approved": true,
  "condition_on_return": "Baik",
  "return_notes": "Sudah dicek petugas",
  "quantity": 1
}
```
**Efek Transaksional**:
- Pastikan `public_returns.status == 'pending'`.
- Jika terhubung ke `borrowing_id`: jalankan alur sinkronisasi yang sama dengan `POST /api/borrowings/:id/verify-return`.
- Jika pengembalian mandiri (`borrowing_id == null`) dan `approved = true`: jika `item_id` tersedia dan `quantity > 0`, tambahkan `items.stock += quantity` dan catat transaksi `in`.
- Pengembalian mandiri ditolak (`409`) agar stok tidak bertambah dua kali, jika nomor HP masih punya peminjaman aktif untuk barang itu (`ACTIVE_BORROWING_EXISTS`) atau `quantity` melebihi unit yang tercatat sedang keluar (`RETURN_EXCEEDS_OUTSTANDING`).

**Response `200 OK`**: Objek `public_return` terbaru.

---

### 3.6 Pengaturan QRIS & Gateway WhatsApp

#### Ambil Konfigurasi Lengkap (Admin)
`GET /api/admin/public-config`

**Response `200 OK`**:
```json
{
  "success": true,
  "message": "Pengaturan berhasil diambil.",
  "data": {
    "id": 1,
    "rental_qris_link": "https://qris.example.com/campakamulya",
    "rental_qris_image_url": "/uploads/qris/qris-desa.png",
    "admin_whatsapp_number": "6281234567890",
    "whatsapp_api_url": "https://api.fonnte.com/send",
    "whatsapp_api_token_configured": true,
    "whatsapp_message_template": "Halo Admin Desa Campaka Mulya, ..."
  }
}
```
> `whatsapp_api_token` tidak dikembalikan secara penuh ke client; cukup indikator `whatsapp_api_token_configured` (boolean).

#### Perbarui Konfigurasi
`PUT /api/public-config`

**Content-Type**: `multipart/form-data` (mendukung `application/json`)

| Field | Tipe | Wajib | Keterangan |
|---|---|---|---|
| `rental_qris_link` | string | Tidak | URL/teks QRIS |
| `rental_qris_image` | file | Tidak | Upload gambar QRIS baru (JPG/PNG/WEBP) |
| `admin_whatsapp_number` | string | Tidak | Nomor WA tujuan notifikasi (format `628...`) |
| `whatsapp_api_url` | string | Tidak | Endpoint gateway WA |
| `whatsapp_api_token` | string | Tidak | Token baru (jika kosong, pertahankan token lama) |
| `whatsapp_message_template` | string | Tidak | Template pesan dengan placeholder `{borrow_type}`, `{borrower_name}`, `{borrower_phone}`, `{item_name}`, `{quantity}`, `{status}` |

**Response `200 OK`**: Data konfigurasi terbaru (dengan `whatsapp_api_token_configured`).

---

### 3.7 Endpoint Pendukung Dashboard & Laporan Admin (Tahap 5)

`GET /api/dashboard/summary` *(JWT)*
- Mengembalikan ringkasan untuk halaman Dashboard & Analitik:
  - Total jenis barang, total unit stok, daftar barang dengan `stock <= min_stock`
  - Jumlah pengajuan `pending`, sedang dipinjam (`borrowed`), dan total transaksi bulan berjalan
  - Total pendapatan sewa terverifikasi dan data grafik per bulan/kategori.
