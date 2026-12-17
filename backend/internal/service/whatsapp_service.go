package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"inventory-campakamulya/backend/internal/models"
)

const defaultWATemplate = "Halo Admin Desa Campaka Mulya, ada pengajuan {borrow_type} baru dari {borrower_name} ({borrower_phone}) untuk barang \"{item_name}\" sebanyak {quantity} unit. Status: {status}."

type WhatsAppService struct {
	client *http.Client
}

func NewWhatsAppService() *WhatsAppService {
	return &WhatsAppService{
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

// SendBorrowingNotification mengirim notifikasi pengajuan baru ke gateway WhatsApp admin.
// Kegagalan pengiriman tidak membatalkan pengajuan, melainkan mengembalikan status "failed"/"skipped".
func (s *WhatsAppService) SendBorrowingNotification(ctx context.Context, cfg *models.PublicConfig, b *models.Borrowing) (string, string) {
	if cfg == nil || strings.TrimSpace(cfg.WhatsAppAPIURL) == "" || strings.TrimSpace(cfg.AdminWhatsAppNumber) == "" {
		return "skipped", "Gateway WhatsApp atau nomor admin belum dikonfigurasi."
	}

	tmpl := strings.TrimSpace(cfg.WhatsAppMessageTemplate)
	if tmpl == "" {
		tmpl = defaultWATemplate
	}

	replacer := strings.NewReplacer(
		"{borrow_type}", b.BorrowType,
		"{borrower_name}", b.BorrowerName,
		"{borrower_phone}", b.BorrowerPhone,
		"{item_name}", b.ItemName,
		"{quantity}", fmt.Sprintf("%d", b.Quantity),
		"{status}", b.Status,
	)
	message := replacer.Replace(tmpl)

	payload := map[string]string{
		"target":  strings.TrimSpace(cfg.AdminWhatsAppNumber),
		"phone":   strings.TrimSpace(cfg.AdminWhatsAppNumber),
		"message": message,
	}
	bodyBytes, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSpace(cfg.WhatsAppAPIURL), bytes.NewReader(bodyBytes))
	if err != nil {
		return "failed", fmt.Sprintf("URL gateway WhatsApp tidak valid: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token := strings.TrimSpace(cfg.WhatsAppAPIToken); token != "" {
		req.Header.Set("Authorization", token)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return "failed", fmt.Sprintf("Gagal menghubungi gateway WhatsApp: %v", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	respText := strings.TrimSpace(string(respBytes))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if respText == "" {
			respText = fmt.Sprintf("HTTP %d OK", resp.StatusCode)
		}
		return "sent", respText
	}

	return "failed", fmt.Sprintf("HTTP %d: %s", resp.StatusCode, respText)
}
