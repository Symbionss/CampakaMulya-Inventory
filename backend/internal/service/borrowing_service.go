package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/models"
	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/pkg/apperror"
)

type CreateBorrowingInput struct {
	BorrowType          string
	ItemID              int64
	BorrowerName        string
	BorrowerPhone       string
	BorrowerAddress     string
	Quantity            int
	RequestedBorrowDate string
	DurationDays        int
	RentalDurationDays  int
	Notes               string
	PaymentProofURL     *string
	PaymentProofName    *string
}

type ApproveBorrowingInput struct {
	BorrowDate string `json:"borrow_date"`
	Notes      string `json:"notes"`
}

type RejectBorrowingInput struct {
	Notes string `json:"notes"`
}

type RequestReturnInput struct {
	// BorrowerPhone wajib sama dengan nomor HP pemohon agar orang lain tidak bisa
	// mengajukan pengembalian atas pengajuan yang bukan miliknya.
	BorrowerPhone     string
	ConditionOnReturn string
	ReturnNotes       string
	ReturnPhotoURL    *string
}

type VerifyReturnInput struct {
	Approved          bool   `json:"approved"`
	ConditionOnReturn string `json:"condition_on_return"`
	ReturnNotes       string `json:"return_notes"`
}

type BorrowingService struct {
	pool          *pgxpool.Pool
	borrowingRepo *repository.BorrowingRepository
	itemRepo      *repository.ItemRepository
	txRepo        *repository.TransactionRepository
	returnRepo    *repository.PublicReturnRepository
	configRepo    *repository.ConfigRepository
	waService     *WhatsAppService
	policy        BorrowingPolicy
}

func NewBorrowingService(
	pool *pgxpool.Pool,
	borrowingRepo *repository.BorrowingRepository,
	itemRepo *repository.ItemRepository,
	txRepo *repository.TransactionRepository,
	returnRepo *repository.PublicReturnRepository,
	configRepo *repository.ConfigRepository,
	waService *WhatsAppService,
) *BorrowingService {
	return &BorrowingService{
		pool:          pool,
		borrowingRepo: borrowingRepo,
		itemRepo:      itemRepo,
		txRepo:        txRepo,
		returnRepo:    returnRepo,
		configRepo:    configRepo,
		waService:     waService,
		policy:        DefaultBorrowingPolicy,
	}
}

// SetPolicy mengganti batas pengajuan bawaan (dipanggil sekali saat server dinyalakan).
func (s *BorrowingService) SetPolicy(policy BorrowingPolicy) {
	s.policy = policy
}

func (s *BorrowingService) List(ctx context.Context, filter repository.BorrowingFilter, isAdmin bool) ([]models.Borrowing, int64, error) {
	if !isAdmin {
		// Pengunjung publik hanya boleh melihat pengajuan miliknya sendiri berdasarkan nomor HP.
		filter.IncludeHidden = false
		filter.Phone = NormalizePhone(filter.Phone)
		if len(filter.Phone) < MinPublicPhoneDigits {
			return nil, 0, apperror.Validation("Masukkan nomor HP/WhatsApp yang dipakai saat mengajukan.")
		}
	} else if filter.Phone != "" {
		filter.Phone = NormalizePhone(filter.Phone)
	}
	list, total, err := s.borrowingRepo.List(ctx, s.pool, filter)
	if err != nil {
		return nil, 0, apperror.Internal("Gagal mengambil daftar pengajuan.", err)
	}
	if !isAdmin {
		for i := range list {
			SanitizeBorrowingForPublic(&list[i])
		}
	}
	return list, total, nil
}

