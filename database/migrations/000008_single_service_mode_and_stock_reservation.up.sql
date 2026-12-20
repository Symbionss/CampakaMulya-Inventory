-- 000008_single_service_mode_and_stock_reservation.up.sql
-- 1) Satu barang hanya punya satu layanan: pinjam ('borrow') ATAU sewa ('rent').
--    Barang lama yang masih 'both' dipindah: punya harga sewa -> 'rent', gratis -> 'borrow'.
UPDATE items
SET service_mode = CASE WHEN price > 0 THEN 'rent' ELSE 'borrow' END
WHERE service_mode NOT IN ('borrow', 'rent');

ALTER TABLE items DROP CONSTRAINT IF EXISTS items_service_mode_check;
ALTER TABLE items
    ADD CONSTRAINT items_service_mode_check CHECK (service_mode IN ('borrow', 'rent'));

-- 2) Stok dipotong sejak pengajuan masih request (pending).
--    stock_reserved = TRUE berarti stok untuk pengajuan ini sudah dikurangi.
--    Pengajuan lama tetap FALSE sehingga stoknya baru dipotong saat disetujui.
ALTER TABLE borrowings
    ADD COLUMN IF NOT EXISTS stock_reserved BOOLEAN NOT NULL DEFAULT FALSE;
