package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/models"
	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/pkg/apperror"
	"inventory-campakamulya/backend/pkg/upload"
)

type ItemInput struct {
	Name        string
	Code        string
	Category    string
	Stock       int
	MinStock    int
	Condition   string
	Location    string
	Price       float64
	ServiceMode string
	ImageURL    *string
	// RemoveImage menghapus foto lama saat edit (diabaikan jika ada foto baru).
	RemoveImage bool
}

type ItemService struct {
	pool      *pgxpool.Pool
	itemRepo  *repository.ItemRepository
	txRepo    *repository.TransactionRepository
	uploadDir string
}

func NewItemService(pool *pgxpool.Pool, itemRepo *repository.ItemRepository, txRepo *repository.TransactionRepository, uploadDir string) *ItemService {
	return &ItemService{
		pool:      pool,
		itemRepo:  itemRepo,
		txRepo:    txRepo,
		uploadDir: uploadDir,
	}
}

func (s *ItemService) List(ctx context.Context, filter repository.ItemFilter) ([]models.Item, int64, error) {
	items, total, err := s.itemRepo.List(ctx, s.pool, filter)
	if err != nil {
		return nil, 0, apperror.Internal("Gagal mengambil daftar barang.", err)
	}
	return items, total, nil
}

func (s *ItemService) GetByID(ctx context.Context, id int64) (*models.Item, error) {
	item, err := s.itemRepo.GetByID(ctx, s.pool, id)
	if err != nil {
		return nil, apperror.Internal("Gagal mengambil detail barang.", err)
	}
	if item == nil {
		return nil, apperror.NotFound("Barang tidak ditemukan.")
	}
	return item, nil
}

func (s *ItemService) Create(ctx context.Context, input ItemInput, userID int64, userName string) (*models.Item, error) {
	normalized, err := normalizeAndValidateItem(input)
	if err != nil {
		return nil, err
	}

	var created *models.Item
	err = database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		created, err = s.itemRepo.Create(ctx, tx, normalized)
		if err != nil {
			if isUniqueViolation(err) {
				return apperror.Conflict("DUPLICATE_CODE", "Kode barang sudah digunakan oleh barang lain.")
			}
			return apperror.Internal("Gagal menyimpan data barang.", err)
		}
		if created.Stock == 0 {
			return nil
		}
		// Stok awal ikut tercatat supaya riwayat transaksi selalu cocok dengan stok.
		if _, err := s.txRepo.Create(ctx, tx, &models.Transaction{
			ItemID:   &created.ID,
			ItemName: created.Name,
			Type:     "in",
			Quantity: created.Stock,
			Date:     time.Now(),
			UserID:   &userID,
			UserName: userName,
			Notes:    "Stok awal barang baru",
		}); err != nil {
			return apperror.Internal("Gagal mencatat stok awal barang.", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *ItemService) Update(ctx context.Context, id int64, input ItemInput) (*models.Item, error) {
	existing, err := s.itemRepo.GetByID(ctx, s.pool, id)
	if err != nil {
		return nil, apperror.Internal("Gagal memeriksa data barang.", err)
	}
	if existing == nil {
		return nil, apperror.NotFound("Barang tidak ditemukan.")
	}

	normalized, err := normalizeAndValidateItem(input)
	if err != nil {
		return nil, err
	}
	normalized.ID = id
	// Stok tidak diubah lewat edit data barang: perubahan stok wajib lewat
	// Barang Masuk/Keluar supaya selalu tercatat di riwayat transaksi.
	normalized.Stock = existing.Stock
	if normalized.ImageURL == nil && !input.RemoveImage {
		normalized.ImageURL = existing.ImageURL
	}

	updated, err := s.itemRepo.Update(ctx, s.pool, normalized)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperror.Conflict("DUPLICATE_CODE", "Kode barang sudah digunakan oleh barang lain.")
		}
		return nil, apperror.Internal("Gagal memperbarui data barang.", err)
	}

	if existing.ImageURL != nil && (updated.ImageURL == nil || *existing.ImageURL != *updated.ImageURL) {
		upload.DeleteByURL(s.uploadDir, *existing.ImageURL)
	}
	return updated, nil
}

