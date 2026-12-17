package handler

import (
	"net/http"
	"strconv"
	"strings"

	"inventory-campakamulya/backend/internal/middleware"
	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/internal/service"
	"inventory-campakamulya/backend/pkg/apperror"
	"inventory-campakamulya/backend/pkg/response"
)

type ReturnHandler struct {
	returnService *service.ReturnService
	uploadDir     string
	maxUploadMB   int64
}

func NewReturnHandler(returnService *service.ReturnService, uploadDir string, maxUploadMB int64) *ReturnHandler {
	return &ReturnHandler{
		returnService: returnService,
		uploadDir:     uploadDir,
		maxUploadMB:   maxUploadMB,
	}
}

func (h *ReturnHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, limit := parsePagination(r, 20)

	list, total, err := h.returnService.List(r.Context(), repository.PublicReturnFilter{
		Status: q.Get("status"),
		Search: q.Get("search"),
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		handleError(w, err)
		return
	}

	response.SuccessWithMeta(w, "Daftar pengajuan pengembalian berhasil diambil.", list, response.Meta{
		Page:  page,
		Limit: limit,
		Total: total,
	})
}

func (h *ReturnHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.CreatePublicReturnInput

	if isMultipart(r) {
		if err := parseMultipartWithLimit(w, r, h.maxUploadMB); err != nil {
			handleError(w, err)
			return
		}

		if rawBorrowingID := strings.TrimSpace(r.FormValue("borrowing_id")); rawBorrowingID != "" {
			parsed, err := strconv.ParseInt(rawBorrowingID, 10, 64)
			if err != nil || parsed <= 0 {
				handleError(w, apperror.Validation("ID peminjaman tidak valid."))
				return
			}
			input.BorrowingID = &parsed
		}
		if rawItemID := strings.TrimSpace(r.FormValue("item_id")); rawItemID != "" {
			parsed, err := strconv.ParseInt(rawItemID, 10, 64)
			if err != nil || parsed <= 0 {
				handleError(w, apperror.Validation("ID barang tidak valid."))
				return
			}
			input.ItemID = &parsed
		}

		saved, err := saveOptionalUploadedImage(r, "return_photo", h.uploadDir, "returns", h.maxUploadMB)
		if err != nil {
			handleError(w, err)
			return
		}
		if saved != nil {
			input.ReturnPhotoURL = &saved.URL
		}

		input.BorrowType = r.FormValue("borrow_type")
		input.ReturnerName = r.FormValue("returner_name")
		input.ReturnerPhone = r.FormValue("returner_phone")
		input.ConditionOnReturn = r.FormValue("condition_on_return")
		input.ReturnNotes = r.FormValue("return_notes")
	} else {
		var req struct {
			BorrowingID       *int64 `json:"borrowing_id"`
			ItemID            *int64 `json:"item_id"`
			BorrowType        string `json:"borrow_type"`
			ReturnerName      string `json:"returner_name"`
			ReturnerPhone     string `json:"returner_phone"`
			ConditionOnReturn string `json:"condition_on_return"`
			ReturnNotes       string `json:"return_notes"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			handleError(w, err)
			return
		}
		input = service.CreatePublicReturnInput{
			BorrowingID:       req.BorrowingID,
			ItemID:            req.ItemID,
			BorrowType:        req.BorrowType,
			ReturnerName:      req.ReturnerName,
			ReturnerPhone:     req.ReturnerPhone,
			ConditionOnReturn: req.ConditionOnReturn,
			ReturnNotes:       req.ReturnNotes,
		}
	}

	created, err := h.returnService.Create(r.Context(), input)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Created(w, "Pengajuan pengembalian barang berhasil dikirim.", created)
}

func (h *ReturnHandler) Verify(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetAuthClaims(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi login tidak valid.")
		return
	}

	id, err := parseIDParam(r, "id")
	if err != nil {
		handleError(w, err)
		return
	}

	req := service.VerifyPublicReturnInput{Approved: true, Quantity: 1}
	if r.ContentLength > 0 {
		if err := decodeJSON(w, r, &req); err != nil {
			handleError(w, err)
			return
		}
	}

	updated, err := h.returnService.Verify(r.Context(), id, req, claims.UserID, claims.FullName)
	if err != nil {
		handleError(w, err)
		return
	}

	msg := "Pengembalian berhasil diverifikasi."
	if !req.Approved {
		msg = "Pengajuan pengembalian ditolak."
	}
	response.Success(w, msg, updated)
}
