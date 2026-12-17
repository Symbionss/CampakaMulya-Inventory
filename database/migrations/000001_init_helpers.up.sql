-- 000001_init_helpers.up.sql
-- Fungsi helper untuk memperbarui kolom updated_at secara otomatis saat UPDATE.

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