// ComputeBorrowingPlan memvalidasi mode layanan barang, menghitung durasi efektif, tanggal kembali, dan total biaya sewa.
func ComputeBorrowingPlan(
	borrowType string,
	item *models.Item,
	quantity int,
	requestedDateStr string,
	durationDays int,
	rentalDurationDays int,
) (effDuration int, effRentalDays int, totalPrice float64, expectedReturn string, err error) {
	if borrowType != "peminjaman" && borrowType != "penyewaan" {
		return 0, 0, 0, "", apperror.Validation("Jenis pengajuan harus 'peminjaman' atau 'penyewaan'.")
	}
	if item == nil {
		return 0, 0, 0, "", apperror.NotFound("Barang tidak ditemukan.")
	}
	if borrowType == "peminjaman" && item.ServiceMode != "borrow" {
		return 0, 0, 0, "", apperror.Validation("Barang ini hanya tersedia untuk disewa, bukan dipinjam gratis.")
	}
	if borrowType == "penyewaan" && item.ServiceMode != "rent" {
		return 0, 0, 0, "", apperror.Validation("Barang ini hanya tersedia untuk dipinjam gratis, bukan disewa.")
	}
	if quantity <= 0 {
		return 0, 0, 0, "", apperror.Validation("Jumlah barang minimal 1 unit.")
	}
	if item.Stock < quantity {
		return 0, 0, 0, "", apperror.Conflict(
			"INSUFFICIENT_STOCK",
			fmt.Sprintf("Stok barang \"%s\" tidak mencukupi. Tersisa %d unit.", item.Name, item.Stock),
		)
	}

	reqDate, parseErr := time.Parse("2006-01-02", strings.TrimSpace(requestedDateStr))
	if parseErr != nil {
		return 0, 0, 0, "", apperror.Validation("Tanggal mulai pinjam/sewa wajib berformat YYYY-MM-DD.")
	}

	if borrowType == "penyewaan" {
		effRentalDays = rentalDurationDays
		if effRentalDays <= 0 {
			effRentalDays = durationDays
		}
		if effRentalDays <= 0 {
			return 0, 0, 0, "", apperror.Validation("Durasi sewa minimal 1 hari.")
		}
		effDuration = effRentalDays
		totalPrice = item.Price * float64(quantity) * float64(effRentalDays)
	} else {
		effDuration = durationDays
		if effDuration <= 0 {
			return 0, 0, 0, "", apperror.Validation("Durasi peminjaman minimal 1 hari.")
		}
		effRentalDays = 0
		totalPrice = 0
	}

	if effDuration > maxDurationDays {
		return 0, 0, 0, "", apperror.Validation(fmt.Sprintf("Durasi maksimal %d hari.", maxDurationDays))
	}
	if err := validateMoney("Total biaya sewa", totalPrice); err != nil {
		return 0, 0, 0, "", err
	}

	expectedReturn = reqDate.AddDate(0, 0, effDuration).Format("2006-01-02")
	return effDuration, effRentalDays, totalPrice, expectedReturn, nil
}

