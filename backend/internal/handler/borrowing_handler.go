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

type BorrowingHandler struct {
	borrowingService *service.BorrowingService
	uploadDir        string
	maxUploadMB      int64
}

func NewBorrowingHandler(borrowingService *service.BorrowingService, uploadDir string, maxUploadMB int64) *BorrowingHandler {
	return &BorrowingHandler{
		borrowingService: borrowingService,
		uploadDir:        uploadDir,
		maxUploadMB:      maxUploadMB,
	}
}

type createBorrowingJSONRequest struct {
	BorrowType          string `json:"borrow_type"`
	ItemID              int64  `json:"item_id"`
	BorrowerName        string `json:"borrower_name"`
	BorrowerPhone       string `json:"borrower_phone"`
	BorrowerAddress     string `json:"borrower_address"`
	Quantity            int    `json:"quantity"`
	RequestedBorrowDate string `json:"requested_borrow_date"`
	DurationDays        int    `json:"duration_days"`
	RentalDurationDays  int    `json:"rental_duration_days"`
	Notes               string `json:"notes"`
}

func (h *BorrowingHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, limit := parsePagination(r, 20)
	_, isAdmin := middleware.GetAuthClaims(r.Context())
	includeHidden := isAdmin && strings.EqualFold(q.Get("include_hidden"), "true")

	list, total, err := h.borrowingService.List(r.Context(), repository.BorrowingFilter{
		Search:        q.Get("search"),
		Phone:         q.Get("phone"),
		Status:        q.Get("status"),
		BorrowType:    q.Get("borrow_type"),
		IncludeHidden: includeHidden,
		Page:          page,
		Limit:         limit,
	}, isAdmin)
	if err != nil {
		handleError(w, err)
		return
	}

	response.SuccessWithMeta(w, "Daftar pengajuan berhasil diambil.", list, response.Meta{
		Page:  page,
		Limit: limit,
		Total: total,
	})
}

func (h *BorrowingHandler) Create(w http.ResponseWriter, r *http.Request) {
	input, err := h.parseCreateInput(w, r)
	if err != nil {
		handleError(w, err)
		return
	}

	created, err := h.borrowingService.Create(r.Context(), input)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Created(w, "Pengajuan berhasil dikirim. Silakan tunggu persetujuan admin desa.", created)
}

func (h *BorrowingHandler) Approve(w http.ResponseWriter, r *http.Request) {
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

	var req service.ApproveBorrowingInput
	if r.ContentLength > 0 {
		if err := decodeJSON(w, r, &req); err != nil {
			handleError(w, err)
			return
		}
	}

	updated, err := h.borrowingService.Approve(r.Context(), id, req, claims.UserID, claims.FullName)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Pengajuan disetujui dan stok barang telah diperbarui.", updated)
}

func (h *BorrowingHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		handleError(w, err)
		return
	}

	var req service.RejectBorrowingInput
	if r.ContentLength > 0 {
		if err := decodeJSON(w, r, &req); err != nil {
			handleError(w, err)
			return
		}
	}

	updated, err := h.borrowingService.Reject(r.Context(), id, req.Notes)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Pengajuan telah ditolak.", updated)
}

func (h *BorrowingHandler) HideFromTracking(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		handleError(w, err)
		return
	}

	updated, err := h.borrowingService.HideFromTracking(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Data disembunyikan dari daftar tracking publik.", updated)
}

