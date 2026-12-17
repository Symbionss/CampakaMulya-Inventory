-- 001_initial_seed.sql
-- Seeder awal (idempoten): akun admin default, konfigurasi publik awal, dan data barang awal Desa Campaka Mulya.
-- Catatan akun default (development):
--   username : admin
--   password : admin123  (hash bcrypt cost 10: golang.org/x/crypto/bcrypt)
-- Segera ganti password setelah login pertama kali di lingkungan produksi.

BEGIN;

-- 1. Admin default
INSERT INTO users (username, password_hash, role, full_name, email, status, join_date)
VALUES (
    'admin',
    '$2a$10$O3oK5GHhmbNirDIDQMt1GeVH9jGdHfmWMhNcuyubE6Oqo.3ZwzY1C',
    'admin',
    'Administrator Desa Campaka Mulya',
    'admin@campakamulya.desa.id',
    'active',
    CURRENT_DATE
)
ON CONFLICT (username) DO NOTHING;

-- 2. Konfigurasi publik default (single row id = 1)
INSERT INTO public_config (
    id,
    rental_qris_link,
    rental_qris_image_url,
    admin_whatsapp_number,
    whatsapp_api_url,
    whatsapp_api_token,
    whatsapp_message_template
)
VALUES (
    1,
    '',
    '',
    '6281234567890',
    '',
    '',
    'Halo Admin Desa Campaka Mulya, ada pengajuan {borrow_type} baru dari {borrower_name} ({borrower_phone}) untuk barang "{item_name}" sebanyak {quantity} unit. Status: {status}.'
)
ON CONFLICT (id) DO NOTHING;

-- 3. Data barang awal inventaris Desa Campaka Mulya
INSERT INTO items (name, code, category, stock, min_stock, condition, location, price, image_url, service_mode)
VALUES
    ('Tenda Acara Desa (4x6m)', 'INV-CMG-001', 'Sarana Acara', 4, 1, 'Baik', 'Gudang Balai Desa', 75000.00, NULL, 'rent'),
    ('Kursi Lipat Stainless', 'INV-CMG-002', 'Perabotan', 100, 20, 'Baik', 'Gudang Balai Desa', 2500.00, NULL, 'both'),
    ('Meja Rapat Kayu', 'INV-CMG-003', 'Perabotan', 12, 2, 'Baik', 'Aula Desa', 15000.00, NULL, 'both'),
    ('Sound System Portable + Mic Wireless', 'INV-CMG-004', 'Elektronik', 3, 1, 'Baik', 'Ruang Sekdes', 50000.00, NULL, 'rent'),
    ('Proyektor LCD & Layar Tripod', 'INV-CMG-005', 'Elektronik', 2, 1, 'Baik', 'Ruang Sekdes', 0.00, NULL, 'borrow'),
    ('Genset Portable 3000W', 'INV-CMG-006', 'Peralatan Teknis', 2, 1, 'Baik', 'Gudang Belakang', 100000.00, NULL, 'rent'),
    ('Terpal Plastik Besar (6x8m)', 'INV-CMG-007', 'Sarana Acara', 6, 2, 'Baik', 'Gudang Balai Desa', 0.00, NULL, 'borrow'),
    ('Kotak P3K & Tandu Lipat', 'INV-CMG-008', 'Kesehatan & Sosial', 3, 1, 'Baik', 'Posko Siaga Desa', 0.00, NULL, 'borrow')
ON CONFLICT (code) DO NOTHING;

-- 4. Catatan transaksi stok awal (hanya dijalankan jika tabel transactions masih kosong)
INSERT INTO transactions (item_id, item_name, type, quantity, date, user_id, user_name, notes, total_price)
SELECT
    i.id,
    i.name,
    'in',
    i.stock,
    NOW(),
    u.id,
    u.full_name,
    'Stok awal inventaris Desa Campaka Mulya (seeder)',
    0.00
FROM items i
CROSS JOIN LATERAL (
    SELECT id, full_name FROM users WHERE username = 'admin' LIMIT 1
) u
WHERE i.stock > 0
  AND NOT EXISTS (SELECT 1 FROM transactions LIMIT 1);

COMMIT;
