package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"inventory-campakamulya/backend/internal/config"
	"inventory-campakamulya/backend/internal/handler"
)

func newTestRouter(t *testing.T, uploadDir string) http.Handler {
	t.Helper()
	cfg := &config.Config{
		JWTSecret:          "router-test-secret",
		UploadDir:          uploadDir,
		MaxUploadMB:        5,
		CORSAllowedOrigins: []string{"http://localhost:5173"},
	}

	return New(cfg, Handlers{
		Health:      handler.NewHealthHandler(nil),
		Auth:        handler.NewAuthHandler(nil),
		Item:        handler.NewItemHandler(nil, uploadDir, 5),
		Transaction: handler.NewTransactionHandler(nil),
		Borrowing:   handler.NewBorrowingHandler(nil, uploadDir, 5),
		Return:      handler.NewReturnHandler(nil, uploadDir, 5),
		Config:      handler.NewConfigHandler(nil, uploadDir, 5),
		Dashboard:   handler.NewDashboardHandler(nil),
	})
}

func TestRouterSecurityAndStaticFiles(t *testing.T) {
	uploadDir := t.TempDir()
	itemsDir := filepath.Join(uploadDir, "items")
	if err := os.MkdirAll(itemsDir, 0o755); err != nil {
		t.Fatalf("mkdir items: %v", err)
	}
	if err := os.WriteFile(filepath.Join(itemsDir, "sample.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatalf("write sample file: %v", err)
	}

	r := newTestRouter(t, uploadDir)

	t.Run("health endpoint reports degraded 503 when pool is nil", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected 503, got %d", rec.Code)
		}
	})

	t.Run("directory listing under /uploads/ is blocked", func(t *testing.T) {
		for _, path := range []string{"/uploads/", "/uploads/items/"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected 404 for %s, got %d", path, rec.Code)
			}
		}
	})

	t.Run("static uploaded file is served", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/uploads/items/sample.txt", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("unknown api route returns JSON 404 envelope", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/nonexistent", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("expected valid JSON body: %v", err)
		}
		if body["success"] != false {
			t.Fatalf("expected success=false, got %v", body["success"])
		}
	})

	t.Run("CORS preflight returns 204 for allowed origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/items", nil)
		req.Header.Set("Origin", "http://localhost:5173")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d", rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
			t.Fatalf("missing ACAO header")
		}
	})

	t.Run("all protected admin endpoints reject unauthenticated requests with 401", func(t *testing.T) {
		protectedRoutes := []struct {
			method string
			path   string
		}{
			{http.MethodGet, "/api/auth/me"},
			{http.MethodPost, "/api/auth/change-password"},
			{http.MethodPost, "/api/items"},
			{http.MethodPut, "/api/items/1"},
			{http.MethodDelete, "/api/items/1"},
			{http.MethodGet, "/api/transactions"},
			{http.MethodPost, "/api/transactions/in"},
			{http.MethodPost, "/api/transactions/out"},
			{http.MethodPatch, "/api/borrowings/1/approve"},
			{http.MethodPatch, "/api/borrowings/1/reject"},
			{http.MethodPatch, "/api/borrowings/1/hide-from-tracking"},
			{http.MethodPost, "/api/borrowings/1/verify-return"},
			{http.MethodGet, "/api/returns-public"},
			{http.MethodPost, "/api/returns-public/1/verify"},
			{http.MethodGet, "/api/admin/public-config"},
			{http.MethodPut, "/api/public-config"},
			{http.MethodGet, "/api/dashboard/summary"},
		}

		for _, rt := range protectedRoutes {
			req := httptest.NewRequest(rt.method, rt.path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s %s: expected 401 without JWT, got %d", rt.method, rt.path, rec.Code)
			}
		}
	})
}