func (s *ItemService) Delete(ctx context.Context, id int64) error {
	// Baris barang dikunci supaya tidak ada pengajuan baru yang masuk di antara
	// pemeriksaan peminjaman aktif dan penghapusan.
	var existing *models.Item
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		existing, err = s.itemRepo.GetByIDForUpdate(ctx, tx, id)
		if err != nil {
			return apperror.Internal("Gagal memeriksa data barang.", err)
		}
		if existing == nil {
			return apperror.NotFound("Barang tidak ditemukan.")
		}

		hasActive, err := s.itemRepo.HasActiveBorrowings(ctx, tx, id)
		if err != nil {
			return apperror.Internal("Gagal memeriksa peminjaman aktif barang.", err)
		}
		if hasActive {
			return apperror.Conflict(
				"INVALID_STATE_TRANSITION",
				"Barang tidak dapat dihapus karena masih memiliki pengajuan atau peminjaman aktif.",
			)
		}

		if _, err := s.itemRepo.Delete(ctx, tx, id); err != nil {
			return apperror.Internal("Gagal menghapus barang.", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if existing.ImageURL != nil {
		upload.DeleteByURL(s.uploadDir, *existing.ImageURL)
	}
	return nil
}

func normalizeAndValidateItem(input ItemInput) (*models.Item, error) {
	name := strings.TrimSpace(input.Name)
	code := strings.TrimSpace(input.Code)
	category := strings.TrimSpace(input.Category)
	condition := strings.TrimSpace(input.Condition)
	location := strings.TrimSpace(input.Location)
	mode := strings.TrimSpace(input.ServiceMode)

	if name == "" {
		return nil, apperror.Validation("Nama barang wajib diisi.")
	}
	if code == "" {
		return nil, apperror.Validation("Kode barang wajib diisi.")
	}
	if category == "" {
		category = "Umum"
	}
	if condition == "" {
		condition = "Baik"
	}
	if mode == "" {
		mode = "borrow"
	}
	// Satu barang hanya punya satu layanan: dipinjam gratis ATAU disewa.
	if mode != "borrow" && mode != "rent" {
		return nil, apperror.Validation("Mode layanan barang harus 'borrow' (pinjam) atau 'rent' (sewa).")
	}
	if input.Stock < 0 {
		return nil, apperror.Validation("Stok barang tidak boleh kurang dari 0.")
	}
	if input.MinStock < 0 {
		return nil, apperror.Validation("Stok minimum tidak boleh kurang dari 0.")
	}
	if input.Stock > maxDBInt || input.MinStock > maxDBInt {
		return nil, apperror.Validation("Jumlah stok terlalu besar.")
	}
	if err := firstError(
		validateMaxLen("Nama barang", name, 200),
		validateMaxLen("Kode barang", code, 100),
		validateMaxLen("Kategori", category, 100),
		validateMaxLen("Kondisi barang", condition, maxConditionChars),
		validateMaxLen("Lokasi", location, 150),
	); err != nil {
		return nil, err
	}
	price := input.Price
	if mode == "borrow" {
		// Barang pinjam gratis tidak punya tarif.
		price = 0
	} else if price <= 0 {
		return nil, apperror.Validation("Harga sewa per hari wajib diisi untuk barang yang bisa disewa.")
	} else if err := validateMoney("Harga sewa", price); err != nil {
		return nil, err
	}

	return &models.Item{
		Name:        name,
		Code:        code,
		Category:    category,
		Stock:       input.Stock,
		MinStock:    input.MinStock,
		Condition:   condition,
		Location:    location,
		Price:       price,
		ImageURL:    input.ImageURL,
		ServiceMode: mode,
	}, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
