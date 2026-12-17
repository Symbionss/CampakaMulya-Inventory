package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/models"
)

type PublicReturnFilter struct {
	Status string
	Search string
	Page   int
	Limit  int
}

type PublicReturnRepository struct{}

func NewPublicReturnRepository() *PublicReturnRepository {
	return &PublicReturnRepository{}
}

const publicReturnColumns = `
	id, type, borrowing_id, item_id, item_name, borrow_type,
	returner_name, returner_phone, condition_on_return, return_notes,
	return_photo_url, submitted_at, status, verified_at, verified_by,
	created_at, updated_at`

func scanPublicReturn(row pgx.Row) (*models.PublicReturn, error) {
	var pr models.PublicReturn
	err := row.Scan(
		&pr.ID, &pr.Type, &pr.BorrowingID, &pr.ItemID, &pr.ItemName, &pr.BorrowType,
		&pr.ReturnerName, &pr.ReturnerPhone, &pr.ConditionOnReturn, &pr.ReturnNotes,
		&pr.ReturnPhotoURL, &pr.SubmittedAt, &pr.Status, &pr.VerifiedAt, &pr.VerifiedBy,
		&pr.CreatedAt, &pr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &pr, nil
}

func (r *PublicReturnRepository) List(ctx context.Context, db database.DBTX, f PublicReturnFilter) ([]models.PublicReturn, int64, error) {
	conditions := []string{"1=1"}
	args := make([]any, 0)

	if st := strings.TrimSpace(f.Status); st != "" && !strings.EqualFold(st, "all") {
		args = append(args, st)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		args = append(args, "%"+s+"%")
		idx := len(args)
		conditions = append(conditions, fmt.Sprintf("(returner_name ILIKE $%d OR item_name ILIKE $%d OR returner_phone ILIKE $%d)", idx, idx, idx))
	}

	whereClause := strings.Join(conditions, " AND ")

	var total int64
	if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM public_returns WHERE "+whereClause, args...).Scan(&total); err != nil {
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
		SELECT %s FROM public_returns
		WHERE %s
		ORDER BY submitted_at DESC, id DESC
		LIMIT $%d OFFSET $%d`, publicReturnColumns, whereClause, len(args)-1, len(args))

	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]models.PublicReturn, 0)
	for rows.Next() {
		pr, err := scanPublicReturn(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, *pr)
	}
	return list, total, rows.Err()
}

func (r *PublicReturnRepository) GetByIDForUpdate(ctx context.Context, db database.DBTX, id int64) (*models.PublicReturn, error) {
	query := fmt.Sprintf("SELECT %s FROM public_returns WHERE id = $1 FOR UPDATE", publicReturnColumns)
	pr, err := scanPublicReturn(db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return pr, nil
}

func (r *PublicReturnRepository) Create(ctx context.Context, db database.DBTX, pr *models.PublicReturn) (*models.PublicReturn, error) {
	query := fmt.Sprintf(`
		INSERT INTO public_returns (
			type, borrowing_id, item_id, item_name, borrow_type,
			returner_name, returner_phone, condition_on_return, return_notes,
			return_photo_url, status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING %s`, publicReturnColumns)

	return scanPublicReturn(db.QueryRow(
		ctx, query,
		pr.Type, pr.BorrowingID, pr.ItemID, pr.ItemName, pr.BorrowType,
		pr.ReturnerName, pr.ReturnerPhone, pr.ConditionOnReturn, pr.ReturnNotes,
		pr.ReturnPhotoURL, pr.Status,
	))
}

func (r *PublicReturnRepository) UpdateVerification(ctx context.Context, db database.DBTX, id int64, status, verifiedBy, condition, notes string) (*models.PublicReturn, error) {
	query := fmt.Sprintf(`
		UPDATE public_returns
		SET status = $1,
		    verified_at = NOW(),
		    verified_by = $2,
		    condition_on_return = CASE WHEN $3 <> '' THEN $3 ELSE condition_on_return END,
		    return_notes = CASE WHEN $4 <> '' THEN $4 ELSE return_notes END
		WHERE id = $5
		RETURNING %s`, publicReturnColumns)

	pr, err := scanPublicReturn(db.QueryRow(ctx, query, status, verifiedBy, condition, notes, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return pr, nil
}
