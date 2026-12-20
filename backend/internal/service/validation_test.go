package service

import (
	"math"
	"strings"
	"testing"

	"inventory-campakamulya/backend/internal/models"
)

func TestInputLimits(t *testing.T) {
	item := ItemInput{Name: "Tenda", Code: "INV-1", Stock: 1, ServiceMode: "rent", Price: 5000}
	long := strings.Repeat("x", 201)
	withItem := func(change func(*ItemInput)) error {
		in := item
		change(&in)
		_, err := normalizeAndValidateItem(in)
		return err
	}
	rentItem := &models.Item{Name: "Tenda", Stock: 1000, Price: 900_000_000, ServiceMode: "rent"}
	plan := func(qty, days int) error {
		_, _, _, _, err := ComputeBorrowingPlan("penyewaan", rentItem, qty, "2026-12-20", 0, days)
		return err
	}

	cases := []struct {
		name  string
		err   error
		valid bool
	}{
		{"barang normal", withItem(func(*ItemInput) {}), true},
		{"nama barang terlalu panjang", withItem(func(i *ItemInput) { i.Name = long }), false},
		{"kode barang terlalu panjang", withItem(func(i *ItemInput) { i.Code = long }), false},
		{"harga NaN", withItem(func(i *ItemInput) { i.Price = math.NaN() }), false},
		{"harga terlalu besar", withItem(func(i *ItemInput) { i.Price = 1e13 }), false},
		{"stok melebihi kolom integer", withItem(func(i *ItemInput) { i.Stock = math.MaxInt32 + 1 }), false},
		{"sewa normal", plan(1, 3), true},
		{"durasi tidak masuk akal", plan(1, 2_000_000_000), false},
		{"total sewa melebihi kolom", plan(1000, 3000), false},
		{"nomor HP normal", validatePhone("+62 812-3456-7890"), true},
		{"nomor HP terlalu pendek untuk Cek Status", validatePhone("0812"), false},
		{"nomor HP terlalu panjang", validatePhone(strings.Repeat("8", 20)), false},
		{"URL gateway kosong", validateOptionalHTTPURL("URL", ""), true},
		{"URL gateway benar", validateOptionalHTTPURL("URL", "https://api.contoh.id/send"), true},
		{"URL gateway bukan alamat web", validateOptionalHTTPURL("URL", "admin"), false},
		{"tanggal filter benar", validateOptionalDate("Tanggal", "2026-12-20"), true},
		{"tanggal filter salah", validateOptionalDate("Tanggal", "kemarin"), false},
	}
	for _, c := range cases {
		if (c.err == nil) != c.valid {
			t.Errorf("%s: valid=%v, err=%v", c.name, c.valid, c.err)
		}
	}
}
