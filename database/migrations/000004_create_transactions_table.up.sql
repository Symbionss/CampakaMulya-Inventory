-- 000004_create_transactions_table.up.sql
-- Tabel riwayat transaksi keluar/masuk stok barang.

CREATE TABLE IF NOT EXISTS transactions (
    id          BIGSERIAL PRIMARY KEY,
    item_id     BIGINT REFERENCES items(id) ON UPDATE CASCADE ON DELETE SET NULL,
    item_name   VARCHAR(200) NOT NULL,
    type        VARCHAR(10) NOT NULL CHECK (type IN ('in', 'out')),
    quantity    INTEGER NOT NULL CHECK (quantity > 0),
    date        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    user_id     BIGINT REFERENCES users(id) ON UPDATE CASCADE ON DELETE SET NULL,
    user_name   VARCHAR(150) NOT NULL DEFAULT '',
    notes       TEXT NOT NULL DEFAULT '',
    total_price NUMERIC(14, 2) NOT NULL DEFAULT 0 CHECK (total_price >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_transactions_item_id ON transactions (item_id);
CREATE INDEX IF NOT EXISTS idx_transactions_type_date ON transactions (type, date DESC);
CREATE INDEX IF NOT EXISTS idx_transactions_user_id ON transactions (user_id);
