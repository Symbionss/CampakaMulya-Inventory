package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/models"
)

type BorrowingFilter struct {
	Search        string
	// Phone (sudah dinormalisasi, mis. "081234567890") membatasi hasil ke pengajuan milik nomor tersebut.
	Phone         string
	Status        string
	BorrowType    string
	IncludeHidden bool
	Page          int
	Limit         int
}

// normalizedPhoneSQL menyeragamkan borrower_phone di SQL dengan aturan yang sama seperti service.NormalizePhone.
const normalizedPhoneSQL = `(CASE
	WHEN regexp_replace(borrower_phone, '\D', '', 'g') LIKE '62%' THEN '0' || substr(regexp_replace(borrower_phone, '\D', '', 'g'), 3)
	WHEN regexp_replace(borrower_phone, '\D', '', 'g') LIKE '8%' THEN '0' || regexp_replace(borrower_phone, '\D', '', 'g')
	ELSE regexp_replace(borrower_phone, '\D', '', 'g')
END)`

type BorrowingRepository struct{}

func NewBorrowingRepository() *BorrowingRepository {
	return &BorrowingRepository{}
}

const borrowingColumns = `
	id, borrow_type, item_id, item_name, borrower_name, borrower_phone, borrower_address,
	quantity, status, notes, submitted_at,
	TO_CHAR(requested_borrow_date, 'YYYY-MM-DD') AS requested_borrow_date,
	approved_at,
	TO_CHAR(borrow_date, 'YYYY-MM-DD') AS borrow_date,
	TO_CHAR(expected_return, 'YYYY-MM-DD') AS expected_return,
	TO_CHAR(return_date, 'YYYY-MM-DD') AS return_date,
	duration_days, rental_duration_days, rental_total_price, linked_return_id,
	return_request_status, return_requested_at, return_verified_at, return_verified_by,
	return_photo_url, condition_on_return, return_notes, payment_proof_url,
	payment_proof_name, payment_status, whatsapp_status, whatsapp_response,
	hidden_from_tracking_at, created_at, updated_at`

func scanBorrowing(row pgx.Row) (*models.Borrowing, error) {
	var b models.Borrowing
	err := row.Scan(
		&b.ID, &b.BorrowType, &b.ItemID, &b.ItemName, &b.BorrowerName, &b.BorrowerPhone, &b.BorrowerAddress,
		&b.Quantity, &b.Status, &b.Notes, &b.SubmittedAt, &b.RequestedBorrowDate, &b.ApprovedAt,
		&b.BorrowDate, &b.ExpectedReturn, &b.ReturnDate, &b.DurationDays, &b.RentalDurationDays,
		&b.RentalTotalPrice, &b.LinkedReturnID, &b.ReturnRequestStatus, &b.ReturnRequestedAt,
		&b.ReturnVerifiedAt, &b.ReturnVerifiedBy, &b.ReturnPhotoURL, &b.ConditionOnReturn,
		&b.ReturnNotes, &b.PaymentProofURL, &b.PaymentProofName, &b.PaymentStatus,
		&b.WhatsAppStatus, &b.WhatsAppResponse, &b.HiddenFromTrackingAt, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BorrowingRepository) List(ctx context.Context, db database.DBTX, f BorrowingFilter) ([]models.Borrowing, int64, error) {
	conditions := []string{"1=1"}
	args := make([]any, 0)

	if !f.IncludeHidden {
		conditions = append(conditions, "hidden_from_tracking_at IS NULL")
	}
	if p := strings.TrimSpace(f.Phone); p != "" {
		args = append(args, p)
		conditions = append(conditions, fmt.Sprintf("%s = $%d", normalizedPhoneSQL, len(args)))
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		args = append(args, "%"+s+"%")
		idx := len(args)
		conditions = append(conditions, fmt.Sprintf("(borrower_name ILIKE $%d OR item_name ILIKE $%d OR borrower_phone ILIKE $%d)", idx, idx, idx))
	}
	if st := strings.TrimSpace(f.Status); st != "" && !strings.EqualFold(st, "all") {
		args = append(args, st)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if bt := strings.TrimSpace(f.BorrowType); bt != "" && !strings.EqualFold(bt, "all") {
		args = append(args, bt)
		conditions = append(conditions, fmt.Sprintf("borrow_type = $%d", len(args)))
	}

	whereClause := strings.Join(conditions, " AND ")

	var total int64
	if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM borrowings WHERE "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	page := f.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	args = append(args, limit, offset)
	query := fmt.Sprintf(`
		SELECT %s FROM borrowings
		WHERE %s
		ORDER BY submitted_at DESC, id DESC
		LIMIT $%d OFFSET $%d`, borrowingColumns, whereClause, len(args)-1, len(args))

	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]models.Borrowing, 0)
	for rows.Next() {
		b, err := scanBorrowing(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, *b)
	}
	return list, total, rows.Err()
}

