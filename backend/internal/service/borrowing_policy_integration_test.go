package service

import (
	"context"
	"testing"
	"time"

	"inventory-campakamulya/backend/internal/repository"
)

func TestPostgresBorrowingPolicy(t *testing.T) {
	pool := setupIntegrationDB(t)
	ctx := context.Background()

	itemRepo := repository.NewItemRepository()
	txRepo := repository.NewTransactionRepository()
	borrowingRepo := repository.NewBorrowingRepository()
	itemSvc := NewItemService(pool, itemRepo, txRepo, t.TempDir())
	svc := NewBorrowingService(pool, borrowingRepo, itemRepo, txRepo, repository.NewPublicReturnRepository(), repository.NewConfigRepository(), NewWhatsAppService())
	svc.SetPolicy(BorrowingPolicy{PendingExpiryDays: 3, MaxPendingPerPhone: 2, MaxDailyPerPhone: 3})

	// Stok awal barang baru tercatat sebagai barang masuk.
	item, err := itemSvc.Create(ctx, ItemInput{Name: "Tenda", Code: "P-1", Stock: 10, ServiceMode: "rent", Price: 1000}, 1, "Admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := itemSvc.Create(ctx, ItemInput{Name: "Kosong", Code: "P-2", ServiceMode: "borrow"}, 1, "Admin"); err != nil {
		t.Fatal(err)
	}
	history, total, err := txRepo.List(ctx, pool, repository.TransactionFilter{})
	if err != nil || total != 1 || history[0].Type != "in" || history[0].Quantity != 10 || history[0].Notes != "Stok awal barang baru" {
		t.Fatalf("expected one initial stock transaction, got %+v err=%v", history, err)
	}

	stock := func() int {
		it, err := itemSvc.GetByID(ctx, item.ID)
		if err != nil {
			t.Fatal(err)
		}
		return it.Stock
	}
	create := func(phone, date string, proof *string) (int64, error) {
		b, err := svc.Create(ctx, CreateBorrowingInput{
			BorrowType: "penyewaan", ItemID: item.ID, BorrowerName: "Siti", BorrowerPhone: phone,
			Quantity: 1, RequestedBorrowDate: date, RentalDurationDays: 1, PaymentProofURL: proof, Notes: "Hajatan",
		})
		if err != nil {
			return 0, err
		}
		return b.ID, nil
	}

	// Tanggal lampau ditolak, hari ini diterima.
	yesterday := time.Now().In(wib).AddDate(0, 0, -1).Format("2006-01-02")
	if _, err := create("081200000001", yesterday, nil); errCode(err) != "VALIDATION_ERROR" {
		t.Fatalf("expected past date to be rejected, got %v", err)
	}
	first, err := create("081200000001", todayWIB(), nil)
	if err != nil {
		t.Fatal(err)
	}

	// Disetujui lebih awal: jadwal tetap mengikuti tanggal yang diminta warga.
	future := time.Now().In(wib).AddDate(0, 0, 5).Format("2006-01-02")
	booked, err := create("081200000009", future, nil)
	if err != nil {
		t.Fatal(err)
	}
	approved, err := svc.Approve(ctx, booked, ApproveBorrowingInput{}, 1, "Admin")
	if err != nil {
		t.Fatal(err)
	}
	due := time.Now().In(wib).AddDate(0, 0, 6).Format("2006-01-02")
	if *approved.BorrowDate != future || *approved.ExpectedReturn != due {
		t.Fatalf("expected schedule %s - %s, got %s - %s", future, due, *approved.BorrowDate, *approved.ExpectedReturn)
	}

	// Disetujui terlambat: mulai hari ini, bukan tanggal yang sudah lewat.
	late, err := create("081200000009", todayWIB(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE borrowings SET requested_borrow_date = $2::date WHERE id = $1`, late, yesterday); err != nil {
		t.Fatal(err)
	}
	approved, err = svc.Approve(ctx, late, ApproveBorrowingInput{}, 1, "Admin")
	if err != nil || *approved.BorrowDate != todayWIB() {
		t.Fatalf("expected late approval to start today, got %+v err=%v", approved, err)
	}

	// Batas pending berlaku walau format nomor berbeda dan dikirim bersamaan.
	if n := runTwice(func() error { _, err := create("+62 812-0000-0001", todayWIB(), nil); return err }); n != 1 {
		t.Fatalf("expected only one more pending request to fit, got %d", n)
	}
	if _, err := svc.Reject(ctx, first, "uji"); err != nil {
		t.Fatal(err)
	}
	if _, err := create("081200000001", todayWIB(), nil); err != nil {
		t.Fatalf("expected request to fit again after rejection, got %v", err)
	}
	// Batas harian: sudah 3 pengajuan dalam 24 jam (1 ditolak, 2 pending -> 1 pending).
	list, _, _ := svc.List(ctx, repository.BorrowingFilter{Status: "pending"}, true)
	if _, err := svc.Reject(ctx, list[0].ID, "uji"); err != nil {
		t.Fatal(err)
	}
	if _, err := create("081200000001", todayWIB(), nil); errCode(err) != "REQUEST_LIMIT_REACHED" {
		t.Fatalf("expected daily limit, got %v", err)
	}

	// Kedaluwarsa: yang lama dibatalkan, yang sudah bayar & yang masih baru dibiarkan.
	proof := "/uploads/payments/uji.jpg"
	paid, err := create("081200000002", todayWIB(), &proof)
	if err != nil {
		t.Fatal(err)
	}
	old, err := create("081200000003", todayWIB(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE borrowings SET submitted_at = NOW() - INTERVAL '73 hours' WHERE id = ANY($1)`, []int64{paid, old}); err != nil {
		t.Fatal(err)
	}
	before := stock()
	runTwice(func() error { _, err := svc.CancelExpiredPending(ctx); return err })
	if got := stock(); got != before+1 {
		t.Fatalf("expected stock restored exactly once (%d), got %d", before+1, got)
	}
	b, err := borrowingRepo.GetByID(ctx, pool, old)
	if err != nil || b.Status != "cancelled" || b.PaymentStatus != "rejected" || b.Notes != "Hajatan\nDibatalkan otomatis: tidak diproses 3 hari." {
		t.Fatalf("unexpected cancelled borrowing: %+v err=%v", b, err)
	}
	if b, _ := borrowingRepo.GetByID(ctx, pool, paid); b.Status != "pending" {
		t.Fatalf("expected paid rental to stay pending, got %s", b.Status)
	}
	if _, total, _ := svc.List(ctx, repository.BorrowingFilter{Status: "pending"}, true); total != 2 {
		t.Fatalf("expected fresh and paid requests to stay pending, got %d", total)
	}
	if _, err := svc.Approve(ctx, old, ApproveBorrowingInput{}, 1, "Admin"); errCode(err) != "INVALID_STATE_TRANSITION" {
		t.Fatalf("expected cancelled request to be unapprovable, got %v", err)
	}
}
