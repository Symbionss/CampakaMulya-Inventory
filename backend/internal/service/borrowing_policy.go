package service

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/models"
	"inventory-campakamulya/backend/pkg/apperror"
)

// BorrowingPolicy mengatur batas pengajuan warga. Nilai 0 menonaktifkan aturan terkait.
type BorrowingPolicy struct {
	PendingExpiryDays  int // pengajuan pending dibatalkan otomatis setelah sekian hari
	MaxPendingPerPhone int // pengajuan yang menunggu bersamaan per nomor HP
	MaxDailyPerPhone   int // pengajuan baru per nomor HP dalam 24 jam
}

var DefaultBorrowingPolicy = BorrowingPolicy{PendingExpiryDays: 3, MaxPendingPerPhone: 5, MaxDailyPerPhone: 10}

const expiryCheckInterval = time.Hour

var wib = time.FixedZone("WIB", 7*60*60)

// todayWIB adalah tanggal hari ini di Asia/Jakarta, apa pun zona waktu servernya.
func todayWIB() string {
	return time.Now().In(wib).Format("2006-01-02")
}

func validateNotPast(date string) error {
	// Format YYYY-MM-DD bisa dibandingkan langsung sebagai teks; format lain ditolak ComputeBorrowingPlan.
	if _, err := time.Parse("2006-01-02", date); err == nil && date < todayWIB() {
		return apperror.Validation("Tanggal mulai pinjam/sewa tidak boleh sebelum hari ini.")
	}
	return nil
}

// checkPhoneLimits mencegah satu nomor HP menghabiskan stok lewat banyak pengajuan.
func (s *BorrowingService) checkPhoneLimits(ctx context.Context, tx pgx.Tx, phone string) error {
	pending, recent, err := s.borrowingRepo.LockAndCountByPhone(ctx, tx, phone)
	if err != nil {
		return apperror.Internal("Gagal memeriksa pengajuan sebelumnya.", err)
	}
	if limit := s.policy.MaxPendingPerPhone; limit > 0 && pending >= limit {
		return apperror.New(http.StatusTooManyRequests, "REQUEST_LIMIT_REACHED",
			fmt.Sprintf("Nomor HP ini masih punya %d pengajuan yang menunggu persetujuan. Tunggu diproses admin dulu sebelum mengajukan lagi.", pending))
	}
	if limit := s.policy.MaxDailyPerPhone; limit > 0 && recent >= limit {
		return apperror.New(http.StatusTooManyRequests, "REQUEST_LIMIT_REACHED",
			fmt.Sprintf("Nomor HP ini sudah mengirim %d pengajuan dalam 24 jam terakhir. Silakan coba lagi besok.", recent))
	}
	return nil
}

// releaseReservedStock mengembalikan stok yang dipotong saat pengajuan dibuat, tepat satu kali.
func (s *BorrowingService) releaseReservedStock(ctx context.Context, tx pgx.Tx, b *models.Borrowing) error {
	reserved, err := s.borrowingRepo.IsStockReserved(ctx, tx, b.ID)
	if err != nil {
		return apperror.Internal("Gagal memeriksa stok pengajuan.", err)
	}
	if !reserved {
		return nil
	}
	if b.ItemID != nil {
		item, err := s.itemRepo.GetByIDForUpdate(ctx, tx, *b.ItemID)
		if err != nil {
			return apperror.Internal("Gagal mengunci data barang.", err)
		}
		if item != nil {
			if err := s.itemRepo.UpdateStock(ctx, tx, item.ID, item.Stock+b.Quantity); err != nil {
				return apperror.Internal("Gagal mengembalikan stok barang.", err)
			}
		}
	}
	if err := s.borrowingRepo.SetStockReserved(ctx, tx, b.ID, false); err != nil {
		return apperror.Internal("Gagal menandai stok pengajuan.", err)
	}
	return nil
}

// CancelExpiredPending membatalkan pengajuan yang terlalu lama tidak diproses dan mengembalikan stoknya.
// Sewa yang sudah mengunggah bukti bayar dilewati: uang warga sudah masuk, jadi admin yang memutuskan.
func (s *BorrowingService) CancelExpiredPending(ctx context.Context) (int, error) {
	days := s.policy.PendingExpiryDays
	if days <= 0 {
		return 0, nil
	}
	ids, err := s.borrowingRepo.ListExpiredPendingIDs(ctx, s.pool, days)
	if err != nil {
		return 0, err
	}

	cancelled := 0
	note := fmt.Sprintf("Dibatalkan otomatis: tidak diproses %d hari.", days)
	for _, id := range ids {
		changed := false
		err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
			// Setelah baris terkunci, statusnya diperiksa ulang: admin mungkin baru saja memprosesnya.
			b, err := s.borrowingRepo.GetByIDForUpdate(ctx, tx, id)
			if err != nil || b == nil || b.Status != "pending" {
				return err
			}
			if err := s.releaseReservedStock(ctx, tx, b); err != nil {
				return err
			}
			paymentStatus := b.PaymentStatus
			if b.BorrowType == "penyewaan" {
				paymentStatus = "rejected"
			}
			changed = true
			return s.borrowingRepo.CancelPending(ctx, tx, b.ID, note, paymentStatus)
		})
		if err != nil {
			return cancelled, fmt.Errorf("membatalkan pengajuan #%d: %w", id, err)
		}
		if changed {
			cancelled++
		}
	}
	return cancelled, nil
}

// RunExpiryWorker memeriksa pengajuan kedaluwarsa saat server mulai, lalu setiap jam.
func (s *BorrowingService) RunExpiryWorker(ctx context.Context) {
	ticker := time.NewTicker(expiryCheckInterval)
	defer ticker.Stop()
	for {
		if n, err := s.CancelExpiredPending(ctx); err != nil {
			log.Printf("[EXPIRY] Gagal: %v", err)
		} else if n > 0 {
			log.Printf("[EXPIRY] %d pengajuan dibatalkan otomatis", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
