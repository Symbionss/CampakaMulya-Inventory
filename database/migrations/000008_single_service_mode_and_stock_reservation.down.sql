-- 000008_single_service_mode_and_stock_reservation.down.sql
ALTER TABLE borrowings DROP COLUMN IF EXISTS stock_reserved;

ALTER TABLE items DROP CONSTRAINT IF EXISTS items_service_mode_check;
ALTER TABLE items
    ADD CONSTRAINT items_service_mode_check CHECK (service_mode IN ('borrow', 'rent', 'both'));