func (r *BorrowingRepository) GetByID(ctx context.Context, db database.DBTX, id int64) (*models.Borrowing, error) {
	query := fmt.Sprintf("SELECT %s FROM borrowings WHERE id = $1 LIMIT 1", borrowingColumns)
	b, err := scanBorrowing(db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return b, nil
}

func (r *BorrowingRepository) GetByIDForUpdate(ctx context.Context, db database.DBTX, id int64) (*models.Borrowing, error) {
	query := fmt.Sprintf("SELECT %s FROM borrowings WHERE id = $1 FOR UPDATE", borrowingColumns)
	b, err := scanBorrowing(db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return b, nil
}

func (r *BorrowingRepository) Create(ctx context.Context, db database.DBTX, b *models.Borrowing) (*models.Borrowing, error) {
	query := fmt.Sprintf(`
		INSERT INTO borrowings (
			borrow_type, item_id, item_name, borrower_name, borrower_phone, borrower_address,
			quantity, status, notes, requested_borrow_date, expected_return,
			duration_days, rental_duration_days, rental_total_price,
			payment_proof_url, payment_proof_name, payment_status, whatsapp_status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::date, $11::date, $12, $13, $14, $15, $16, $17, $18)
		RETURNING %s`, borrowingColumns)

	return scanBorrowing(db.QueryRow(
		ctx, query,
		b.BorrowType, b.ItemID, b.ItemName, b.BorrowerName, b.BorrowerPhone, b.BorrowerAddress,
		b.Quantity, b.Status, b.Notes, b.RequestedBorrowDate, b.ExpectedReturn,
		b.DurationDays, b.RentalDurationDays, b.RentalTotalPrice,
		b.PaymentProofURL, b.PaymentProofName, b.PaymentStatus, b.WhatsAppStatus,
	))
}

// FindActiveIDByPhoneAndItem mencari peminjaman yang masih berjalan untuk barang dan nomor HP
// (sudah dinormalisasi) tertentu. Mengembalikan 0 jika tidak ada.
func (r *BorrowingRepository) FindActiveIDByPhoneAndItem(ctx context.Context, db database.DBTX, phone string, itemID int64) (int64, error) {
	query := fmt.Sprintf(`
		SELECT id FROM borrowings
		WHERE item_id = $1 AND status IN ('approved', 'borrowed') AND %s = $2
		ORDER BY id ASC LIMIT 1`, normalizedPhoneSQL)
	var id int64
	err := db.QueryRow(ctx, query, itemID, phone).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// LockAndCountByPhone mengantrekan pengajuan dari nomor HP yang sama (sampai transaksi selesai), lalu
// menghitung pengajuan yang masih pending dan yang dibuat dalam 24 jam terakhir.
func (r *BorrowingRepository) LockAndCountByPhone(ctx context.Context, db database.DBTX, phone string) (pending, recent int, err error) {
	if _, err = db.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "borrowing-phone:"+phone); err != nil {
		return 0, 0, err
	}
	query := fmt.Sprintf(`
		SELECT COUNT(*) FILTER (WHERE status = 'pending'),
		       COUNT(*) FILTER (WHERE submitted_at > NOW() - INTERVAL '24 hours')
		FROM borrowings WHERE %s = $1`, normalizedPhoneSQL)
	err = db.QueryRow(ctx, query, phone).Scan(&pending, &recent)
	return pending, recent, err
}

// ListExpiredPendingIDs mengambil pengajuan pending yang lebih tua dari sekian hari dan belum dibayar.
func (r *BorrowingRepository) ListExpiredPendingIDs(ctx context.Context, db database.DBTX, days int) ([]int64, error) {
	rows, err := db.Query(ctx, `
		SELECT id FROM borrowings
		WHERE status = 'pending' AND payment_status <> 'paid'
		  AND submitted_at < NOW() - make_interval(days => $1)
		ORDER BY id ASC`, days)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// CancelPending menandai pengajuan batal dan menambahkan alasannya di bawah catatan warga.
func (r *BorrowingRepository) CancelPending(ctx context.Context, db database.DBTX, id int64, note, paymentStatus string) error {
	_, err := db.Exec(ctx, `
		UPDATE borrowings
		SET status = 'cancelled',
		    payment_status = $3,
		    notes = CASE WHEN notes = '' THEN $2 ELSE notes || E'\n' || $2 END
		WHERE id = $1`, id, note, paymentStatus)
	return err
}

// SetStockReserved menandai apakah stok barang untuk pengajuan ini sudah dipotong.
func (r *BorrowingRepository) SetStockReserved(ctx context.Context, db database.DBTX, id int64, reserved bool) error {
	_, err := db.Exec(ctx, `UPDATE borrowings SET stock_reserved = $2 WHERE id = $1`, id, reserved)
	return err
}

// IsStockReserved mengembalikan true jika stok sudah dipotong saat pengajuan dibuat.
func (r *BorrowingRepository) IsStockReserved(ctx context.Context, db database.DBTX, id int64) (bool, error) {
	var reserved bool
	err := db.QueryRow(ctx, `SELECT stock_reserved FROM borrowings WHERE id = $1`, id).Scan(&reserved)
	return reserved, err
}

func (r *BorrowingRepository) UpdateWhatsAppResult(ctx context.Context, db database.DBTX, id int64, status, resp string) error {
	const query = `UPDATE borrowings SET whatsapp_status = $1, whatsapp_response = $2 WHERE id = $3`
	_, err := db.Exec(ctx, query, status, resp, id)
	return err
}

func (r *BorrowingRepository) Approve(ctx context.Context, db database.DBTX, id int64, borrowDate, expectedReturn, notes, paymentStatus string) (*models.Borrowing, error) {
	query := fmt.Sprintf(`
		UPDATE borrowings
		SET status = 'borrowed',
		    approved_at = NOW(),
		    borrow_date = $1::date,
		    expected_return = $2::date,
		    notes = CASE WHEN $3 <> '' THEN $3 ELSE notes END,
		    payment_status = $4
		WHERE id = $5
		RETURNING %s`, borrowingColumns)

	return scanBorrowing(db.QueryRow(ctx, query, borrowDate, expectedReturn, notes, paymentStatus, id))
}

func (r *BorrowingRepository) Reject(ctx context.Context, db database.DBTX, id int64, notes, paymentStatus string) (*models.Borrowing, error) {
	query := fmt.Sprintf(`
		UPDATE borrowings
		SET status = 'rejected',
		    notes = CASE WHEN $1 <> '' THEN $1 ELSE notes END,
		    payment_status = $2
		WHERE id = $3
		RETURNING %s`, borrowingColumns)

	return scanBorrowing(db.QueryRow(ctx, query, notes, paymentStatus, id))
}

func (r *BorrowingRepository) HideFromTracking(ctx context.Context, db database.DBTX, id int64) (*models.Borrowing, error) {
	query := fmt.Sprintf(`
		UPDATE borrowings
		SET hidden_from_tracking_at = COALESCE(hidden_from_tracking_at, NOW())
		WHERE id = $1
		RETURNING %s`, borrowingColumns)

	b, err := scanBorrowing(db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return b, nil
}

func (r *BorrowingRepository) SetReturnRequested(ctx context.Context, db database.DBTX, id int64, linkedReturnID int64, condition, notes string, photoURL *string) (*models.Borrowing, error) {
	query := fmt.Sprintf(`
		UPDATE borrowings
		SET linked_return_id = $1,
		    return_request_status = 'pending',
		    return_requested_at = NOW(),
		    condition_on_return = $2,
		    return_notes = $3,
		    return_photo_url = COALESCE($4, return_photo_url)
		WHERE id = $5
		RETURNING %s`, borrowingColumns)

	return scanBorrowing(db.QueryRow(ctx, query, linkedReturnID, condition, notes, photoURL, id))
}

func (r *BorrowingRepository) VerifyReturnApproved(ctx context.Context, db database.DBTX, id int64, verifiedBy, condition, notes string) (*models.Borrowing, error) {
	today := time.Now().Format("2006-01-02")
	query := fmt.Sprintf(`
		UPDATE borrowings
		SET status = 'returned',
		    return_date = $1::date,
		    return_request_status = 'verified',
		    return_verified_at = NOW(),
		    return_verified_by = $2,
		    condition_on_return = CASE WHEN $3 <> '' THEN $3 ELSE condition_on_return END,
		    return_notes = CASE WHEN $4 <> '' THEN $4 ELSE return_notes END
		WHERE id = $5
		RETURNING %s`, borrowingColumns)

	return scanBorrowing(db.QueryRow(ctx, query, today, verifiedBy, condition, notes, id))
}

func (r *BorrowingRepository) VerifyReturnRejected(ctx context.Context, db database.DBTX, id int64, verifiedBy, notes string) (*models.Borrowing, error) {
	query := fmt.Sprintf(`
		UPDATE borrowings
		SET return_request_status = 'rejected',
		    return_verified_at = NOW(),
		    return_verified_by = $1,
		    return_notes = CASE WHEN $2 <> '' THEN $2 ELSE return_notes END
		WHERE id = $3
		RETURNING %s`, borrowingColumns)

	return scanBorrowing(db.QueryRow(ctx, query, verifiedBy, notes, id))
}
