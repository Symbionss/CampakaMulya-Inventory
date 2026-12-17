package service

import (
	"testing"

	"inventory-campakamulya/backend/internal/models"
)

func TestComputeBorrowingPlan(t *testing.T) {
	rentItem := &models.Item{
		ID:          1,
		Name:        "Tenda Acara",
		Stock:       4,
		Price:       75000,
		ServiceMode: "rent",
	}
	borrowItem := &models.Item{
		ID:          2,
		Name:        "Proyektor",
		Stock:       2,
		Price:       0,
		ServiceMode: "borrow",
	}
	bothItem := &models.Item{
		ID:          3,
		Name:        "Kursi Lipat",
		Stock:       50,
		Price:       2500,
		ServiceMode: "both",
	}

	t.Run("rental calculation succeeds", func(t *testing.T) {
		dur, rentDur, total, expRet, err := ComputeBorrowingPlan("penyewaan", rentItem, 2, "2026-12-15", 0, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dur != 3 || rentDur != 3 {
			t.Fatalf("expected duration 3/3, got %d/%d", dur, rentDur)
		}
		if total != 450000 {
			t.Fatalf("expected total 450000, got %.2f", total)
		}
		if expRet != "2026-12-18" {
			t.Fatalf("expected return 2026-12-18, got %s", expRet)
		}
	})

	t.Run("free borrow on both-mode item has zero price", func(t *testing.T) {
		dur, rentDur, total, expRet, err := ComputeBorrowingPlan("peminjaman", bothItem, 10, "2026-12-15", 2, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dur != 2 || rentDur != 0 || total != 0 || expRet != "2026-12-17" {
			t.Fatalf("unexpected result: dur=%d rentDur=%d total=%.2f exp=%s", dur, rentDur, total, expRet)
		}
	})

	t.Run("reject borrow on rent-only item", func(t *testing.T) {
		if _, _, _, _, err := ComputeBorrowingPlan("peminjaman", rentItem, 1, "2026-12-15", 1, 0); err == nil {
			t.Fatal("expected error when borrowing rent-only item")
		}
	})

	t.Run("reject rent on borrow-only item", func(t *testing.T) {
		if _, _, _, _, err := ComputeBorrowingPlan("penyewaan", borrowItem, 1, "2026-12-15", 0, 1); err == nil {
			t.Fatal("expected error when renting borrow-only item")
		}
	})

	t.Run("reject insufficient stock", func(t *testing.T) {
		if _, _, _, _, err := ComputeBorrowingPlan("penyewaan", rentItem, 5, "2026-12-15", 0, 1); err == nil {
			t.Fatal("expected insufficient stock error")
		}
	})
}
