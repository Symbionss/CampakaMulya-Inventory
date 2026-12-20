package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh konfigurasi aplikasi backend.
type Config struct {
	Port               string
	DatabaseURL        string
	JWTSecret          string
	JWTExpiryHours     int
	UploadDir          string
	MaxUploadMB        int64
	CORSAllowedOrigins []string
	// Batas pengajuan warga; 0 menonaktifkan.
	PendingExpiryDays  int
	MaxPendingPerPhone int
	MaxDailyPerPhone   int
}

// Load membaca variabel lingkungan dari .env (jika ada) dan OS environment.
func Load() (*Config, error) {
	// Muat .env dari direktori kerja saat ini atau parent directory (root repo) jika tersedia.
	for _, envPath := range []string{".env", "../.env"} {
		if _, err := os.Stat(envPath); err == nil {
			_ = godotenv.Load(envPath)
			break
		}
	}

	port := getEnv("PORT", "8080")
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL belum diatur")
	}

	jwtSecret := strings.TrimSpace(getEnv("JWT_SECRET", "dev_secret_ubah_di_produksi"))

	jwtExpiryHours, err := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	if err != nil || jwtExpiryHours <= 0 {
		jwtExpiryHours = 24
	}

	uploadDir := getEnv("UPLOAD_DIR", "./uploads")
	maxUploadMB, err := strconv.ParseInt(getEnv("MAX_UPLOAD_MB", "5"), 10, 64)
	if err != nil || maxUploadMB <= 0 {
		maxUploadMB = 5
	}

	rawOrigins := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")
	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return &Config{
		Port:               port,
		DatabaseURL:        dbURL,
		JWTSecret:          jwtSecret,
		JWTExpiryHours:     jwtExpiryHours,
		UploadDir:          uploadDir,
		MaxUploadMB:        maxUploadMB,
		CORSAllowedOrigins: origins,
		PendingExpiryDays:  getEnvInt("PENDING_EXPIRY_DAYS", 3),
		MaxPendingPerPhone: getEnvInt("MAX_PENDING_PER_PHONE", 5),
		MaxDailyPerPhone:   getEnvInt("MAX_DAILY_REQUESTS_PER_PHONE", 10),
	}, nil
}

// EnsureUploadDirs memastikan folder utama dan subdirektori upload tersedia.
func (c *Config) EnsureUploadDirs() error {
	subdirs := []string{"items", "payments", "returns", "qris"}
	for _, sub := range subdirs {
		target := filepath.Join(c.UploadDir, sub)
		if err := os.MkdirAll(target, 0o755); err != nil {
			return fmt.Errorf("gagal membuat direktori upload %s: %w", target, err)
		}
	}
	return nil
}

func getEnvInt(key string, fallback int) int {
	val, err := strconv.Atoi(getEnv(key, strconv.Itoa(fallback)))
	if err != nil || val < 0 {
		return fallback
	}
	return val
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
