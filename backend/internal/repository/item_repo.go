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

type ItemFilter struct {
	Search        string
	Category      string
	ServiceMode   string
	AvailableOnly bool
	Page          int
	Limit         int
}

type ItemRepository struct{}

func NewItemRepository() *ItemRepository {
	return &ItemRepository{}
}

const itemColumns = `
	id, name, code, category, stock, min_stock, condition,
	location, price, image_url, service_mode, created_at, updated_at,
	(SELECT COALESCE(SUM(b.quantity), 0) FROM borrowings b
	 WHERE b.item_id = items.id
	   AND (b.status IN ('approved', 'borrowed') OR (b.status = 'pending' AND b.stock_reserved))
	) AS borrowed_quantity`

func scanItem(row pgx.Row) (*models.Item, error) {
	var item models.Item
	err := row.Scan(
		&item.ID, &item.Name, &item.Code, &item.Category, &item.Stock, &item.MinStock,
		&item.Condition, &item.Location, &item.Price, &item.ImageURL, &item.ServiceMode,
		&item.CreatedAt, &item.UpdatedAt, &item.BorrowedQuantity,
	)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ItemRepository) List(ctx context.Context, db database.DBTX, f ItemFilter) ([]models.Item, int64, error) {
	conditions := []string{"1=1"}
	args := make([]any, 0)

	if s := strings.TrimSpace(f.Search); s != "" {
		args = append(args, "%"+s+"%")
		idx := len(args)
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR code ILIKE $%d)", idx, idx))
	}
	if cat := strings.TrimSpace(f.Category); cat != "" && !strings.EqualFold(cat, "all") {
		args = append(args, cat)
		conditions = append(conditions, fmt.Sprintf("category = $%d", len(args)))
	}
	if mode := strings.TrimSpace(f.ServiceMode); mode != "" && !strings.EqualFold(mode, "all") {
		args = append(args, mode)
		conditions = append(conditions, fmt.Sprintf("service_mode = $%d", len(args)))
	}
	if f.AvailableOnly {
		conditions = append(conditions, "stock > 0")
	}

	whereClause := strings.Join(conditions, " AND ")

	var total int64
	countQuery := "SELECT COUNT(*) FROM items WHERE " + whereClause
	if err := db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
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
	listQuery := fmt.Sprintf(
		"SELECT %s FROM items WHERE %s ORDER BY id ASC LIMIT $%d OFFSET $%d",
		itemColumns, whereClause, len(args)-1, len(args),
	)

	rows, err := db.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.Item, 0)
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *ItemRepository) GetByID(ctx context.Context, db database.DBTX, id int64) (*models.Item, error) {
	query := fmt.Sprintf("SELECT %s FROM items WHERE id = $1 LIMIT 1", itemColumns)
	item, err := scanItem(db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return item, nil
}

func (r *ItemRepository) GetByIDForUpdate(ctx context.Context, db database.DBTX, id int64) (*models.Item, error) {
	query := fmt.Sprintf("SELECT %s FROM items WHERE id = $1 FOR UPDATE", itemColumns)
	item, err := scanItem(db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return item, nil
}

func (r *ItemRepository) Create(ctx context.Context, db database.DBTX, item *models.Item) (*models.Item, error) {
	query := fmt.Sprintf(`
		INSERT INTO items (name, code, category, stock, min_stock, condition, location, price, image_url, service_mode)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING %s`, itemColumns)

	return scanItem(db.QueryRow(
		ctx, query,
		item.Name, item.Code, item.Category, item.Stock, item.MinStock,
		item.Condition, item.Location, item.Price, item.ImageURL, item.ServiceMode,
	))
}

func (r *ItemRepository) Update(ctx context.Context, db database.DBTX, item *models.Item) (*models.Item, error) {
	query := fmt.Sprintf(`
		UPDATE items
		SET name = $1, code = $2, category = $3, min_stock = $4,
		    condition = $5, location = $6, price = $7, image_url = $8, service_mode = $9
		WHERE id = $10
		RETURNING %s`, itemColumns)

	// Kolom stock sengaja tidak ikut diubah: stok hanya berubah lewat transaksi
	// (barang masuk/keluar, peminjaman, pengembalian) agar tidak tertimpa nilai lama.
	updated, err := scanItem(db.QueryRow(
		ctx, query,
		item.Name, item.Code, item.Category, item.MinStock,
		item.Condition, item.Location, item.Price, item.ImageURL, item.ServiceMode,
		item.ID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return updated, nil
}

func (r *ItemRepository) UpdateStock(ctx context.Context, db database.DBTX, id int64, newStock int) error {
	const query = `UPDATE items SET stock = $1 WHERE id = $2`
	_, err := db.Exec(ctx, query, newStock, id)
	return err
}

func (r *ItemRepository) HasActiveBorrowings(ctx context.Context, db database.DBTX, itemID int64) (bool, error) {
	const query = `
		SELECT EXISTS(
			SELECT 1 FROM borrowings
			WHERE item_id = $1 AND status IN ('pending', 'approved', 'borrowed')
		)`
	var exists bool
	err := db.QueryRow(ctx, query, itemID).Scan(&exists)
	return exists, err
}

func (r *ItemRepository) Delete(ctx context.Context, db database.DBTX, id int64) (bool, error) {
	const query = `DELETE FROM items WHERE id = $1`
	tag, err := db.Exec(ctx, query, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