func (s *BorrowingService) Create(ctx context.Context, input CreateBorrowingInput) (*models.Borrowing, error) {
	borrowerName := strings.TrimSpace(input.BorrowerName)
	borrowerPhone := strings.TrimSpace(input.BorrowerPhone)
	if borrowerName == "" {
		return nil, apperror.Validation("Nama peminjam wajib diisi.")
	}
	if borrowerPhone == "" {
		return nil, apperror.Validation("Nomor HP/WhatsApp peminjam wajib diisi.")
	}
	if err := firstError(
		validateMaxLen("Nama peminjam", borrowerName, maxPersonNameChars),
		validatePhone(borrowerPhone),
	); err != nil {
		return nil, err
	}
	if input.ItemID <= 0 {
		return nil, apperror.Validation("Barang wajib dipilih.")
	}

	borrowType := strings.TrimSpace(input.BorrowType)
	paymentStatus := "not_required"
	if borrowType == "penyewaan" {
		if input.PaymentProofURL != nil && *input.PaymentProofURL != "" {
			paymentStatus = "paid"
		} else {
			paymentStatus = "pending"
		}
	}
	reqDate := strings.TrimSpace(input.RequestedBorrowDate)
	if err := validateNotPast(reqDate); err != nil {
		return nil, err
	}

	// Stok langsung dikurangi selama pengajuan masih berupa request (pending),
	// supaya barang yang sama tidak bisa diajukan melebihi stok yang ada.
	// Stok dikembalikan jika pengajuan ditolak.
	var created *models.Borrowing
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := s.checkPhoneLimits(ctx, tx, NormalizePhone(borrowerPhone)); err != nil {
			return err
		}
		item, err := s.itemRepo.GetByIDForUpdate(ctx, tx, input.ItemID)
		if err != nil {
			return apperror.Internal("Gagal memeriksa data barang.", err)
		}

		effDuration, effRentalDays, totalPrice, expectedReturn, planErr := ComputeBorrowingPlan(
			borrowType,
			item,
			input.Quantity,
			input.RequestedBorrowDate,
			input.DurationDays,
			input.RentalDurationDays,
		)
		if planErr != nil {
			return planErr
		}

		if err := s.itemRepo.UpdateStock(ctx, tx, item.ID, item.Stock-input.Quantity); err != nil {
			return apperror.Internal("Gagal memperbarui stok barang.", err)
		}

		created, err = s.borrowingRepo.Create(ctx, tx, &models.Borrowing{
			BorrowType:          borrowType,
			ItemID:              &item.ID,
			ItemName:            item.Name,
			BorrowerName:        borrowerName,
			BorrowerPhone:       borrowerPhone,
			BorrowerAddress:     strings.TrimSpace(input.BorrowerAddress),
			Quantity:            input.Quantity,
			Status:              "pending",
			Notes:               strings.TrimSpace(input.Notes),
			RequestedBorrowDate: &reqDate,
			ExpectedReturn:      &expectedReturn,
			DurationDays:        effDuration,
			RentalDurationDays:  effRentalDays,
			RentalTotalPrice:    totalPrice,
			PaymentProofURL:     input.PaymentProofURL,
			PaymentProofName:    input.PaymentProofName,
			PaymentStatus:       paymentStatus,
			WhatsAppStatus:      "pending",
		})
		if err != nil {
			return apperror.Internal("Gagal menyimpan pengajuan.", err)
		}

		if err := s.borrowingRepo.SetStockReserved(ctx, tx, created.ID, true); err != nil {
			return apperror.Internal("Gagal menandai stok pengajuan.", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Kirim notifikasi WhatsApp ke admin (non-blocking terhadap keberhasilan pengajuan).
	// Tetap terkirim walau warga menutup halaman sebelum respons diterima.
	ctx = context.WithoutCancel(ctx)
	cfg, cfgErr := s.configRepo.Get(ctx, s.pool)
	if cfgErr == nil {
		waStatus, waResp := s.waService.SendBorrowingNotification(ctx, cfg, created)
		_ = s.borrowingRepo.UpdateWhatsAppResult(ctx, s.pool, created.ID, waStatus, waResp)
		created.WhatsAppStatus = waStatus
	}
	// Respons ini dilihat warga: detail teknis gateway cukup tersimpan untuk admin.
	created.WhatsAppResponse = nil

	return created, nil
}

func (s *BorrowingService) Approve(ctx context.Context, id int64, input ApproveBorrowingInput, userID int64, userName string) (*models.Borrowing, error) {
	borrowDateStr := strings.TrimSpace(input.BorrowDate)
	if err := validateOptionalDate("Tanggal mulai pinjam", borrowDateStr); err != nil {
		return nil, err
	}

	var updated *models.Borrowing
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		b, err := s.borrowingRepo.GetByIDForUpdate(ctx, tx, id)
		if err != nil {
			return apperror.Internal("Gagal mengunci data pengajuan.", err)
		}
		if b == nil {
			return apperror.NotFound("Data pengajuan tidak ditemukan.")
		}
		if b.Status != "pending" {
			return apperror.Conflict("INVALID_STATE_TRANSITION", "Pengajuan ini sudah diproses sebelumnya.")
		}
		if b.ItemID == nil {
			return apperror.Conflict("INVALID_STATE_TRANSITION", "Barang terkait pengajuan ini sudah tidak tersedia di master barang.")
		}

		item, err := s.itemRepo.GetByIDForUpdate(ctx, tx, *b.ItemID)
		if err != nil {
			return apperror.Internal("Gagal mengunci data barang.", err)
		}
		if item == nil {
			return apperror.NotFound("Barang terkait tidak ditemukan.")
		}
		// Pengajuan baru sudah memotong stok saat dibuat. Pengajuan lama
		// (dibuat sebelum aturan ini) masih dipotong saat disetujui.
		reserved, err := s.borrowingRepo.IsStockReserved(ctx, tx, b.ID)
		if err != nil {
			return apperror.Internal("Gagal memeriksa stok pengajuan.", err)
		}
		if !reserved {
			if item.Stock < b.Quantity {
				return apperror.Conflict(
					"INSUFFICIENT_STOCK",
					fmt.Sprintf("Stok barang \"%s\" tidak mencukupi. Tersisa %d unit.", item.Name, item.Stock),
				)
			}
			if err := s.itemRepo.UpdateStock(ctx, tx, item.ID, item.Stock-b.Quantity); err != nil {
				return apperror.Internal("Gagal memperbarui stok barang.", err)
			}
			if err := s.borrowingRepo.SetStockReserved(ctx, tx, b.ID, true); err != nil {
				return apperror.Internal("Gagal menandai stok pengajuan.", err)
			}
		}

		effDays := b.DurationDays
		if b.BorrowType == "penyewaan" && b.RentalDurationDays > 0 {
			effDays = b.RentalDurationDays
		}
		if effDays <= 0 {
			effDays = 1
		}
		if borrowDateStr == "" {
			// Ikuti jadwal yang diminta warga; jika disetujui terlambat, mulai hari ini.
			borrowDateStr = todayWIB()
			if b.RequestedBorrowDate != nil && *b.RequestedBorrowDate > borrowDateStr {
				borrowDateStr = *b.RequestedBorrowDate
			}
		}
		borrowDateParsed, err := time.Parse("2006-01-02", borrowDateStr)
		if err != nil {
			return apperror.Validation("Format tanggal mulai pinjam harus YYYY-MM-DD.")
		}
		expectedReturn := borrowDateParsed.AddDate(0, 0, effDays).Format("2006-01-02")

		nextPaymentStatus := b.PaymentStatus
		if b.BorrowType == "penyewaan" {
			nextPaymentStatus = "verified"
		}

		updated, err = s.borrowingRepo.Approve(ctx, tx, b.ID, borrowDateStr, expectedReturn, strings.TrimSpace(input.Notes), nextPaymentStatus)
		if err != nil {
			return apperror.Internal("Gagal menyetujui pengajuan.", err)
		}

		_, err = s.txRepo.Create(ctx, tx, &models.Transaction{
			ItemID:     &item.ID,
			ItemName:   item.Name,
			Type:       "out",
			Quantity:   b.Quantity,
			Date:       time.Now(),
			UserID:     &userID,
			UserName:   userName,
			Notes:      fmt.Sprintf("Pengeluaran otomatis %s #%d (%s)", b.BorrowType, b.ID, b.BorrowerName),
			TotalPrice: b.RentalTotalPrice,
		})
		if err != nil {
			return apperror.Internal("Gagal mencatat transaksi barang keluar.", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *BorrowingService) Reject(ctx context.Context, id int64, notes string) (*models.Borrowing, error) {
	var updated *models.Borrowing
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		b, err := s.borrowingRepo.GetByIDForUpdate(ctx, tx, id)
		if err != nil {
			return apperror.Internal("Gagal mengunci data pengajuan.", err)
		}
		if b == nil {
			return apperror.NotFound("Data pengajuan tidak ditemukan.")
		}
		if b.Status != "pending" {
			return apperror.Conflict("INVALID_STATE_TRANSITION", "Pengajuan ini sudah diproses sebelumnya.")
		}

		nextPaymentStatus := b.PaymentStatus
		if b.BorrowType == "penyewaan" {
			nextPaymentStatus = "rejected"
		}

		if err := s.releaseReservedStock(ctx, tx, b); err != nil {
			return err
		}

		updated, err = s.borrowingRepo.Reject(ctx, tx, b.ID, strings.TrimSpace(notes), nextPaymentStatus)
		if err != nil {
			return apperror.Internal("Gagal menolak pengajuan.", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *BorrowingService) HideFromTracking(ctx context.Context, id int64) (*models.Borrowing, error) {
	updated, err := s.borrowingRepo.HideFromTracking(ctx, s.pool, id)
	if err != nil {
		return nil, apperror.Internal("Gagal menyembunyikan data dari tracking publik.", err)
	}
	if updated == nil {
		return nil, apperror.NotFound("Data pengajuan tidak ditemukan.")
	}
	return updated, nil
}

func (s *BorrowingService) RequestReturn(ctx context.Context, id int64, input RequestReturnInput) (*models.Borrowing, error) {
	cond := strings.TrimSpace(input.ConditionOnReturn)
	if cond == "" {
		return nil, apperror.Validation("Kondisi barang saat pengembalian wajib diisi.")
	}
	if err := validateMaxLen("Kondisi barang", cond, maxConditionChars); err != nil {
		return nil, err
	}

	var updated *models.Borrowing
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		b, err := s.borrowingRepo.GetByIDForUpdate(ctx, tx, id)
		if err != nil {
			return apperror.Internal("Gagal memeriksa data peminjaman.", err)
		}
		if b == nil || NormalizePhone(input.BorrowerPhone) == "" || NormalizePhone(input.BorrowerPhone) != NormalizePhone(b.BorrowerPhone) {
			return apperror.NotFound("Data peminjaman tidak ditemukan. Pastikan nomor HP sesuai dengan saat pengajuan.")
		}
		if b.Status != "borrowed" && b.Status != "approved" {
			return apperror.Conflict("INVALID_STATE_TRANSITION", "Pengembalian hanya dapat diajukan untuk barang yang sedang dipinjam.")
		}
		if b.ReturnRequestStatus == "pending" || b.ReturnRequestStatus == "verified" {
			return apperror.Conflict("INVALID_STATE_TRANSITION", "Pengajuan pengembalian untuk transaksi ini sudah dibuat.")
		}

		createdReturn, err := s.returnRepo.Create(ctx, tx, &models.PublicReturn{
			Type:              "linked",
			BorrowingID:       &b.ID,
			ItemID:            b.ItemID,
			ItemName:          b.ItemName,
			BorrowType:        b.BorrowType,
			ReturnerName:      b.BorrowerName,
			ReturnerPhone:     b.BorrowerPhone,
			ConditionOnReturn: cond,
			ReturnNotes:       strings.TrimSpace(input.ReturnNotes),
			ReturnPhotoURL:    input.ReturnPhotoURL,
			Status:            "pending",
		})
		if err != nil {
			return apperror.Internal("Gagal membuat pengajuan pengembalian.", err)
		}

		updated, err = s.borrowingRepo.SetReturnRequested(ctx, tx, b.ID, createdReturn.ID, cond, strings.TrimSpace(input.ReturnNotes), input.ReturnPhotoURL)
		if err != nil {
			return apperror.Internal("Gagal memperbarui status pengajuan pengembalian.", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	SanitizeBorrowingForPublic(updated)
	return updated, nil
}

func (s *BorrowingService) VerifyReturn(ctx context.Context, id int64, input VerifyReturnInput, userID int64, userName string) (*models.Borrowing, error) {
	var updated *models.Borrowing
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		b, err := s.borrowingRepo.GetByIDForUpdate(ctx, tx, id)
		if err != nil {
			return apperror.Internal("Gagal mengunci data peminjaman.", err)
		}
		if b == nil {
			return apperror.NotFound("Data peminjaman tidak ditemukan.")
		}

		updated, err = verifyBorrowingReturnTx(
			ctx, tx,
			s.borrowingRepo, s.itemRepo, s.txRepo, s.returnRepo,
			b, input.Approved, userID, userName, input.ConditionOnReturn, input.ReturnNotes,
		)
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// verifyBorrowingReturnTx adalah helper transaksional bersama untuk memverifikasi pengembalian yang terkait dengan borrowings.
func verifyBorrowingReturnTx(
	ctx context.Context,
	tx pgx.Tx,
	borrowingRepo *repository.BorrowingRepository,
	itemRepo *repository.ItemRepository,
	txRepo *repository.TransactionRepository,
	returnRepo *repository.PublicReturnRepository,
	b *models.Borrowing,
	approved bool,
	userID int64,
	userName string,
	condition string,
	notes string,
) (*models.Borrowing, error) {
	if b.Status != "borrowed" && b.Status != "approved" {
		return nil, apperror.Conflict("INVALID_STATE_TRANSITION", "Pengembalian hanya dapat diverifikasi untuk peminjaman yang masih aktif.")
	}

	cond := strings.TrimSpace(condition)
	retNotes := strings.TrimSpace(notes)

	if !approved {
		updated, err := borrowingRepo.VerifyReturnRejected(ctx, tx, b.ID, userName, retNotes)
		if err != nil {
			return nil, apperror.Internal("Gagal menolak pengajuan pengembalian.", err)
		}
		if b.LinkedReturnID != nil {
			if _, err := returnRepo.UpdateVerification(ctx, tx, *b.LinkedReturnID, "rejected", userName, cond, retNotes); err != nil {
				return nil, apperror.Internal("Gagal memperbarui status pengembalian publik.", err)
			}
		}
		return updated, nil
	}

	if b.ItemID != nil {
		item, err := itemRepo.GetByIDForUpdate(ctx, tx, *b.ItemID)
		if err != nil {
			return nil, apperror.Internal("Gagal mengunci data barang.", err)
		}
		if item != nil {
			if err := itemRepo.UpdateStock(ctx, tx, item.ID, item.Stock+b.Quantity); err != nil {
				return nil, apperror.Internal("Gagal mengembalikan stok barang.", err)
			}
			if _, err := txRepo.Create(ctx, tx, &models.Transaction{
				ItemID:     &item.ID,
				ItemName:   item.Name,
				Type:       "in",
				Quantity:   b.Quantity,
				Date:       time.Now(),
				UserID:     &userID,
				UserName:   userName,
				Notes:      fmt.Sprintf("Pengembalian %s #%d (%s)", b.BorrowType, b.ID, b.BorrowerName),
				TotalPrice: 0,
			}); err != nil {
				return nil, apperror.Internal("Gagal mencatat transaksi pengembalian stok.", err)
			}
		}
	}

	updated, err := borrowingRepo.VerifyReturnApproved(ctx, tx, b.ID, userName, cond, retNotes)
	if err != nil {
		return nil, apperror.Internal("Gagal memverifikasi pengembalian.", err)
	}

	if b.LinkedReturnID != nil {
		if _, err := returnRepo.UpdateVerification(ctx, tx, *b.LinkedReturnID, "verified", userName, cond, retNotes); err != nil {
			return nil, apperror.Internal("Gagal menyinkronkan status pengembalian publik.", err)
		}
	}

	return updated, nil
}
