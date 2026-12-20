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

type StockTransactionInput struct {
	ItemID     int64
	Quantity   int
	Date       *time.Time
	Notes      string
	TotalPrice float64
}

type StockTransactionResult struct {
	Transaction *models.Transaction `json:"transaction"`
	CurrentStock int                `json:"current_stock"`
}

type TransactionService struct {
	pool     *pgxpool.Pool
	txRepo   *repository.TransactionRepository
	itemRepo *repository.ItemRepository
}

func NewTransactionService(
	pool *pgxpool.Pool,
	txRepo *repository.TransactionRepository,
	itemRepo *repository.ItemRepository,
) *TransactionService {
	return &TransactionService{
		pool:     pool,
		txRepo:   txRepo,
		itemRepo: itemRepo,
	}
}

func (s *TransactionService) List(ctx context.Context, filter repository.TransactionFilter) ([]models.Transaction, int64, error) {
	filter.DateFrom, filter.DateTo = strings.TrimSpace(filter.DateFrom), strings.TrimSpace(filter.DateTo)
	if err := firstError(
		validateOptionalDate("Tanggal awal", filter.DateFrom),
		validateOptionalDate("Tanggal akhir", filter.DateTo),
	); err != nil {
		return nil, 0, err
	}
	list, total, err := s.txRepo.List(ctx, s.pool, filter)
	if err != nil {
		return nil, 0, apperror.Internal("Gagal mengambil riwayat transaksi.", err)
	}
	return list, total, nil
}

func (s *TransactionService) RecordMovement(
	ctx context.Context,
	txType string,
	input StockTransactionInput,
	userID int64,
	userName string,
) (*StockTransactionResult, error) {
	if txType != "in" && txType != "out" {
		return nil, apperror.Validation("Tipe transaksi tidak valid.")
	}
	if input.ItemID <= 0 {
		return nil, apperror.Validation("Barang wajib dipilih.")
	}
	if input.Quantity <= 0 {
		return nil, apperror.Validation("Jumlah barang harus lebih dari 0.")
	}
	if input.TotalPrice < 0 {
		return nil, apperror.Validation("Total harga tidak boleh negatif.")
	}
	if err := validateMoney("Total harga", input.TotalPrice); err != nil {
		return nil, err
	}
	if input.Quantity > maxDBInt {
		return nil, apperror.Validation("Jumlah barang terlalu besar.")
	}

	txDate := time.Now()
	if input.Date != nil {
		txDate = *input.Date
	}

	var result StockTransactionResult
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		item, err := s.itemRepo.GetByIDForUpdate(ctx, tx, input.ItemID)
		if err != nil {
			return apperror.Internal("Gagal mengunci data barang.", err)
		}
		if item == nil {
			return apperror.NotFound("Barang tidak ditemukan.")
		}

		newStock := item.Stock + input.Quantity
		if txType == "out" {
			if item.Stock < input.Quantity {
				return apperror.Conflict(
					"INSUFFICIENT_STOCK",
					fmt.Sprintf("Stok barang \"%s\" tidak mencukupi. Tersisa %d unit.", item.Name, item.Stock),
				)
			}
			newStock = item.Stock - input.Quantity
		}
		if newStock > maxDBInt {
			return apperror.Validation("Jumlah stok terlalu besar.")
		}

		if err := s.itemRepo.UpdateStock(ctx, tx, item.ID, newStock); err != nil {
			return apperror.Internal("Gagal memperbarui stok barang.", err)
		}

		createdTx, err := s.txRepo.Create(ctx, tx, &models.Transaction{
			ItemID:     &item.ID,
			ItemName:   item.Name,
			Type:       txType,
			Quantity:   input.Quantity,
			Date:       txDate,
			UserID:     &userID,
			UserName:   userName,
			Notes:      strings.TrimSpace(input.Notes),
			TotalPrice: input.TotalPrice,
		})
		if err != nil {
			return apperror.Internal("Gagal mencatat riwayat transaksi.", err)
		}

		result.Transaction = createdTx
		result.CurrentStock = newStock
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}
