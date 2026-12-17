-- 000006_create_public_returns_table.up.sql
-- Tabel pengajuan pengembalian barang dari portal publik (terkait maupun mandiri).

CREATE TABLE IF NOT EXISTS public_returns (
    id                  BIGSERIAL PRIMARY KEY,
    type                VARCHAR(30) NOT NULL DEFAULT 'linked' CHECK (type IN ('linked', 'standalone', 'public_return')),
    borrowing_id        BIGINT REFERENCES borrowings(id) ON UPDATE CASCADE ON DELETE SET NULL,
    item_id             BIGINT REFERENCES items(id) ON UPDATE CASCADE ON DELETE SET NULL,
    item_name           VARCHAR(200) NOT NULL,
    borrow_type         VARCHAR(20) NOT NULL DEFAULT 'peminjaman' CHECK (borrow_type IN ('peminjaman', 'penyewaan')),
    returner_name       VARCHAR(150) NOT NULL,
    returner_phone      VARCHAR(30) NOT NULL,
    condition_on_return VARCHAR(50) NOT NULL DEFAULT 'Baik',
    return_notes        TEXT NOT NULL DEFAULT '',
    return_photo_url    TEXT,
    submitted_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status              VARCHAR(30) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'rejected')),
    verified_at         TIMESTAMPTZ,
    verified_by         VARCHAR(150),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE borrowings
    ADD CONSTRAINT fk_borrowings_linked_return
    FOREIGN KEY (linked_return_id)
    REFERENCES public_returns(id)
    ON UPDATE CASCADE
    ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_public_returns_status ON public_returns (status);
CREATE INDEX IF NOT EXISTS idx_public_returns_borrowing_id ON public_returns (borrowing_id);
CREATE INDEX IF NOT EXISTS idx_public_returns_item_id ON public_returns (item_id);
CREATE INDEX IF NOT EXISTS idx_public_returns_submitted_at ON public_returns (submitted_at DESC);

CREATE TRIGGER trg_public_returns_set_updated_at
    BEFORE UPDATE ON public_returns
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
