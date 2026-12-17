-- 000003_create_items_table.down.sql
DROP TRIGGER IF EXISTS trg_items_set_updated_at ON items;
DROP TABLE IF EXISTS items;
