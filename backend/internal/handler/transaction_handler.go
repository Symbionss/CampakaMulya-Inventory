package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"inventory-campakamulya/backend/internal/middleware"
	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/internal/service"
	"inventory-campakamulya/backend/pkg/apperror"
	"inventory-campakamulya/backend/pkg/response"
)

type TransactionHandler struct {
	txService *service.TransactionService
}

func NewTransactionHandler(txService *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{txService: txService}
}

type stockTransactionRequest struct {
	ItemID     int64   `json:"item_id"`
	Quantity   int     `json:"quantity"`
	Date       string  `json:"date"`
	Notes      string  `json:"notes"`
	TotalPrice float64 `json:"total_price"`
}

func (h *TransactionHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, limit := parsePagination(r, 50)

	var itemID *int64
	if rawItemID := strings.TrimSpace(q.Get("item_id")); rawItemID != "" {
		parsed, err := strconv.ParseInt(rawItemID, 10, 64)
		if err != nil || parsed <= 0 {
			handleError(w, apperror.Validation("Parameter item_id tidak valid."))
			return
		}
		itemID = &parsed
	}

	list, total, err := h.txService.List(r.Context(), repository.TransactionFilter{
		Type:     q.Get("type"),
		ItemID:   itemID,
		DateFrom: q.Get("date_from"),
		DateTo:   q.Get("date_to"),
		Search:   q.Get("search"),
		Page:     page,
		Limit:    limit,
	})
	if err != nil {
		handleError(w, err)
		return
	}

	response.SuccessWithMeta(w, "Riwayat transaksi berhasil diambil.", list, response.Meta{
		Page:  page,
		Limit: limit,
		Total: total,
	})
}

func (h *TransactionHandler) StockIn(w http.ResponseWriter, r *http.Request) {
	h.record(w, r, "in", "Transaksi barang masuk berhasil dicatat.")
}

func (h *TransactionHandler) StockOut(w http.ResponseWriter, r *http.Request) {
	h.record(w, r, "out", "Transaksi barang keluar berhasil dicatat.")
}

func (h *TransactionHandler) record(w http.ResponseWriter, r *http.Request, txType, successMsg string) {
	claims, ok := middleware.GetAuthClaims(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi login tidak valid.")
		return
	}

	var req stockTransactionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		handleError(w, err)
		return
	}

	var parsedDate *time.Time
	if raw := strings.TrimSpace(req.Date); raw != "" {
		t, err := parseFlexibleTime(raw)
		if err != nil {
			handleError(w, apperror.Validation("Format tanggal transaksi tidak valid."))
			return
		}
		parsedDate = &t
	}

	res, err := h.txService.RecordMovement(r.Context(), txType, service.StockTransactionInput{
		ItemID:     req.ItemID,
		Quantity:   req.Quantity,
		Date:       parsedDate,
		Notes:      req.Notes,
		TotalPrice: req.TotalPrice,
	}, claims.UserID, claims.FullName)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Created(w, successMsg, res)
}

func parseFlexibleTime(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", raw)
}
