package models

import "time"

// PublicReturn merepresentasikan pengajuan pengembalian dari portal publik.
type PublicReturn struct {
	ID                int64      `json:"id"`
	Type              string     `json:"type"`
	BorrowingID       *int64     `json:"borrowing_id"`
	ItemID            *int64     `json:"item_id"`
	ItemName          string     `json:"item_name"`
	BorrowType        string     `json:"borrow_type"`
	ReturnerName      string     `json:"returner_name"`
	ReturnerPhone     string     `json:"returner_phone"`
	ConditionOnReturn string     `json:"condition_on_return"`
	ReturnNotes       string     `json:"return_notes"`
	ReturnPhotoURL    *string    `json:"return_photo_url"`
	SubmittedAt       time.Time  `json:"submitted_at"`
	Status            string     `json:"status"`
	VerifiedAt        *time.Time `json:"verified_at"`
	VerifiedBy        *string    `json:"verified_by"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
