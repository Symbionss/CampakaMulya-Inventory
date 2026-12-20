package repository

import (
	"context"
	"fmt"
	"strings"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/models"
)

type TransactionFilter struct {
	Type     string
	ItemID   *int64
	DateFrom string
	DateTo   string
	Search   string
	Page     int
	Limit    int
}

type TransactionRepository struct{}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{}
}

func (r *TransactionRepository) List(ctx context.Context, db database.DBTX, f TransactionFilter) ([]models.Transaction, int64, error) {
	conditions := []string{"1=1"}
	args := make([]any, 0)

	if t := strings.TrimSpace(f.Type); t == "in" || t == "out" {
		args = append(args, t)
		conditions = append(conditions, fmt.Sprintf("type = $%d", len(args)))
	}
	if f.ItemID != nil {
		args = append(args, *f.ItemID)
		conditions = append(conditions, fmt.Sprintf("item_id = $%d", len(args)))
	}
	if f.DateFrom != "" {
		args = append(args, f.DateFrom)
		conditions = append(conditions, fmt.Sprintf("date::date >= $%d::date", len(args)))
	}
	if f.DateTo != "" {
		args = append(args, f.DateTo)
		conditions = append(conditions, fmt.Sprintf("date::date <= $%d::date", len(args)))
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		args = append(args, "%"+s+"%")
		idx := len(args)
		conditions = append(conditions, fmt.Sprintf("(item_name ILIKE $%d OR user_name ILIKE $%d OR notes ILIKE $%d)", idx, idx, idx))
	}

	whereClause := strings.Join(conditions, " AND ")

	var total int64
	if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM transactions WHERE "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	page := f.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	args = append(args, limit, offset)
	query := fmt.Sprintf(`
		SELECT id, item_id, item_name, type, quantity, date, user_id, user_name, notes, total_price, created_at
		FROM transactions
		WHERE %s
		ORDER BY date DESC, id DESC
		LIMIT $%d OFFSET $%d`, whereClause, len(args)-1, len(args))

	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]models.Transaction, 0)
	for rows.Next() {
		var tx models.Transaction
		if err := rows.Scan(
			&tx.ID, &tx.ItemID, &tx.ItemName, &tx.Type, &tx.Quantity,
			&tx.Date, &tx.UserID, &tx.UserName, &tx.Notes, &tx.TotalPrice, &tx.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, tx)
	}
	return list, total, rows.Err()
}

// UnlinkedOutstandingUnits menghitung unit yang tercatat keluar, belum dikembalikan, dan bukan
// bagian dari peminjaman web yang masih berjalan (itu dikembalikan lewat pengajuannya sendiri).
func (r *TransactionRepository) UnlinkedOutstandingUnits(ctx context.Context, db database.DBTX, itemID int64) (int, error) {
	const query = `
		SELECT
			COALESCE((SELECT SUM(quantity) FROM transactions WHERE item_id = $1 AND type = 'out'), 0)
			- COALESCE((SELECT SUM(quantity) FROM transactions WHERE item_id = $1 AND type = 'in' AND notes LIKE 'Pengembalian %'), 0)
			- COALESCE((SELECT SUM(quantity) FROM borrowings WHERE item_id = $1 AND status IN ('approved', 'borrowed')), 0)`
	var units int
	err := db.QueryRow(ctx, query, itemID).Scan(&units)
	return units, err
}

func (r *TransactionRepository) Create(ctx context.Context, db database.DBTX, txModel *models.Transaction) (*models.Transaction, error) {
	const query = `
		INSERT INTO transactions (item_id, item_name, type, quantity, date, user_id, user_name, notes, total_price)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, item_id, item_name, type, quantity, date, user_id, user_name, notes, total_price, created_at`

	var created models.Transaction
	err := db.QueryRow(
		ctx, query,
		txModel.ItemID, txModel.ItemName, txModel.Type, txModel.Quantity,
		txModel.Date, txModel.UserID, txModel.UserName, txModel.Notes, txModel.TotalPrice,
	).Scan(
		&created.ID, &created.ItemID, &created.ItemName, &created.Type, &created.Quantity,
		&created.Date, &created.UserID, &created.UserName, &created.Notes, &created.TotalPrice, &created.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &created, nil
}
