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

type CreatePublicReturnInput struct {
	BorrowingID       *int64
	ItemID            *int64
	BorrowType        string
	ReturnerName      string
	ReturnerPhone     string
	ConditionOnReturn string
	ReturnNotes       string
	ReturnPhotoURL    *string
}

type VerifyPublicReturnInput struct {
	Approved          bool   `json:"approved"`
	ConditionOnReturn string `json:"condition_on_return"`
	ReturnNotes       string `json:"return_notes"`
	Quantity          int    `json:"quantity"`
}

type ReturnService struct {
	pool          *pgxpool.Pool
	returnRepo    *repository.PublicReturnRepository
	borrowingRepo *repository.BorrowingRepository
	itemRepo      *repository.ItemRepository
	txRepo        *repository.TransactionRepository
}

func NewReturnService(
	pool *pgxpool.Pool,
	returnRepo *repository.PublicReturnRepository,
	borrowingRepo *repository.BorrowingRepository,
	itemRepo *repository.ItemRepository,
	txRepo *repository.TransactionRepository,
) *ReturnService {
	return &ReturnService{
		pool:          pool,
		returnRepo:    returnRepo,
		borrowingRepo: borrowingRepo,
		itemRepo:      itemRepo,
		txRepo:        txRepo,
	}
}

func (s *ReturnService) List(ctx context.Context, filter repository.PublicReturnFilter) ([]models.PublicReturn, int64, error) {
	list, total, err := s.returnRepo.List(ctx, s.pool, filter)
	if err != nil {
		return nil, 0, apperror.Internal("Gagal mengambil daftar pengembalian publik.", err)
	}
	return list, total, nil
}

