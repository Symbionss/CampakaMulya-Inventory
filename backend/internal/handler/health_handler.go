package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-campakamulya/backend/pkg/response"
)

// HealthHandler menangani pengecekan status server dan koneksi database.
type HealthHandler struct {
	pool *pgxpool.Pool
}

// NewHealthHandler membuat instance HealthHandler.
func NewHealthHandler(pool *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{pool: pool}
}

// Check memverifikasi bahwa server HTTP dan PostgreSQL dalam kondisi siap.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC().Format(time.RFC3339)

	if h.pool == nil {
		response.JSON(w, http.StatusServiceUnavailable, response.Envelope{
			Success: false,
			Message: "Database belum terhubung.",
			Data: map[string]any{
				"status":    "degraded",
				"database":  "disconnected",
				"timestamp": now,
			},
			Error: &response.ErrorDetail{Code: "DATABASE_UNAVAILABLE"},
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	if err := h.pool.Ping(ctx); err != nil {
		response.JSON(w, http.StatusServiceUnavailable, response.Envelope{
			Success: false,
			Message: "Koneksi ke database PostgreSQL terputus.",
			Data: map[string]any{
				"status":    "degraded",
				"database":  "disconnected",
				"timestamp": now,
			},
			Error: &response.ErrorDetail{Code: "DATABASE_UNAVAILABLE"},
		})
		return
	}

	response.Success(w, "Server berjalan normal.", map[string]any{
		"status":    "ok",
		"database":  "connected",
		"timestamp": now,
	})
}
