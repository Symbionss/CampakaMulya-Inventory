package service

import (
	"strings"

	"inventory-campakamulya/backend/internal/models"
)

// MinPublicPhoneDigits adalah panjang minimum nomor HP (setelah dinormalisasi)
// yang wajib dimasukkan warga untuk melihat status pengajuannya.
const MinPublicPhoneDigits = 9

// NormalizePhone menyeragamkan nomor HP Indonesia agar bisa dibandingkan:
// hanya angka, awalan 62 diganti 0, dan awalan 8 diberi 0 di depan.
// Contoh: "+62 812-3456-7890", "6281234567890", dan "081234567890" → "081234567890".
func NormalizePhone(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	switch {
	case strings.HasPrefix(digits, "62"):
		return "0" + digits[2:]
	case strings.HasPrefix(digits, "8"):
		return "0" + digits
	default:
		return digits
	}
}

// MaskPhone menyamarkan nomor HP, hanya menyisakan 4 digit awal dan 3 digit akhir.
// Contoh: "081234567890" → "0812*****890".
func MaskPhone(raw string) string {
	n := NormalizePhone(raw)
	if len(n) < 8 {
		return strings.Repeat("*", len(n))
	}
	return n[:4] + strings.Repeat("*", len(n)-7) + n[len(n)-3:]
}

// SanitizeBorrowingForPublic menghapus atau menyamarkan data pribadi pada pengajuan
// sebelum dikirim ke pengunjung yang tidak login sebagai admin.
func SanitizeBorrowingForPublic(b *models.Borrowing) {
	b.BorrowerPhone = MaskPhone(b.BorrowerPhone)
	b.BorrowerAddress = ""
	b.Notes = ""
	b.ReturnNotes = ""
	b.PaymentProofURL = nil
	b.PaymentProofName = nil
	b.ReturnPhotoURL = nil
	b.ReturnVerifiedBy = nil
	b.WhatsAppResponse = nil
}
