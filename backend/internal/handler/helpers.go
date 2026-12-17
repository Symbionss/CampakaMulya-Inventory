package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"inventory-campakamulya/backend/pkg/apperror"
	"inventory-campakamulya/backend/pkg/response"
	"inventory-campakamulya/backend/pkg/upload"
)

func handleError(w http.ResponseWriter, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		response.Error(w, appErr.Status, appErr.Code, appErr.Message, appErr.Details)
		return
	}
	response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB untuk payload JSON
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return apperror.Validation("Format data JSON tidak valid.")
	}
	return nil
}

func parseIDParam(r *http.Request, name string) (int64, error) {
	raw := chi.URLParam(r, name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, apperror.Validation("ID tidak valid.")
	}
	return id, nil
}

func parsePagination(r *http.Request, defaultLimit int) (int, int) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page <= 0 {
		page = 1
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = defaultLimit
	}
	return page, limit
}

func isMultipart(r *http.Request) bool {
	return strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data")
}

func parseMultipartWithLimit(w http.ResponseWriter, r *http.Request, maxUploadMB int64) error {
	maxRequestBytes := (maxUploadMB + 2) * 1024 * 1024
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	if err := r.ParseMultipartForm(maxRequestBytes); err != nil {
		return apperror.New(
			http.StatusRequestEntityTooLarge,
			"FILE_TOO_LARGE",
			"Ukuran permintaan atau file melebihi batas yang diizinkan.",
		)
	}
	return nil
}

func saveOptionalUploadedImage(r *http.Request, fieldName, uploadDir, subdir string, maxUploadMB int64) (*upload.SavedFile, error) {
	file, header, err := r.FormFile(fieldName)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return nil, nil
		}
		return nil, apperror.Validation("Gagal membaca file yang diunggah.")
	}
	defer file.Close()

	return upload.SaveImage(file, header, uploadDir, subdir, maxUploadMB)
}
