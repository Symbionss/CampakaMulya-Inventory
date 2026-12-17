-- 000003_create_items_table.up.sql
-- Tabel master barang inventaris desa.

CREATE TABLE IF NOT EXISTS items (
    id           BIGSERIAL PRIMARY KEY,
    name         VARCHAR(200) NOT NULL,
    code         VARCHAR(100) NOT NULL UNIQUE,
    category     VARCHAR(100) NOT NULL DEFAULT 'Umum',
    stock        INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    min_stock    INTEGER NOT NULL DEFAULT 0 CHECK (min_stock >= 0),
    condition    VARCHAR(50) NOT NULL DEFAULT 'Baik',
    location     VARCHAR(150) NOT NULL DEFAULT '',
    price        NUMERIC(14, 2) NOT NULL DEFAULT 0 CHECK (price >= 0),
    image_url    TEXT,
    service_mode VARCHAR(20) NOT NULL DEFAULT 'borrow' CHECK (service_mode IN ('borrow', 'rent', 'both')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_items_category ON items (category);
CREATE INDEX IF NOT EXISTS idx_items_service_mode ON items (service_mode);
CREATE INDEX IF NOT EXISTS idx_items_low_stock ON items (stock, min_stock);

CREATE TRIGGER trg_items_set_updated_at
    BEFORE UPDATE ON items
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
