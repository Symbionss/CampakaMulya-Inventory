package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"inventory-campakamulya/backend/internal/models"
)

func TestWhatsAppServiceSendBorrowingNotification(t *testing.T) {
	wa := NewWhatsAppService()
	borrowing := &models.Borrowing{
		ID:            10,
		BorrowType:    "penyewaan",
		ItemName:      "Tenda Acara",
		BorrowerName:  "Budi Santoso",
		BorrowerPhone: "081234567890",
		Quantity:      2,
		Status:        "pending",
	}

	t.Run("skips when gateway url or admin number is empty", func(t *testing.T) {
		status, _ := wa.SendBorrowingNotification(context.Background(), &models.PublicConfig{}, borrowing)
		if status != "skipped" {
			t.Fatalf("expected skipped, got %s", status)
		}
	})

	t.Run("sends formatted message and token header on 200 OK", func(t *testing.T) {
		var gotAuth string
		var gotPayload map[string]string

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotAuth = r.Header.Get("Authorization")
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &gotPayload)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"queued"}`))
		}))
		defer srv.Close()

		cfg := &models.PublicConfig{
			AdminWhatsAppNumber:     "6281234567890",
			WhatsAppAPIURL:          srv.URL,
			WhatsAppAPIToken:        "secret-wa-token",
			WhatsAppMessageTemplate: "Halo {borrower_name}, {borrow_type} {item_name} x{quantity} ({status})",
		}

		status, resp := wa.SendBorrowingNotification(context.Background(), cfg, borrowing)
		if status != "sent" {
			t.Fatalf("expected sent, got %s (%s)", status, resp)
		}
		if gotAuth != "secret-wa-token" {
			t.Fatalf("expected token header, got %q", gotAuth)
		}
		if gotPayload["message"] != "Halo Budi Santoso, penyewaan Tenda Acara x2 (pending)" {
			t.Fatalf("unexpected formatted message: %q", gotPayload["message"])
		}
	})

	t.Run("returns failed when gateway returns 500", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("gateway error"))
		}))
		defer srv.Close()

		cfg := &models.PublicConfig{
			AdminWhatsAppNumber: "6281234567890",
			WhatsAppAPIURL:      srv.URL,
		}

		status, resp := wa.SendBorrowingNotification(context.Background(), cfg, borrowing)
		if status != "failed" || !strings.Contains(resp, "500") {
			t.Fatalf("expected failed with HTTP 500, got %s (%s)", status, resp)
		}
	})
}
