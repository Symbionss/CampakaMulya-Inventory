package service

import (
	"testing"

	"inventory-campakamulya/backend/internal/models"
)

func TestNormalizePhone(t *testing.T) {
	cases := map[string]string{
		"081234567890":      "081234567890",
		"+62 812-3456-7890": "081234567890",
		"6281234567890":     "081234567890",
		"81234567890":       "081234567890",
		"":                  "",
	}
	for in, want := range cases {
		if got := NormalizePhone(in); got != want {
			t.Errorf("NormalizePhone(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMaskPhone(t *testing.T) {
	if got := MaskPhone("+62 812-3456-7890"); got != "0812*****890" {
		t.Errorf("MaskPhone = %q", got)
	}
	if got := MaskPhone("12345"); got != "*****" {
		t.Errorf("MaskPhone short = %q", got)
	}
}

func TestSanitizeBorrowingForPublic(t *testing.T) {
	url := "/uploads/payments/bukti.jpg"
	b := models.Borrowing{
		BorrowerName:    "Budi",
		BorrowerPhone:   "081234567890",
		BorrowerAddress: "RT 01 RW 02",
		Notes:           "catatan pribadi",
		PaymentProofURL: &url,
	}
	SanitizeBorrowingForPublic(&b)
	if b.BorrowerPhone != "0812*****890" || b.BorrowerAddress != "" || b.Notes != "" || b.PaymentProofURL != nil {
		t.Fatalf("data pribadi belum disamarkan: %+v", b)
	}
	if b.BorrowerName != "Budi" {
		t.Fatalf("nama pemohon seharusnya tetap tampil")
	}
}
