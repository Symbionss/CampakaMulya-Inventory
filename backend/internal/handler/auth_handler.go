package handler

import (
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"inventory-campakamulya/backend/internal/middleware"
	"inventory-campakamulya/backend/internal/service"
	"inventory-campakamulya/backend/pkg/apperror"
	"inventory-campakamulya/backend/pkg/response"
)

type AuthHandler struct {
	authService *service.AuthService
	limiter     *service.LoginLimiter
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService, limiter: service.NewLoginLimiter()}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		handleError(w, err)
		return
	}

	ip := clientIP(r)
	if locked, wait := h.limiter.Check(ip, req.Username); locked {
		writeTooManyAttempts(w, wait)
		return
	}

	res, err := h.authService.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) && appErr.Code == "INVALID_CREDENTIALS" {
			remaining, lockedFor := h.limiter.RecordFailure(ip, req.Username)
			if lockedFor > 0 {
				writeTooManyAttempts(w, lockedFor)
				return
			}
			if remaining <= 2 {
				response.Error(w, http.StatusUnauthorized, appErr.Code,
					fmt.Sprintf("%s Sisa %d percobaan sebelum login dikunci sementara.", appErr.Message, remaining))
				return
			}
		}
		handleError(w, err)
		return
	}

	h.limiter.RecordSuccess(ip, req.Username)
	response.Success(w, "Login berhasil.", res)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetAuthClaims(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi login tidak valid.")
		return
	}

	user, err := h.authService.GetMe(r.Context(), claims.UserID)
	if err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Profil pengguna berhasil diambil.", user)
}

func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetAuthClaims(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi login tidak valid.")
		return
	}

	var req changePasswordRequest
	if err := decodeJSON(w, r, &req); err != nil {
		handleError(w, err)
		return
	}

	if err := h.authService.ChangePassword(r.Context(), claims.UserID, req.CurrentPassword, req.NewPassword); err != nil {
		handleError(w, err)
		return
	}

	response.Success(w, "Password berhasil diperbarui.", nil)
}

func writeTooManyAttempts(w http.ResponseWriter, wait time.Duration) {
	minutes := int(math.Ceil(wait.Minutes()))
	if minutes < 1 {
		minutes = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	response.Error(w, http.StatusTooManyRequests, "TOO_MANY_ATTEMPTS",
		fmt.Sprintf("Terlalu banyak percobaan login yang gagal. Coba lagi dalam %d menit.", minutes))
}

// clientIP mengambil IP pengguna. Header X-Real-IP (diisi Nginx) hanya dipercaya
// bila permintaan datang dari jaringan lokal/privat, yaitu dari proxy kita sendiri.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	remote := net.ParseIP(host)
	if remote != nil && (remote.IsLoopback() || remote.IsPrivate()) {
		if real := strings.TrimSpace(r.Header.Get("X-Real-IP")); net.ParseIP(real) != nil {
			return real
		}
	}
	return host
}
