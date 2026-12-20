package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/pkg/apperror"
)

// File migrasi membuat trigger tanpa IF NOT EXISTS, jadi cukup dijalankan sekali per proses uji.
var migrateTestDBOnce sync.Once

func setupIntegrationDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; melewati integration test PostgreSQL")
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, dbURL)
	if err != nil {
		t.Fatalf("gagal terhubung ke TEST_DATABASE_URL: %v", err)
	}
	t.Cleanup(pool.Close)

	// Jalankan seluruh migrasi .up.sql secara berurutan pada database uji.
	migrationsDir := filepath.Join("..", "..", "..", "database", "migrations")
	entries, err := filepath.Glob(filepath.Join(migrationsDir, "*.up.sql"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("gagal menemukan file migrasi di %s: %v", migrationsDir, err)
	}
	sort.Strings(entries)
	migrateTestDBOnce.Do(func() {
		for _, f := range entries {
			sqlBytes, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("gagal membaca migrasi %s: %v", f, err)
			}
			if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
				t.Fatalf("gagal menjalankan migrasi %s: %v", f, err)
			}
		}
	})

	// Bersihkan seluruh tabel sebelum uji integrasi.
	if _, err := pool.Exec(ctx, `TRUNCATE TABLE public_returns, borrowings, transactions, items, users, public_config RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("gagal membersihkan tabel uji: %v", err)
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.MinCost)
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (username, password_hash, role, full_name, status)
		VALUES ('admin', $1, 'admin', 'Admin Pengujian', 'active')`, string(hash)); err != nil {
		t.Fatalf("gagal seed user uji: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO public_config (id, rental_qris_link, admin_whatsapp_number, whatsapp_api_token)
		VALUES (1, 'https://qris.test/campakamulya', '6281234567890', 'secret-token')`); err != nil {
		t.Fatalf("gagal seed public_config uji: %v", err)
	}

	return pool
}

func TestPostgresEndToEndInventoryAndBorrowingFlow(t *testing.T) {
	pool := setupIntegrationDB(t)
	ctx := context.Background()

	userRepo := repository.NewUserRepository()
	itemRepo := repository.NewItemRepository()
	txRepo := repository.NewTransactionRepository()
	borrowingRepo := repository.NewBorrowingRepository()
	returnRepo := repository.NewPublicReturnRepository()
	configRepo := repository.NewConfigRepository()

	authSvc := NewAuthService(pool, userRepo, "test-jwt-secret", 24)
	itemSvc := NewItemService(pool, itemRepo, txRepo, t.TempDir())
	txSvc := NewTransactionService(pool, txRepo, itemRepo)
	borrowingSvc := NewBorrowingService(pool, borrowingRepo, itemRepo, txRepo, returnRepo, configRepo, NewWhatsAppService())
	returnSvc := NewReturnService(pool, returnRepo, borrowingRepo, itemRepo, txRepo)
	configSvc := NewConfigService(pool, configRepo, t.TempDir())

	// 1. Login admin & validasi public config tidak membocorkan token
	loginRes, err := authSvc.Login(ctx, "admin", "admin123")
	if err != nil || loginRes.Token == "" {
		t.Fatalf("expected login success, got %v", err)
	}
	pubCfg, err := configSvc.GetPublic(ctx)
	if err != nil || pubCfg.AdminWhatsAppNumber != "6281234567890" {
		t.Fatalf("unexpected public config: %+v, err=%v", pubCfg, err)
	}

	// 2. Buat barang uji & uji transaksi stok masuk/keluar serta stok kurang
	item, err := itemSvc.Create(ctx, ItemInput{
		Name:        "Tenda Uji",
		Code:        "TEST-001",
		Category:    "Sarana Acara",
		Stock:       3,
		MinStock:    1,
		Price:       50000,
		ServiceMode: "rent",
	}, loginRes.User.ID, loginRes.User.FullName)
	if err != nil {
		t.Fatalf("create item failed: %v", err)
	}

	if _, err := txSvc.RecordMovement(ctx, "in", StockTransactionInput{ItemID: item.ID, Quantity: 2}, loginRes.User.ID, loginRes.User.FullName); err != nil {
		t.Fatalf("stock in failed: %v", err)
	}

	_, err = txSvc.RecordMovement(ctx, "out", StockTransactionInput{ItemID: item.ID, Quantity: 10}, loginRes.User.ID, loginRes.User.FullName)
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != "INSUFFICIENT_STOCK" {
		t.Fatalf("expected INSUFFICIENT_STOCK error, got %v", err)
	}

	// Stok sekarang 5. Kurangi 1 via transaksi keluar -> sisa 4.
	outRes, err := txSvc.RecordMovement(ctx, "out", StockTransactionInput{ItemID: item.ID, Quantity: 1}, loginRes.User.ID, loginRes.User.FullName)
	if err != nil || outRes.CurrentStock != 4 {
		t.Fatalf("expected stock 4 after out, got %+v, err=%v", outRes, err)
	}

	// 3. Warga ajukan sewa 2 unit selama 3 hari -> total = 300.000
	borrowing, err := borrowingSvc.Create(ctx, CreateBorrowingInput{
		BorrowType:          "penyewaan",
		ItemID:              item.ID,
		BorrowerName:        "Siti Aminah",
		BorrowerPhone:       "081298765432",
		Quantity:            2,
		RequestedBorrowDate: todayWIB(),
		RentalDurationDays:  3,
	})
	if err != nil {
		t.Fatalf("create borrowing failed: %v", err)
	}
	if borrowing.RentalTotalPrice != 300000 {
		t.Fatalf("expected rental_total_price 300000, got %.2f", borrowing.RentalTotalPrice)
	}
	// Stok langsung berkurang selama pengajuan masih request.
	afterRequestItem, _ := itemSvc.GetByID(ctx, item.ID)
	if afterRequestItem.Stock != 2 {
		t.Fatalf("expected stock 2 right after request, got %d", afterRequestItem.Stock)
	}
	if afterRequestItem.BorrowedQuantity != 2 {
		t.Fatalf("expected borrowed_quantity 2 right after request, got %d", afterRequestItem.BorrowedQuantity)
	}

	// 4. Admin approve -> status borrowed, stok tidak dipotong dua kali (tetap 2)
	approved, err := borrowingSvc.Approve(ctx, borrowing.ID, ApproveBorrowingInput{}, loginRes.User.ID, loginRes.User.FullName)
	if err != nil || approved.Status != "borrowed" {
		t.Fatalf("approve failed: %+v, err=%v", approved, err)
	}
	afterApproveItem, _ := itemSvc.GetByID(ctx, item.ID)
	if afterApproveItem.Stock != 2 {
		t.Fatalf("expected stock 2 after approve, got %d", afterApproveItem.Stock)
	}
	if afterApproveItem.BorrowedQuantity != 2 {
		t.Fatalf("expected borrowed_quantity 2 after approve, got %d", afterApproveItem.BorrowedQuantity)
	}

	// 4b. Privasi: publik wajib memasukkan nomor HP dan hanya melihat data yang disamarkan.
	if _, _, err := borrowingSvc.List(ctx, repository.BorrowingFilter{Page: 1, Limit: 20}, false); err == nil {
		t.Fatalf("expected public list without phone to be rejected")
	}
	publicList, _, err := borrowingSvc.List(ctx, repository.BorrowingFilter{Phone: "+62 812-9876-5432", Page: 1, Limit: 20}, false)
	if err != nil || len(publicList) != 1 || publicList[0].ID != borrowing.ID {
		t.Fatalf("expected public list by phone to return own borrowing, got %+v err=%v", publicList, err)
	}
	if publicList[0].BorrowerPhone != "0812*****432" || publicList[0].BorrowerAddress != "" {
		t.Fatalf("expected masked personal data, got phone=%q address=%q", publicList[0].BorrowerPhone, publicList[0].BorrowerAddress)
	}
	otherList, _, err := borrowingSvc.List(ctx, repository.BorrowingFilter{Phone: "081111111111", Page: 1, Limit: 20}, false)
	if err != nil || len(otherList) != 0 {
		t.Fatalf("expected other phone to see nothing, got %d err=%v", len(otherList), err)
	}
	adminList, _, err := borrowingSvc.List(ctx, repository.BorrowingFilter{Page: 1, Limit: 20}, true)
	if err != nil || len(adminList) == 0 || adminList[0].BorrowerPhone != "081298765432" {
		t.Fatalf("expected admin to see full phone, got %+v err=%v", adminList, err)
	}

	// 4d. Pengajuan lain 1 unit lalu ditolak -> stok kembali.
	rejectMe, err := borrowingSvc.Create(ctx, CreateBorrowingInput{
		BorrowType:          "penyewaan",
		ItemID:              item.ID,
		BorrowerName:        "Budi",
		BorrowerPhone:       "081211112222",
		Quantity:            1,
		RequestedBorrowDate: todayWIB(),
		RentalDurationDays:  1,
	})
	if err != nil {
		t.Fatalf("create second borrowing failed: %v", err)
	}
	if it, _ := itemSvc.GetByID(ctx, item.ID); it.Stock != 1 {
		t.Fatalf("expected stock 1 after second request, got %d", it.Stock)
	}
	if _, err := borrowingSvc.Reject(ctx, rejectMe.ID, "stok dipakai acara desa"); err != nil {
		t.Fatalf("reject failed: %v", err)
	}
	if it, _ := itemSvc.GetByID(ctx, item.ID); it.Stock != 2 {
		t.Fatalf("expected stock restored to 2 after reject, got %d", it.Stock)
	} else if it.BorrowedQuantity != 2 {
		t.Fatalf("expected borrowed_quantity 2 after reject, got %d", it.BorrowedQuantity)
	}

	// 4c. Pengembalian dengan nomor HP yang salah harus ditolak.
	if _, err := borrowingSvc.RequestReturn(ctx, borrowing.ID, RequestReturnInput{
		BorrowerPhone:     "081111111111",
		ConditionOnReturn: "Baik",
	}); err == nil {
		t.Fatalf("expected request return with wrong phone to be rejected")
	}

	// 4e. Pengembalian mandiri dari nomor HP yang masih punya peminjaman aktif harus diblokir.
	dup, err := returnSvc.Create(ctx, CreatePublicReturnInput{
		ItemID:            &item.ID,
		BorrowType:        "penyewaan",
		ReturnerName:      "Siti Aminah",
		ReturnerPhone:     "+62 812-9876-5432",
		ConditionOnReturn: "Baik",
	})
	if err != nil {
		t.Fatalf("create duplicate standalone return failed: %v", err)
	}
	_, err = returnSvc.Verify(ctx, dup.ID, VerifyPublicReturnInput{Approved: true, Quantity: 1}, loginRes.User.ID, loginRes.User.FullName)
	if !errors.As(err, &appErr) || appErr.Code != "ACTIVE_BORROWING_EXISTS" {
		t.Fatalf("expected ACTIVE_BORROWING_EXISTS, got %v", err)
	}
	if it, _ := itemSvc.GetByID(ctx, item.ID); it.Stock != 2 {
		t.Fatalf("expected stock to stay 2 after blocked return, got %d", it.Stock)
	}
	if _, err := returnSvc.Verify(ctx, dup.ID, VerifyPublicReturnInput{Approved: false}, loginRes.User.ID, loginRes.User.FullName); err != nil {
		t.Fatalf("rejecting duplicate standalone return should work: %v", err)
	}

	// 5. Warga ajukan pengembalian -> Admin verifikasi -> stok kembali jadi 4
	reqRet, err := borrowingSvc.RequestReturn(ctx, borrowing.ID, RequestReturnInput{
		BorrowerPhone:     "6281298765432",
		ConditionOnReturn: "Baik",
		ReturnNotes:       "Lengkap",
	})
	if err != nil || reqRet.ReturnRequestStatus != "pending" {
		t.Fatalf("request return failed: %+v, err=%v", reqRet, err)
	}

	verified, err := borrowingSvc.VerifyReturn(ctx, borrowing.ID, VerifyReturnInput{
		Approved:          true,
		ConditionOnReturn: "Baik",
	}, loginRes.User.ID, loginRes.User.FullName)
	if err != nil || verified.Status != "returned" || verified.ReturnRequestStatus != "verified" {
		t.Fatalf("verify return failed: %+v, err=%v", verified, err)
	}
	afterReturnItem, _ := itemSvc.GetByID(ctx, item.ID)
	if afterReturnItem.Stock != 4 {
		t.Fatalf("expected stock restored to 4, got %d", afterReturnItem.Stock)
	}
	if afterReturnItem.BorrowedQuantity != 0 {
		t.Fatalf("expected borrowed_quantity 0 after return, got %d", afterReturnItem.BorrowedQuantity)
	}

	// 6. Pengembalian publik mandiri -> verifikasi menambah stok
	pr, err := returnSvc.Create(ctx, CreatePublicReturnInput{
		ItemID:            &item.ID,
		BorrowType:        "penyewaan",
		ReturnerName:      "Pak RT",
		ReturnerPhone:     "0811111111",
		ConditionOnReturn: "Baik",
	})
	if err != nil {
		t.Fatalf("standalone return create failed: %v", err)
	}
	if _, err := returnSvc.Verify(ctx, pr.ID, VerifyPublicReturnInput{Approved: true, Quantity: 1}, loginRes.User.ID, loginRes.User.FullName); err != nil {
		t.Fatalf("standalone return verify failed: %v", err)
	}
	finalItem, _ := itemSvc.GetByID(ctx, item.ID)
	if finalItem.Stock != 5 {
		t.Fatalf("expected stock 5 after standalone return verify, got %d", finalItem.Stock)
	}

	// 7. Semua unit sudah kembali: pengembalian mandiri berikutnya tidak boleh menambah stok lagi.
	extra, err := returnSvc.Create(ctx, CreatePublicReturnInput{
		ItemID:            &item.ID,
		BorrowType:        "penyewaan",
		ReturnerName:      "Siti Aminah",
		ReturnerPhone:     "0081298765432",
		ConditionOnReturn: "Baik",
	})
	if err != nil {
		t.Fatalf("create extra standalone return failed: %v", err)
	}
	_, err = returnSvc.Verify(ctx, extra.ID, VerifyPublicReturnInput{Approved: true, Quantity: 1}, loginRes.User.ID, loginRes.User.FullName)
	if !errors.As(err, &appErr) || appErr.Code != "RETURN_EXCEEDS_OUTSTANDING" {
		t.Fatalf("expected RETURN_EXCEEDS_OUTSTANDING, got %v", err)
	}
	if it, _ := itemSvc.GetByID(ctx, item.ID); it.Stock != 5 {
		t.Fatalf("expected stock to stay 5 after blocked return, got %d", it.Stock)
	}
}
