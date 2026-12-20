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

type ItemHandler struct {
	itemService *service.ItemService
	uploadDir   string
	maxUploadMB int64
}

func NewItemHandler(itemService *service.ItemService, uploadDir string, maxUploadMB int64) *ItemHandler {
	return &ItemHandler{
		itemService: itemService,
		uploadDir:   uploadDir,
		maxUploadMB: maxUploadMB,
	}
}

type itemJSONRequest struct {
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Category    string  `json:"category"`
	Stock       int     `json:"stock"`
	MinStock    int     `json:"min_stock"`
	Condition   string  `json:"condition"`
	Location    string  `json:"location"`
	Price       float64 `json:"price"`
	ServiceMode string  `json:"service_mode"`
	RemoveImage bool    `json:"remove_image"`
}

func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, limit := parsePagination(r, 50)
	availableOnly := strings.EqualFold(q.Get("available_only"), "true")

	items, total, err := h.itemService.List(r.Context(), repository.ItemFilter{
		Search:        q.Get("search"),
		Category:      q.Get("category"),
		ServiceMode:   q.Get("service_mode"),
		AvailableOnly: availableOnly,
		Page:          page,
		Limit:         limit,
	})
	if err != nil {
		handleError(w, err)
		return
	}

	response.SuccessWithMeta(w, "Daftar barang berhasil diambil.", items, response.Meta{
		Page:  page,
		Limit: limit,
		Total: total,
	})
}

func (h *ItemHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		handleError(w, err)
		return
	}

	item, err := h.itemService.GetByID(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Detail barang berhasil diambil.", item)
}

func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetAuthClaims(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi login tidak valid.")
		return
	}

	input, err := h.parseItemInput(w, r)
	if err != nil {
		handleError(w, err)
		return
	}

	created, err := h.itemService.Create(r.Context(), input, claims.UserID, claims.FullName)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Created(w, "Barang berhasil ditambahkan.", created)
}

func (h *ItemHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		handleError(w, err)
		return
	}

	input, err := h.parseItemInput(w, r)
	if err != nil {
		handleError(w, err)
		return
	}

	updated, err := h.itemService.Update(r.Context(), id, input)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Data barang berhasil diperbarui.", updated)
}

func (h *ItemHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		handleError(w, err)
		return
	}

	if err := h.itemService.Delete(r.Context(), id); err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Barang berhasil dihapus.", nil)
}

func (h *ItemHandler) parseItemInput(w http.ResponseWriter, r *http.Request) (service.ItemInput, error) {
	if isMultipart(r) {
		if err := parseMultipartWithLimit(w, r, h.maxUploadMB); err != nil {
			return service.ItemInput{}, err
		}

		stock, err := parseIntDefault(r.FormValue("stock"), 0)
		if err != nil {
			return service.ItemInput{}, apperror.Validation("Stok barang harus berupa angka.")
		}
		minStock, err := parseIntDefault(r.FormValue("min_stock"), 0)
		if err != nil {
			return service.ItemInput{}, apperror.Validation("Stok minimum harus berupa angka.")
		}
		price, err := parseFloatDefault(r.FormValue("price"), 0)
		if err != nil {
			return service.ItemInput{}, apperror.Validation("Harga sewa harus berupa angka.")
		}

		var imageURL *string
		saved, err := saveOptionalUploadedImage(r, "image", h.uploadDir, "items", h.maxUploadMB)
		if err != nil {
			return service.ItemInput{}, err
		}
		if saved != nil {
			imageURL = &saved.URL
		}

		return service.ItemInput{
			Name:        r.FormValue("name"),
			Code:        r.FormValue("code"),
			Category:    r.FormValue("category"),
			Stock:       stock,
			MinStock:    minStock,
			Condition:   r.FormValue("condition"),
			Location:    r.FormValue("location"),
			Price:       price,
			ServiceMode: r.FormValue("service_mode"),
			ImageURL:    imageURL,
			RemoveImage: r.FormValue("remove_image") == "true",
		}, nil
	}

	var req itemJSONRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return service.ItemInput{}, err
	}

	return service.ItemInput{
		Name:        req.Name,
		Code:        req.Code,
		Category:    req.Category,
		Stock:       req.Stock,
		MinStock:    req.MinStock,
		Condition:   req.Condition,
		Location:    req.Location,
		Price:       req.Price,
		ServiceMode: req.ServiceMode,
		RemoveImage: req.RemoveImage,
	}, nil
}

func parseIntDefault(raw string, def int) (int, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return def, nil
	}
	return strconv.Atoi(trimmed)
}

func parseFloatDefault(raw string, def float64) (float64, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return def, nil
	}
	return strconv.ParseFloat(trimmed, 64)
}
