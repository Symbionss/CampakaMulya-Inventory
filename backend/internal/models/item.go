package models

import "time"

// Item merepresentasikan master barang inventaris desa.
type Item struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Category    string  `json:"category"`
	Stock       int     `json:"stock"`
	MinStock    int     `json:"min_stock"`
	Condition   string  `json:"condition"`
	Location    string  `json:"location"`
	Price       float64 `json:"price"`
	ImageURL    *string `json:"image_url"`
	ServiceMode string  `json:"service_mode"`
	// BorrowedQuantity: unit yang sedang dipinjam/disewa atau dipesan (stoknya sudah dipotong).
	BorrowedQuantity int       `json:"borrowed_quantity"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
