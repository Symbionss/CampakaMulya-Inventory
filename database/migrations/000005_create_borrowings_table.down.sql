-- 000005_create_borrowings_table.down.sql
DROP TRIGGER IF EXISTS trg_borrowings_set_updated_at ON borrowings;
DROP TABLE IF EXISTS borrowings;
