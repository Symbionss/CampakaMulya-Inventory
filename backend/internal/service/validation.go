package service

import (
	"fmt"
	"math"
	"net/url"
	"time"
	"unicode/utf8"

	"inventory-campakamulya/backend/pkg/apperror"
)

// Batas teknis mengikuti ukuran kolom PostgreSQL. Tanpa pengecekan ini, isian yang
// terlalu panjang/besar berakhir sebagai galat server (500), bukan pesan yang jelas.
const (
	maxPhoneDigits     = 15
	maxDBInt           = math.MaxInt32
	maxDBMoney         = 999_999_999_999.99 // NUMERIC(14, 2)
	maxDurationDays    = 3650
	maxPersonNameChars = 150
	maxConditionChars  = 50
)

func validateMaxLen(label, value string, max int) error {
	if utf8.RuneCountInString(value) > max {
		return apperror.Validation(fmt.Sprintf("%s maksimal %d karakter.", label, max))
	}
	return nil
}

// validatePhone memastikan nomor cukup panjang untuk dipakai lagi di Cek Status.
func validatePhone(raw string) error {
	digits := len(NormalizePhone(raw))
	if digits < MinPublicPhoneDigits || digits > maxPhoneDigits {
		return apperror.Validation("Nomor HP/WhatsApp tidak valid. Contoh: 081234567890.")
	}
	return validateMaxLen("Nomor HP/WhatsApp", raw, 30)
}

func validateMoney(label string, value float64) error {
	if math.IsNaN(value) || value < 0 || value > maxDBMoney {
		return apperror.Validation(label + " tidak valid.")
	}
	return nil
}

func validateOptionalDate(label, raw string) error {
	if raw == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", raw); err != nil {
		return apperror.Validation(label + " harus berformat YYYY-MM-DD.")
	}
	return nil
}

func validateOptionalHTTPURL(label, raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return apperror.Validation(label + " harus berupa alamat lengkap yang diawali http:// atau https://.")
	}
	return nil
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
