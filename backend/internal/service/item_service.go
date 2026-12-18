package service

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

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
	uploadDir string
}

func NewItemService(pool *pgxpool.Pool, itemRepo *repository.ItemRepository, uploadDir string) *ItemService {
	return &ItemService{
		pool:      pool,
		itemRepo:  itemRepo,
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

func (s *ItemService) Create(ctx context.Context, input ItemInput) (*models.Item, error) {
	normalized, err := normalizeAndValidateItem(input)
	if err != nil {
		return nil, err
	}

	created, err := s.itemRepo.Create(ctx, s.pool, normalized)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperror.Conflict("DUPLICATE_CODE", "Kode barang sudah digunakan oleh barang lain.")
		}
		return nil, apperror.Internal("Gagal menyimpan data barang.", err)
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
	existing, err := s.itemRepo.GetByID(ctx, s.pool, id)
	if err != nil {
		return apperror.Internal("Gagal memeriksa data barang.", err)
	}
	if existing == nil {
		return apperror.NotFound("Barang tidak ditemukan.")
	}

	hasActive, err := s.itemRepo.HasActiveBorrowings(ctx, s.pool, id)
	if err != nil {
		return apperror.Internal("Gagal memeriksa peminjaman aktif barang.", err)
	}
	if hasActive {
		return apperror.Conflict(
			"INVALID_STATE_TRANSITION",
			"Barang tidak dapat dihapus karena masih memiliki pengajuan atau peminjaman aktif.",
		)
	}

	deleted, err := s.itemRepo.Delete(ctx, s.pool, id)
	if err != nil {
		return apperror.Internal("Gagal menghapus barang.", err)
	}
	if !deleted {
		return apperror.NotFound("Barang tidak ditemukan.")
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
	if mode != "borrow" && mode != "rent" && mode != "both" {
		return nil, apperror.Validation("Mode layanan barang harus 'borrow', 'rent', atau 'both'.")
	}
	if input.Stock < 0 {
		return nil, apperror.Validation("Stok barang tidak boleh kurang dari 0.")
	}
	if input.MinStock < 0 {
		return nil, apperror.Validation("Stok minimum tidak boleh kurang dari 0.")
	}
	price := input.Price
	if mode == "borrow" {
		// Barang pinjam gratis tidak punya tarif.
		price = 0
	} else if price <= 0 {
		return nil, apperror.Validation("Harga sewa per hari wajib diisi untuk barang yang bisa disewa.")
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
