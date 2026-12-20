package service

import (
	"context"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"inventory-campakamulya/backend/internal/middleware"
	"inventory-campakamulya/backend/internal/models"
	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/pkg/apperror"
)

type AuthService struct {
	pool           *pgxpool.Pool
	userRepo       *repository.UserRepository
	jwtSecret      string
	jwtExpiryHours int
}

func NewAuthService(pool *pgxpool.Pool, userRepo *repository.UserRepository, jwtSecret string, jwtExpiryHours int) *AuthService {
	return &AuthService{
		pool:           pool,
		userRepo:       userRepo,
		jwtSecret:      jwtSecret,
		jwtExpiryHours: jwtExpiryHours,
	}
}

type LoginResult struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, apperror.Validation("Username dan password wajib diisi.")
	}

	user, err := s.userRepo.GetByUsername(ctx, s.pool, username)
	if err != nil {
		return nil, apperror.Internal("Gagal memproses login.", err)
	}
	if user == nil {
		return nil, apperror.Unauthorized("INVALID_CREDENTIALS", "Username atau password salah.")
	}
	if user.Status != "active" {
		return nil, apperror.Forbidden("Akun Anda sedang dinonaktifkan. Hubungi administrator.")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, apperror.Unauthorized("INVALID_CREDENTIALS", "Username atau password salah.")
	}

	now := time.Now()
	claims := middleware.AuthClaims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		FullName: user.FullName,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(s.jwtExpiryHours) * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, apperror.Internal("Gagal membuat token sesi.", err)
	}

	return &LoginResult{
		Token: signed,
		User:  user,
	}, nil
}

func (s *AuthService) GetMe(ctx context.Context, userID int64) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, s.pool, userID)
	if err != nil {
		return nil, apperror.Internal("Gagal mengambil profil pengguna.", err)
	}
	if user == nil {
		return nil, apperror.NotFound("Pengguna tidak ditemukan.")
	}
	return user, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string) error {
	if currentPassword == "" || newPassword == "" {
		return apperror.Validation("Password lama dan password baru wajib diisi.")
	}
	if len(newPassword) < 6 {
		return apperror.Validation("Password baru minimal terdiri dari 6 karakter.")
	}
	// Batas bcrypt adalah 72 byte.
	if len(newPassword) > 72 {
		return apperror.Validation("Password baru maksimal 72 karakter.")
	}

	user, err := s.userRepo.GetByID(ctx, s.pool, userID)
	if err != nil {
		return apperror.Internal("Gagal memeriksa akun pengguna.", err)
	}
	if user == nil {
		return apperror.NotFound("Pengguna tidak ditemukan.")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		// Bukan 401: panel admin menganggap 401 sebagai sesi habis dan langsung logout.
		return apperror.Validation("Password lama tidak sesuai.")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return apperror.Internal("Gagal mengamankan password baru.", err)
	}

	if err := s.userRepo.UpdatePasswordHash(ctx, s.pool, userID, string(hashed)); err != nil {
		return apperror.Internal("Gagal memperbarui password.", err)
	}
	return nil
}
