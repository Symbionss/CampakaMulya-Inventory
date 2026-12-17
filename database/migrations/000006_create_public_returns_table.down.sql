-- 000006_create_public_returns_table.down.sql
ALTER TABLE borrowings DROP CONSTRAINT IF EXISTS fk_borrowings_linked_return;
DROP TRIGGER IF EXISTS trg_public_returns_set_updated_at ON public_returns;
DROP TABLE IF EXISTS public_returns;
