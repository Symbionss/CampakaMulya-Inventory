package models

import "time"

// Borrowing merepresentasikan pengajuan peminjaman/penyewaan barang oleh warga.
type Borrowing struct {
	ID                   int64      `json:"id"`
	BorrowType           string     `json:"borrow_type"`
	ItemID               *int64     `json:"item_id"`
	ItemName             string     `json:"item_name"`
	BorrowerName         string     `json:"borrower_name"`
	BorrowerPhone        string     `json:"borrower_phone"`
	BorrowerAddress      string     `json:"borrower_address"`
	Quantity             int        `json:"quantity"`
	Status               string     `json:"status"`
	Notes                string     `json:"notes"`
	SubmittedAt          time.Time  `json:"submitted_at"`
	RequestedBorrowDate  *string    `json:"requested_borrow_date"`
	ApprovedAt           *time.Time `json:"approved_at"`
	BorrowDate           *string    `json:"borrow_date"`
	ExpectedReturn       *string    `json:"expected_return"`
	ReturnDate           *string    `json:"return_date"`
	DurationDays         int        `json:"duration_days"`
	RentalDurationDays   int        `json:"rental_duration_days"`
	RentalTotalPrice     float64    `json:"rental_total_price"`
	LinkedReturnID       *int64     `json:"linked_return_id"`
	ReturnRequestStatus  string     `json:"return_request_status"`
	ReturnRequestedAt    *time.Time `json:"return_requested_at"`
	ReturnVerifiedAt     *time.Time `json:"return_verified_at"`
	ReturnVerifiedBy     *string    `json:"return_verified_by"`
	ReturnPhotoURL       *string    `json:"return_photo_url"`
	ConditionOnReturn    *string    `json:"condition_on_return"`
	ReturnNotes          string     `json:"return_notes"`
	PaymentProofURL      *string    `json:"payment_proof_url"`
	PaymentProofName     *string    `json:"payment_proof_name"`
	PaymentStatus        string     `json:"payment_status"`
	WhatsAppStatus       string     `json:"whatsapp_status"`
	WhatsAppResponse     *string    `json:"whatsapp_response,omitempty"`
	HiddenFromTrackingAt *time.Time `json:"hidden_from_tracking_at"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}