func (h *BorrowingHandler) RequestReturn(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		handleError(w, err)
		return
	}

	var input service.RequestReturnInput
	if isMultipart(r) {
		if err := parseMultipartWithLimit(w, r, h.maxUploadMB); err != nil {
			handleError(w, err)
			return
		}
		saved, err := saveOptionalUploadedImage(r, "return_photo", h.uploadDir, "returns", h.maxUploadMB)
		if err != nil {
			handleError(w, err)
			return
		}
		if saved != nil {
			input.ReturnPhotoURL = &saved.URL
		}
		input.BorrowerPhone = r.FormValue("borrower_phone")
		input.ConditionOnReturn = r.FormValue("condition_on_return")
		input.ReturnNotes = r.FormValue("return_notes")
	} else {
		var req struct {
			BorrowerPhone     string `json:"borrower_phone"`
			ConditionOnReturn string `json:"condition_on_return"`
			ReturnNotes       string `json:"return_notes"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			handleError(w, err)
			return
		}
		input.BorrowerPhone = req.BorrowerPhone
		input.ConditionOnReturn = req.ConditionOnReturn
		input.ReturnNotes = req.ReturnNotes
	}

	updated, err := h.borrowingService.RequestReturn(r.Context(), id, input)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Pengajuan pengembalian berhasil dikirim. Menunggu verifikasi admin.", updated)
}

func (h *BorrowingHandler) VerifyReturn(w http.ResponseWriter, r *http.Request) {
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

	req := service.VerifyReturnInput{Approved: true}
	if r.ContentLength > 0 {
		if err := decodeJSON(w, r, &req); err != nil {
			handleError(w, err)
			return
		}
	}

	updated, err := h.borrowingService.VerifyReturn(r.Context(), id, req, claims.UserID, claims.FullName)
	if err != nil {
		handleError(w, err)
		return
	}

	msg := "Pengembalian diverifikasi dan stok barang telah dikembalikan."
	if !req.Approved {
		msg = "Pengajuan pengembalian ditolak. Peminjam dapat mengajukan ulang."
	}
	response.Success(w, msg, updated)
}

func (h *BorrowingHandler) parseCreateInput(w http.ResponseWriter, r *http.Request) (service.CreateBorrowingInput, error) {
	if isMultipart(r) {
		if err := parseMultipartWithLimit(w, r, h.maxUploadMB); err != nil {
			return service.CreateBorrowingInput{}, err
		}

		itemID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("item_id")), 10, 64)
		if err != nil || itemID <= 0 {
			return service.CreateBorrowingInput{}, apperror.Validation("Barang wajib dipilih.")
		}
		quantity, err := parseIntDefault(r.FormValue("quantity"), 1)
		if err != nil {
			return service.CreateBorrowingInput{}, apperror.Validation("Jumlah barang harus berupa angka.")
		}
		durationDays, err := parseIntDefault(r.FormValue("duration_days"), 0)
		if err != nil {
			return service.CreateBorrowingInput{}, apperror.Validation("Durasi peminjaman harus berupa angka.")
		}
		rentalDays, err := parseIntDefault(r.FormValue("rental_duration_days"), 0)
		if err != nil {
			return service.CreateBorrowingInput{}, apperror.Validation("Durasi sewa harus berupa angka.")
		}

		var proofURL, proofName *string
		saved, err := saveOptionalUploadedImage(r, "payment_proof", h.uploadDir, "payments", h.maxUploadMB)
		if err != nil {
			return service.CreateBorrowingInput{}, err
		}
		if saved != nil {
			proofURL = &saved.URL
			proofName = &saved.OriginalName
		}

		return service.CreateBorrowingInput{
			BorrowType:          r.FormValue("borrow_type"),
			ItemID:              itemID,
			BorrowerName:        r.FormValue("borrower_name"),
			BorrowerPhone:       r.FormValue("borrower_phone"),
			BorrowerAddress:     r.FormValue("borrower_address"),
			Quantity:            quantity,
			RequestedBorrowDate: r.FormValue("requested_borrow_date"),
			DurationDays:        durationDays,
			RentalDurationDays:  rentalDays,
			Notes:               r.FormValue("notes"),
			PaymentProofURL:     proofURL,
			PaymentProofName:    proofName,
		}, nil
	}

	var req createBorrowingJSONRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return service.CreateBorrowingInput{}, err
	}

	return service.CreateBorrowingInput{
		BorrowType:          req.BorrowType,
		ItemID:              req.ItemID,
		BorrowerName:        req.BorrowerName,
		BorrowerPhone:       req.BorrowerPhone,
		BorrowerAddress:     req.BorrowerAddress,
		Quantity:            req.Quantity,
		RequestedBorrowDate: req.RequestedBorrowDate,
		DurationDays:        req.DurationDays,
		RentalDurationDays:  req.RentalDurationDays,
		Notes:               req.Notes,
	}, nil
}
