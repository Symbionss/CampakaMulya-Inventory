package models

import "time"

// Transaction merepresentasikan riwayat stok masuk/keluar barang.
type Transaction struct {
	ID         int64     `json:"id"`
	ItemID     *int64    `json:"item_id"`
	ItemName   string    `json:"item_name"`
	Type       string    `json:"type"`
	Quantity   int       `json:"quantity"`
	Date       time.Time `json:"date"`
	UserID     *int64    `json:"user_id"`
	UserName   string    `json:"user_name"`
	Notes      string    `json:"notes"`
	TotalPrice float64   `json:"total_price"`
	CreatedAt  time.Time `json:"created_at"`
}
