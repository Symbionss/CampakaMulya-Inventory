package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/pkg/apperror"
)

func errCode(err error) string {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ""
}

// runTwice menjalankan fn dua kali bersamaan (mis. klik ganda) dan menghitung yang berhasil.
func runTwice(fn func() error) (succeeded int) {
	var wg sync.WaitGroup
	results := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = fn()
		}()
	}
	wg.Wait()
	for _, err := range results {
		if err == nil {
			succeeded++
		}
	}
	return succeeded
}

func TestPostgresHardening(t *testing.T) {
	pool := setupIntegrationDB(t)
	ctx := context.Background()

	itemRepo := repository.NewItemRepository()
	txRepo := repository.NewTransactionRepository()
	borrowingRepo := repository.NewBorrowingRepository()
	returnRepo := repository.NewPublicReturnRepository()
	configRepo := repository.NewConfigRepository()
	itemSvc := NewItemService(pool, itemRepo, txRepo, t.TempDir())
	borrowingSvc := NewBorrowingService(pool, borrowingRepo, itemRepo, txRepo, returnRepo, configRepo, NewWhatsAppService())
	returnSvc := NewReturnService(pool, returnRepo, borrowingRepo, itemRepo, txRepo)
	txSvc := NewTransactionService(pool, txRepo, itemRepo)
	configSvc := NewConfigService(pool, configRepo, t.TempDir())
	authSvc := NewAuthService(pool, repository.NewUserRepository(), "test-jwt-secret", 24)

	item, err := itemSvc.Create(ctx, ItemInput{Name: "Proyektor", Code: "T-1", Stock: 1, ServiceMode: "borrow"}, 1, "Admin")
	if err != nil {
		t.Fatal(err)
	}
	stock := func() int {
		it, err := itemSvc.GetByID(ctx, item.ID)
		if err != nil {
			t.Fatal(err)
		}
		return it.Stock
	}
	request := CreateBorrowingInput{
		BorrowType: "peminjaman", ItemID: item.ID, BorrowerName: "Siti", BorrowerPhone: "081298765432",
		BorrowerAddress: "RT 01", Quantity: 1, RequestedBorrowDate: todayWIB(), DurationDays: 1,
	}

	// Isian terlalu panjang -> pesan validasi, bukan galat server, dan stok tidak berubah.
	tooLong := request
	tooLong.BorrowerName = strings.Repeat("x", 200)
	if _, err := borrowingSvc.Create(ctx, tooLong); errCode(err) != "VALIDATION_ERROR" || stock() != 1 {
		t.Fatalf("expected validation error for long name, got %v (stock %d)", err, stock())
	}

	// Dua warga berebut unit terakhir: hanya satu yang berhasil.
	if n := runTwice(func() error { _, err := borrowingSvc.Create(ctx, request); return err }); n != 1 || stock() != 0 {
		t.Fatalf("expected one winner for last unit, got %d (stock %d)", n, stock())
	}
	list, _, err := borrowingSvc.List(ctx, repository.BorrowingFilter{}, true)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected one borrowing, got %d err=%v", len(list), err)
	}
	id := list[0].ID

	if err := itemSvc.Delete(ctx, item.ID); errCode(err) != "INVALID_STATE_TRANSITION" {
		t.Fatalf("expected delete to be blocked by active borrowing, got %v", err)
	}

	// Klik ganda "Setujui": stok tidak terpotong lagi.
	if n := runTwice(func() error {
		_, err := borrowingSvc.Approve(ctx, id, ApproveBorrowingInput{}, 1, "Admin")
		return err
	}); n != 1 || stock() != 0 {
		t.Fatalf("expected one approval, got %d (stock %d)", n, stock())
	}

	// Orang lain tidak boleh mengajukan pengembalian atas peminjaman yang bukan miliknya.
	foreign := CreatePublicReturnInput{BorrowingID: &id, ReturnerName: "Orang Lain", ReturnerPhone: "081111111111", ConditionOnReturn: "Baik"}
	if _, err := returnSvc.Create(ctx, foreign); errCode(err) != "NOT_FOUND" {
		t.Fatalf("expected linked return with wrong phone to be rejected, got %v", err)
	}

	// Respons publik tidak memuat data pribadi yang disamarkan.
	returned, err := borrowingSvc.RequestReturn(ctx, id, RequestReturnInput{BorrowerPhone: "081298765432", ConditionOnReturn: "Baik"})
	if err != nil || returned.BorrowerAddress != "" || returned.WhatsAppResponse != nil {
		t.Fatalf("expected sanitized public response, got %+v err=%v", returned, err)
	}

	// Klik ganda "Verifikasi": stok hanya kembali satu kali.
	if n := runTwice(func() error {
		_, err := borrowingSvc.VerifyReturn(ctx, id, VerifyReturnInput{Approved: true}, 1, "Admin")
		return err
	}); n != 1 || stock() != 1 {
		t.Fatalf("expected one return verification, got %d (stock %d)", n, stock())
	}

	if _, err := txSvc.RecordMovement(ctx, "in", StockTransactionInput{ItemID: item.ID, Quantity: maxDBInt}, 1, "Admin"); errCode(err) != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error for huge stock, got %v", err)
	}
	if _, _, err := txSvc.List(ctx, repository.TransactionFilter{DateFrom: "kemarin"}); errCode(err) != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error for bad date filter, got %v", err)
	}
	if _, err := configSvc.Update(ctx, UpdateConfigInput{WhatsAppAPIURL: "admin"}); errCode(err) != "VALIDATION_ERROR" {
		t.Fatalf("expected invalid gateway URL to be rejected, got %v", err)
	}
	// Salah password lama bukan sesi kedaluwarsa (401 membuat panel admin logout).
	if err := authSvc.ChangePassword(ctx, 1, "salah", "passwordbaru"); errCode(err) != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error for wrong current password, got %v", err)
	}

	if err := itemSvc.Delete(ctx, item.ID); err != nil {
		t.Fatalf("expected delete to succeed after return, got %v", err)
	}
}
