package handler

import (
	"net/http"

	"inventory-campakamulya/backend/internal/service"
	"inventory-campakamulya/backend/pkg/response"
)

type ConfigHandler struct {
	configService *service.ConfigService
	uploadDir     string
	maxUploadMB   int64
}

func NewConfigHandler(configService *service.ConfigService, uploadDir string, maxUploadMB int64) *ConfigHandler {
	return &ConfigHandler{
		configService: configService,
		uploadDir:     uploadDir,
		maxUploadMB:   maxUploadMB,
	}
}

func (h *ConfigHandler) GetPublic(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.configService.GetPublic(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	response.Success(w, "Konfigurasi publik berhasil diambil.", cfg)
}

func (h *ConfigHandler) GetAdmin(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.configService.GetAdmin(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	response.Success(w, "Pengaturan berhasil diambil.", cfg)
}

func (h *ConfigHandler) Update(w http.ResponseWriter, r *http.Request) {
	var input service.UpdateConfigInput

	if isMultipart(r) {
		if err := parseMultipartWithLimit(w, r, h.maxUploadMB); err != nil {
			handleError(w, err)
			return
		}
		saved, err := saveOptionalUploadedImage(r, "rental_qris_image", h.uploadDir, "qris", h.maxUploadMB)
		if err != nil {
			handleError(w, err)
			return
		}
		if saved != nil {
			input.RentalQRISImageURL = &saved.URL
		}
		input.RentalQRISLink = r.FormValue("rental_qris_link")
		input.AdminWhatsAppNumber = r.FormValue("admin_whatsapp_number")
		input.WhatsAppAPIURL = r.FormValue("whatsapp_api_url")
		input.WhatsAppAPIToken = r.FormValue("whatsapp_api_token")
		input.WhatsAppMessageTemplate = r.FormValue("whatsapp_message_template")
	} else {
		var req struct {
			RentalQRISLink          string `json:"rental_qris_link"`
			RentalQRISImageURL      string `json:"rental_qris_image_url"`
			AdminWhatsAppNumber     string `json:"admin_whatsapp_number"`
			WhatsAppAPIURL          string `json:"whatsapp_api_url"`
			WhatsAppAPIToken        string `json:"whatsapp_api_token"`
			WhatsAppMessageTemplate string `json:"whatsapp_message_template"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			handleError(w, err)
			return
		}
		var qrisImg *string
		if req.RentalQRISImageURL != "" {
			qrisImg = &req.RentalQRISImageURL
		}
		input = service.UpdateConfigInput{
			RentalQRISLink:          req.RentalQRISLink,
			RentalQRISImageURL:      qrisImg,
			AdminWhatsAppNumber:     req.AdminWhatsAppNumber,
			WhatsAppAPIURL:          req.WhatsAppAPIURL,
			WhatsAppAPIToken:        req.WhatsAppAPIToken,
			WhatsAppMessageTemplate: req.WhatsAppMessageTemplate,
		}
	}

	updated, err := h.configService.Update(r.Context(), input)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Pengaturan berhasil disimpan.", updated)
}
