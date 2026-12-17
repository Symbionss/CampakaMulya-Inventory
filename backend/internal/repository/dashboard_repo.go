package repository

import (
	"context"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/models"
)

type DashboardRepository struct{}

func NewDashboardRepository() *DashboardRepository {
	return &DashboardRepository{}
}

func (r *DashboardRepository) GetSummary(ctx context.Context, db database.DBTX) (*models.DashboardSummary, error) {
	summary := &models.DashboardSummary{
		LowStockItems:  make([]models.Item, 0),
		MonthlyStats:   make([]models.MonthlyStat, 0),
		CategoryCounts: make([]models.CategoryStat, 0),
	}

	const countsQuery = `
		SELECT
			(SELECT COUNT(*) FROM items),
			(SELECT COALESCE(SUM(stock), 0) FROM items),
			(SELECT COUNT(*) FROM items WHERE stock <= min_stock),
			(SELECT COUNT(*) FROM borrowings WHERE status = 'pending'),
			(SELECT COUNT(*) FROM borrowings WHERE status IN ('approved', 'borrowed')),
			(SELECT COUNT(*) FROM public_returns WHERE status = 'pending'),
			(SELECT COALESCE(SUM(rental_total_price), 0) FROM borrowings WHERE borrow_type = 'penyewaan' AND status IN ('borrowed', 'returned'))`

	if err := db.QueryRow(ctx, countsQuery).Scan(
		&summary.TotalItems,
		&summary.TotalStockUnits,
		&summary.LowStockCount,
		&summary.PendingBorrowings,
		&summary.ActiveBorrowings,
		&summary.PendingReturns,
		&summary.VerifiedRentalTotal,
	); err != nil {
		return nil, err
	}

	const lowStockQuery = `
		SELECT ` + itemColumns + `
		FROM items
		WHERE stock <= min_stock
		ORDER BY stock ASC, name ASC
		LIMIT 10`

	lowRows, err := db.Query(ctx, lowStockQuery)
	if err != nil {
		return nil, err
	}
	defer lowRows.Close()

	for lowRows.Next() {
		item, err := scanItem(lowRows)
		if err != nil {
			return nil, err
		}
		summary.LowStockItems = append(summary.LowStockItems, *item)
	}
	if err := lowRows.Err(); err != nil {
		return nil, err
	}

	const catQuery = `
		SELECT category, COUNT(*), COALESCE(SUM(stock), 0)
		FROM items
		GROUP BY category
		ORDER BY COUNT(*) DESC, category ASC`

	catRows, err := db.Query(ctx, catQuery)
	if err != nil {
		return nil, err
	}
	defer catRows.Close()

	for catRows.Next() {
		var cs models.CategoryStat
		if err := catRows.Scan(&cs.Category, &cs.ItemCount, &cs.TotalStock); err != nil {
			return nil, err
		}
		summary.CategoryCounts = append(summary.CategoryCounts, cs)
	}
	if err := catRows.Err(); err != nil {
		return nil, err
	}

	const monthlyQuery = `
		WITH months AS (
			SELECT TO_CHAR(DATE_TRUNC('month', CURRENT_DATE) - (n || ' months')::interval, 'YYYY-MM') AS month_key
			FROM generate_series(0, 5) AS n
		),
		tx_agg AS (
			SELECT TO_CHAR(date, 'YYYY-MM') AS month_key,
			       COALESCE(SUM(CASE WHEN type = 'in' THEN quantity ELSE 0 END), 0) AS stock_in,
			       COALESCE(SUM(CASE WHEN type = 'out' THEN quantity ELSE 0 END), 0) AS stock_out
			FROM transactions
			GROUP BY 1
		),
		b_agg AS (
			SELECT TO_CHAR(submitted_at, 'YYYY-MM') AS month_key,
			       COUNT(*) AS borrowings,
			       COALESCE(SUM(CASE WHEN borrow_type = 'penyewaan' AND status IN ('borrowed', 'returned') THEN rental_total_price ELSE 0 END), 0) AS rental_income
			FROM borrowings
			GROUP BY 1
		)
		SELECT m.month_key,
		       COALESCE(t.stock_in, 0),
		       COALESCE(t.stock_out, 0),
		       COALESCE(b.borrowings, 0),
		       COALESCE(b.rental_income, 0)
		FROM months m
		LEFT JOIN tx_agg t ON t.month_key = m.month_key
		LEFT JOIN b_agg b ON b.month_key = m.month_key
		ORDER BY m.month_key ASC`

	mRows, err := db.Query(ctx, monthlyQuery)
	if err != nil {
		return nil, err
	}
	defer mRows.Close()

	for mRows.Next() {
		var ms models.MonthlyStat
		if err := mRows.Scan(&ms.Month, &ms.StockIn, &ms.StockOut, &ms.Borrowings, &ms.RentalIncome); err != nil {
			return nil, err
		}
		summary.MonthlyStats = append(summary.MonthlyStats, ms)
	}
	if err := mRows.Err(); err != nil {
		return nil, err
	}

	return summary, nil
}
