package models

// PublicConfig menyimpan pengaturan QRIS dan gateway WhatsApp di database.
type PublicConfig struct {
	ID                      int    `json:"id"`
	RentalQRISLink          string `json:"rental_qris_link"`
	RentalQRISImageURL      string `json:"rental_qris_image_url"`
	AdminWhatsAppNumber     string `json:"admin_whatsapp_number"`
	WhatsAppAPIURL          string `json:"whatsapp_api_url"`
	WhatsAppAPIToken        string `json:"-"`
	WhatsAppMessageTemplate string `json:"whatsapp_message_template"`
}

// PublicConfigPublicDTO adalah subset aman untuk endpoint publik GET /api/public-config.
type PublicConfigPublicDTO struct {
	RentalQRISLink      string `json:"rental_qris_link"`
	RentalQRISImageURL  string `json:"rental_qris_image_url"`
	AdminWhatsAppNumber string `json:"admin_whatsapp_number"`
}

// PublicConfigAdminDTO adalah representasi aman untuk panel admin tanpa membocorkan token mentah.
type PublicConfigAdminDTO struct {
	ID                         int    `json:"id"`
	RentalQRISLink             string `json:"rental_qris_link"`
	RentalQRISImageURL         string `json:"rental_qris_image_url"`
	AdminWhatsAppNumber        string `json:"admin_whatsapp_number"`
	WhatsAppAPIURL             string `json:"whatsapp_api_url"`
	WhatsAppAPITokenConfigured bool   `json:"whatsapp_api_token_configured"`
	WhatsAppMessageTemplate    string `json:"whatsapp_message_template"`
}

// DashboardSummary menyimpan ringkasan metrik inventaris dan peminjaman untuk admin.
type DashboardSummary struct {
	TotalItems          int            `json:"total_items"`
	TotalStockUnits     int            `json:"total_stock_units"`
	LowStockCount       int            `json:"low_stock_count"`
	PendingBorrowings   int            `json:"pending_borrowings"`
	ActiveBorrowings    int            `json:"active_borrowings"`
	PendingReturns      int            `json:"pending_returns"`
	VerifiedRentalTotal float64        `json:"verified_rental_total"`
	LowStockItems       []Item         `json:"low_stock_items"`
	MonthlyStats        []MonthlyStat  `json:"monthly_stats"`
	CategoryCounts      []CategoryStat `json:"category_counts"`
}

// MonthlyStat merepresentasikan agregasi bulanan transaksi dan peminjaman.
type MonthlyStat struct {
	Month        string  `json:"month"`
	StockIn      int     `json:"stock_in"`
	StockOut     int     `json:"stock_out"`
	Borrowings   int     `json:"borrowings"`
	RentalIncome float64 `json:"rental_income"`
}

// CategoryStat merepresentasikan distribusi jumlah barang per kategori.
type CategoryStat struct {
	Category   string `json:"category"`
	ItemCount  int    `json:"item_count"`
	TotalStock int    `json:"total_stock"`
}
