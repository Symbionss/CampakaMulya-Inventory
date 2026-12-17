package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/models"
)

type ConfigRepository struct{}

func NewConfigRepository() *ConfigRepository {
	return &ConfigRepository{}
}

func (r *ConfigRepository) Get(ctx context.Context, db database.DBTX) (*models.PublicConfig, error) {
	const query = `
		SELECT id, rental_qris_link, rental_qris_image_url, admin_whatsapp_number,
		       whatsapp_api_url, whatsapp_api_token, whatsapp_message_template
		FROM public_config
		WHERE id = 1
		LIMIT 1`

	var c models.PublicConfig
	err := db.QueryRow(ctx, query).Scan(
		&c.ID, &c.RentalQRISLink, &c.RentalQRISImageURL, &c.AdminWhatsAppNumber,
		&c.WhatsAppAPIURL, &c.WhatsAppAPIToken, &c.WhatsAppMessageTemplate,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &models.PublicConfig{ID: 1}, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *ConfigRepository) Upsert(ctx context.Context, db database.DBTX, cfg *models.PublicConfig) (*models.PublicConfig, error) {
	const query = `
		INSERT INTO public_config (
			id, rental_qris_link, rental_qris_image_url, admin_whatsapp_number,
			whatsapp_api_url, whatsapp_api_token, whatsapp_message_template
		)
		VALUES (1, $1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET
			rental_qris_link = EXCLUDED.rental_qris_link,
			rental_qris_image_url = EXCLUDED.rental_qris_image_url,
			admin_whatsapp_number = EXCLUDED.admin_whatsapp_number,
			whatsapp_api_url = EXCLUDED.whatsapp_api_url,
			whatsapp_api_token = EXCLUDED.whatsapp_api_token,
			whatsapp_message_template = EXCLUDED.whatsapp_message_template
		RETURNING id, rental_qris_link, rental_qris_image_url, admin_whatsapp_number,
		          whatsapp_api_url, whatsapp_api_token, whatsapp_message_template`

	var out models.PublicConfig
	err := db.QueryRow(
		ctx, query,
		cfg.RentalQRISLink, cfg.RentalQRISImageURL, cfg.AdminWhatsAppNumber,
		cfg.WhatsAppAPIURL, cfg.WhatsAppAPIToken, cfg.WhatsAppMessageTemplate,
	).Scan(
		&out.ID, &out.RentalQRISLink, &out.RentalQRISImageURL, &out.AdminWhatsAppNumber,
		&out.WhatsAppAPIURL, &out.WhatsAppAPIToken, &out.WhatsAppMessageTemplate,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
