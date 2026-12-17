package response

import (
	"encoding/json"
	"net/http"
)

// Meta memuat informasi pagination untuk respons daftar.
type Meta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

// ErrorDetail memuat kode error terstruktur dan detail opsional.
type ErrorDetail struct {
	Code    string `json:"code"`
	Details any    `json:"details,omitempty"`
}

// Envelope adalah format respons JSON standar sesuai API-SPEC.md.
type Envelope struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    any          `json:"data,omitempty"`
	Meta    *Meta        `json:"meta,omitempty"`
	Error   *ErrorDetail `json:"error,omitempty"`
}

// JSON menulis payload JSON dengan status HTTP tertentu.
func JSON(w http.ResponseWriter, status int, payload Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// Success mengirim respons sukses 200 OK.
func Success(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// SuccessWithMeta mengirim respons sukses 200 OK beserta metadata pagination.
func SuccessWithMeta(w http.ResponseWriter, message string, data any, meta Meta) {
	JSON(w, http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    &meta,
	})
}

// Created mengirim respons sukses 201 Created.
func Created(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusCreated, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error mengirim respons gagal terstruktur.
func Error(w http.ResponseWriter, status int, code, message string, details ...any) {
	var detailVal any
	if len(details) > 0 {
		detailVal = details[0]
	}
	JSON(w, status, Envelope{
		Success: false,
		Message: message,
		Error: &ErrorDetail{
			Code:    code,
			Details: detailVal,
		},
	})
}