func (s *ReturnService) Create(ctx context.Context, input CreatePublicReturnInput) (*models.PublicReturn, error) {
	returnerName := strings.TrimSpace(input.ReturnerName)
	returnerPhone := strings.TrimSpace(input.ReturnerPhone)
	cond := strings.TrimSpace(input.ConditionOnReturn)
	borrowType := strings.TrimSpace(input.BorrowType)

	if returnerName == "" {
		return nil, apperror.Validation("Nama pengembali wajib diisi.")
	}
	if returnerPhone == "" {
		return nil, apperror.Validation("Nomor HP pengembali wajib diisi.")
	}
	if cond == "" {
		return nil, apperror.Validation("Kondisi barang saat dikembalikan wajib diisi.")
	}
	if borrowType == "" {
		borrowType = "peminjaman"
	}
	if borrowType != "peminjaman" && borrowType != "penyewaan" {
		return nil, apperror.Validation("Jenis layanan harus 'peminjaman' atau 'penyewaan'.")
	}

	var created *models.PublicReturn
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		if input.BorrowingID != nil && *input.BorrowingID > 0 {
			b, err := s.borrowingRepo.GetByIDForUpdate(ctx, tx, *input.BorrowingID)
			if err != nil {
				return apperror.Internal("Gagal memeriksa data peminjaman.", err)
			}
			if b == nil {
				return apperror.NotFound("Data peminjaman tidak ditemukan.")
			}
			if b.Status != "borrowed" && b.Status != "approved" {
				return apperror.Conflict("INVALID_STATE_TRANSITION", "Pengajuan pengembalian hanya berlaku untuk peminjaman aktif.")
			}
			if b.ReturnRequestStatus == "pending" || b.ReturnRequestStatus == "verified" {
				return apperror.Conflict("INVALID_STATE_TRANSITION", "Pengajuan pengembalian untuk transaksi ini sudah ada.")
			}

			pr, err := s.returnRepo.Create(ctx, tx, &models.PublicReturn{
				Type:              "linked",
				BorrowingID:       &b.ID,
				ItemID:            b.ItemID,
				ItemName:          b.ItemName,
				BorrowType:        b.BorrowType,
				ReturnerName:      returnerName,
				ReturnerPhone:     returnerPhone,
				ConditionOnReturn: cond,
				ReturnNotes:       strings.TrimSpace(input.ReturnNotes),
				ReturnPhotoURL:    input.ReturnPhotoURL,
				Status:            "pending",
			})
			if err != nil {
				return apperror.Internal("Gagal menyimpan pengajuan pengembalian.", err)
			}

			if _, err := s.borrowingRepo.SetReturnRequested(ctx, tx, b.ID, pr.ID, cond, strings.TrimSpace(input.ReturnNotes), input.ReturnPhotoURL); err != nil {
				return apperror.Internal("Gagal menautkan pengajuan pengembalian.", err)
			}
			created = pr
			return nil
		}

		if input.ItemID == nil || *input.ItemID <= 0 {
			return apperror.Validation("Barang wajib dipilih untuk pengembalian mandiri.")
		}
		item, err := s.itemRepo.GetByID(ctx, tx, *input.ItemID)
		if err != nil {
			return apperror.Internal("Gagal memeriksa data barang.", err)
		}
		if item == nil {
			return apperror.NotFound("Barang tidak ditemukan.")
		}

		pr, err := s.returnRepo.Create(ctx, tx, &models.PublicReturn{
			Type:              "standalone",
			BorrowingID:       nil,
			ItemID:            &item.ID,
			ItemName:          item.Name,
			BorrowType:        borrowType,
			ReturnerName:      returnerName,
			ReturnerPhone:     returnerPhone,
			ConditionOnReturn: cond,
			ReturnNotes:       strings.TrimSpace(input.ReturnNotes),
			ReturnPhotoURL:    input.ReturnPhotoURL,
			Status:            "pending",
		})
		if err != nil {
			return apperror.Internal("Gagal menyimpan pengajuan pengembalian.", err)
		}
		created = pr
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *ReturnService) Verify(ctx context.Context, id int64, input VerifyPublicReturnInput, userID int64, userName string) (*models.PublicReturn, error) {
	var updated *models.PublicReturn
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		pr, err := s.returnRepo.GetByIDForUpdate(ctx, tx, id)
		if err != nil {
			return apperror.Internal("Gagal mengunci data pengembalian.", err)
		}
		if pr == nil {
			return apperror.NotFound("Data pengembalian tidak ditemukan.")
		}
		if pr.Status != "pending" {
			return apperror.Conflict("INVALID_STATE_TRANSITION", "Pengembalian ini sudah diverifikasi sebelumnya.")
		}

		if pr.BorrowingID != nil {
			b, err := s.borrowingRepo.GetByIDForUpdate(ctx, tx, *pr.BorrowingID)
			if err != nil {
				return apperror.Internal("Gagal mengunci data peminjaman terkait.", err)
			}
			if b != nil && (b.Status == "borrowed" || b.Status == "approved") {
				if _, err := verifyBorrowingReturnTx(
					ctx, tx,
					s.borrowingRepo, s.itemRepo, s.txRepo, s.returnRepo,
					b, input.Approved, userID, userName, input.ConditionOnReturn, input.ReturnNotes,
				); err != nil {
					return err
				}
				updated, err = s.returnRepo.GetByIDForUpdate(ctx, tx, pr.ID)
				if err != nil {
					return apperror.Internal("Gagal memuat ulang status pengembalian.", err)
				}
				return nil
			}
		}

		nextStatus := "rejected"
		if input.Approved {
			nextStatus = "verified"
			qty := input.Quantity
			if qty <= 0 {
				qty = 1
			}
			if pr.ItemID != nil {
				item, err := s.itemRepo.GetByIDForUpdate(ctx, tx, *pr.ItemID)
				if err != nil {
					return apperror.Internal("Gagal mengunci data barang.", err)
				}
				if item != nil {
					if err := s.itemRepo.UpdateStock(ctx, tx, item.ID, item.Stock+qty); err != nil {
						return apperror.Internal("Gagal menambah stok barang.", err)
					}
					if _, err := s.txRepo.Create(ctx, tx, &models.Transaction{
						ItemID:     &item.ID,
						ItemName:   item.Name,
						Type:       "in",
						Quantity:   qty,
						Date:       time.Now(),
						UserID:     &userID,
						UserName:   userName,
						Notes:      fmt.Sprintf("Pengembalian mandiri #%d (%s)", pr.ID, pr.ReturnerName),
						TotalPrice: 0,
					}); err != nil {
						return apperror.Internal("Gagal mencatat transaksi pengembalian.", err)
					}
				}
			}
		}

		updated, err = s.returnRepo.UpdateVerification(ctx, tx, pr.ID, nextStatus, userName, strings.TrimSpace(input.ConditionOnReturn), strings.TrimSpace(input.ReturnNotes))
		if err != nil {
			return apperror.Internal("Gagal memperbarui status pengembalian.", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}
