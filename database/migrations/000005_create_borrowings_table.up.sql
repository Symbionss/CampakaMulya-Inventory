-- 000005_create_borrowings_table.up.sql
-- Tabel pengajuan dan pelacakan peminjaman serta penyewaan barang oleh warga.

CREATE TABLE IF NOT EXISTS borrowings (
    id                      BIGSERIAL PRIMARY KEY,
    borrow_type             VARCHAR(20) NOT NULL DEFAULT 'peminjaman' CHECK (borrow_type IN ('peminjaman', 'penyewaan')),
    item_id                 BIGINT REFERENCES items(id) ON UPDATE CASCADE ON DELETE SET NULL,
    item_name               VARCHAR(200) NOT NULL,
    borrower_name           VARCHAR(150) NOT NULL,
    borrower_phone          VARCHAR(30) NOT NULL,
    borrower_address        TEXT NOT NULL DEFAULT '',
    quantity                INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    status                  VARCHAR(30) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'borrowed', 'returned', 'rejected', 'cancelled')),
    notes                   TEXT NOT NULL DEFAULT '',
    submitted_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    requested_borrow_date   DATE,
    approved_at             TIMESTAMPTZ,
    borrow_date             DATE,
    expected_return         DATE,
    return_date             DATE,
    duration_days           INTEGER NOT NULL DEFAULT 1 CHECK (duration_days >= 0),
    rental_duration_days    INTEGER NOT NULL DEFAULT 0 CHECK (rental_duration_days >= 0),
    rental_total_price      NUMERIC(14, 2) NOT NULL DEFAULT 0 CHECK (rental_total_price >= 0),
    linked_return_id        BIGINT,
    return_request_status   VARCHAR(30) NOT NULL DEFAULT 'none' CHECK (return_request_status IN ('none', 'pending', 'verified', 'rejected')),
    return_requested_at     TIMESTAMPTZ,
    return_verified_at      TIMESTAMPTZ,
    return_verified_by      VARCHAR(150),
    return_photo_url        TEXT,
    condition_on_return     VARCHAR(50),
    return_notes            TEXT NOT NULL DEFAULT '',
    payment_proof_url       TEXT,
    payment_proof_name      VARCHAR(255),
    payment_status          VARCHAR(30) NOT NULL DEFAULT 'not_required' CHECK (payment_status IN ('not_required', 'pending', 'paid', 'verified', 'rejected')),
    whatsapp_status         VARCHAR(30) NOT NULL DEFAULT 'pending' CHECK (whatsapp_status IN ('pending', 'sent', 'failed', 'skipped')),
    whatsapp_response       TEXT,
    hidden_from_tracking_at TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_borrowings_status ON borrowings (status);
CREATE INDEX IF NOT EXISTS idx_borrowings_borrow_type ON borrowings (borrow_type);
CREATE INDEX IF NOT EXISTS idx_borrowings_item_id ON borrowings (item_id);
CREATE INDEX IF NOT EXISTS idx_borrowings_phone ON borrowings (borrower_phone);
CREATE INDEX IF NOT EXISTS idx_borrowings_tracking_visible
    ON borrowings (submitted_at DESC)
    WHERE hidden_from_tracking_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_borrowings_return_request_status
    ON borrowings (return_request_status);

CREATE TRIGGER trg_borrowings_set_updated_at
    BEFORE UPDATE ON borrowings
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
