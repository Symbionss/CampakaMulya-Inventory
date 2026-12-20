package service

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-campakamulya/backend/internal/models"
	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/pkg/apperror"
	"inventory-campakamulya/backend/pkg/upload"
)

type UpdateConfigInput struct {
	RentalQRISLink          string
	RentalQRISImageURL      *string
	AdminWhatsAppNumber     string
	WhatsAppAPIURL          string
	WhatsAppAPIToken        string
	WhatsAppMessageTemplate string
}

type ConfigService struct {
	pool       *pgxpool.Pool
	configRepo *repository.ConfigRepository
	uploadDir  string
}

func NewConfigService(pool *pgxpool.Pool, configRepo *repository.ConfigRepository, uploadDir string) *ConfigService {
	return &ConfigService{
		pool:       pool,
		configRepo: configRepo,
		uploadDir:  uploadDir,
	}
}

func (s *ConfigService) GetPublic(ctx context.Context) (*models.PublicConfigPublicDTO, error) {
	cfg, err := s.configRepo.Get(ctx, s.pool)
	if err != nil {
		return nil, apperror.Internal("Gagal mengambil konfigurasi publik.", err)
	}
	return &models.PublicConfigPublicDTO{
		RentalQRISLink:      cfg.RentalQRISLink,
		RentalQRISImageURL:  cfg.RentalQRISImageURL,
		AdminWhatsAppNumber: cfg.AdminWhatsAppNumber,
	}, nil
}

func (s *ConfigService) GetAdmin(ctx context.Context) (*models.PublicConfigAdminDTO, error) {
	cfg, err := s.configRepo.Get(ctx, s.pool)
	if err != nil {
		return nil, apperror.Internal("Gagal mengambil pengaturan sistem.", err)
	}
	return toAdminConfigDTO(cfg), nil
}

func (s *ConfigService) Update(ctx context.Context, input UpdateConfigInput) (*models.PublicConfigAdminDTO, error) {
	if err := firstError(
		validateMaxLen("Nomor WhatsApp admin", strings.TrimSpace(input.AdminWhatsAppNumber), 30),
		validateOptionalHTTPURL("URL gateway WhatsApp", strings.TrimSpace(input.WhatsAppAPIURL)),
	); err != nil {
		return nil, err
	}

	current, err := s.configRepo.Get(ctx, s.pool)
	if err != nil {
		return nil, apperror.Internal("Gagal membaca pengaturan saat ini.", err)
	}

	nextQRISImage := current.RentalQRISImageURL
	if input.RentalQRISImageURL != nil && *input.RentalQRISImageURL != "" {
		nextQRISImage = *input.RentalQRISImageURL
	}

	nextToken := current.WhatsAppAPIToken
	if trimmedToken := strings.TrimSpace(input.WhatsAppAPIToken); trimmedToken != "" {
		nextToken = trimmedToken
	}

	saved, err := s.configRepo.Upsert(ctx, s.pool, &models.PublicConfig{
		ID:                      1,
		RentalQRISLink:          strings.TrimSpace(input.RentalQRISLink),
		RentalQRISImageURL:      nextQRISImage,
		AdminWhatsAppNumber:     strings.TrimSpace(input.AdminWhatsAppNumber),
		WhatsAppAPIURL:          strings.TrimSpace(input.WhatsAppAPIURL),
		WhatsAppAPIToken:        nextToken,
		WhatsAppMessageTemplate: strings.TrimSpace(input.WhatsAppMessageTemplate),
	})
	if err != nil {
		return nil, apperror.Internal("Gagal menyimpan pengaturan sistem.", err)
	}

	if current.RentalQRISImageURL != "" && saved.RentalQRISImageURL != current.RentalQRISImageURL {
		upload.DeleteByURL(s.uploadDir, current.RentalQRISImageURL)
	}

	return toAdminConfigDTO(saved), nil
}

func toAdminConfigDTO(cfg *models.PublicConfig) *models.PublicConfigAdminDTO {
	return &models.PublicConfigAdminDTO{
		ID:                         cfg.ID,
		RentalQRISLink:             cfg.RentalQRISLink,
		RentalQRISImageURL:         cfg.RentalQRISImageURL,
		AdminWhatsAppNumber:        cfg.AdminWhatsAppNumber,
		WhatsAppAPIURL:             cfg.WhatsAppAPIURL,
		WhatsAppAPITokenConfigured: strings.TrimSpace(cfg.WhatsAppAPIToken) != "",
		WhatsAppMessageTemplate:    cfg.WhatsAppMessageTemplate,
	}
}
