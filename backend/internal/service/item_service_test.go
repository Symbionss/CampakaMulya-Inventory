package service

import "testing"

func TestNormalizeItemPriceRules(t *testing.T) {
	base := ItemInput{Name: "Tenda", Code: "INV-1", Stock: 1}

	rent := base
	rent.ServiceMode = "rent"
	if _, err := normalizeAndValidateItem(rent); err == nil {
		t.Fatal("barang sewa tanpa harga seharusnya ditolak")
	}

	both := base
	both.ServiceMode = "both"
	both.Price = 5000
	if _, err := normalizeAndValidateItem(both); err == nil {
		t.Fatal("mode 'both' (pinjam & sewa) seharusnya ditolak: pilih pinjam atau sewa saja")
	}

	rentPriced := base
	rentPriced.ServiceMode = "rent"
	rentPriced.Price = 5000
	if item, err := normalizeAndValidateItem(rentPriced); err != nil || item.Price != 5000 {
		t.Fatalf("barang sewa dengan harga seharusnya diterima, got %v %v", item, err)
	}

	borrow := base
	borrow.ServiceMode = "borrow"
	borrow.Price = 75000
	item, err := normalizeAndValidateItem(borrow)
	if err != nil {
		t.Fatalf("barang pinjam gratis seharusnya diterima: %v", err)
	}
	if item.Price != 0 {
		t.Fatalf("harga barang pinjam gratis seharusnya 0, got %v", item.Price)
	}
}
