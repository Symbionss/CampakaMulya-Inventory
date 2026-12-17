package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
	"time"

	"inventory-campakamulya/backend/pkg/response"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

// Recovery menangkap panic pada handler agar server tidak berhenti mendadak.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[PANIC] %s %s: %v\n%s", r.Method, r.URL.Path, rec, debug.Stack())
				response.Error(
					w,
					http.StatusInternalServerError,
					"INTERNAL_ERROR",
					"Terjadi kesalahan pada server. Silakan coba beberapa saat lagi.",
				)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// RequestLogger mencatat ringkasan setiap request HTTP yang masuk.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("[HTTP] %s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}
