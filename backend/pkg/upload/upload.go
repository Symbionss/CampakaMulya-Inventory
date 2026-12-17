package upload

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"inventory-campakamulya/backend/pkg/apperror"
)

var allowedExtensions = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
}

var allowedMimeToExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// SavedFile menyimpan metadata file hasil upload.
type SavedFile struct {
	URL          string
	OriginalName string
	StoredName   string
}

// SaveImage memvalidasi ukuran, ekstensi, serta MIME konten nyata lalu menyimpannya ke subdir.
func SaveImage(file multipart.File, header *multipart.FileHeader, uploadDir, subdir string, maxMB int64) (*SavedFile, error) {
	if file == nil || header == nil {
		return nil, apperror.Validation("File gambar tidak ditemukan.")
	}

	maxBytes := maxMB * 1024 * 1024
	if header.Size > maxBytes {
		return nil, apperror.New(
			http.StatusRequestEntityTooLarge,
			"FILE_TOO_LARGE",
			fmt.Sprintf("Ukuran file melebihi batas maksimal %d MB.", maxMB),
		)
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if _, ok := allowedExtensions[ext]; !ok {
		return nil, apperror.New(
			http.StatusBadRequest,
			"INVALID_FILE_TYPE",
			"Format gambar harus JPG, JPEG, PNG, atau WEBP.",
		)
	}

	// Baca maksimal maxBytes + 1 byte untuk mencegah file yang memalsukan Content-Length.
	limited := io.LimitReader(file, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, apperror.Internal("Gagal membaca file yang diunggah.", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, apperror.New(
			http.StatusRequestEntityTooLarge,
			"FILE_TOO_LARGE",
			fmt.Sprintf("Ukuran file melebihi batas maksimal %d MB.", maxMB),
		)
	}
	if len(data) == 0 {
		return nil, apperror.Validation("File gambar kosong.")
	}

	detectedMime := http.DetectContentType(data)
	canonicalExt, mimeAllowed := allowedMimeToExt[detectedMime]
	if !mimeAllowed {
		return nil, apperror.New(
			http.StatusBadRequest,
			"INVALID_FILE_TYPE",
			"Isi file bukan gambar JPG, PNG, atau WEBP yang valid.",
		)
	}

	targetDir := filepath.Join(uploadDir, subdir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, apperror.Internal("Gagal menyiapkan folder upload.", err)
	}

	storedName := uuid.NewString() + canonicalExt
	dstPath := filepath.Join(targetDir, storedName)
	if err := os.WriteFile(dstPath, data, 0o644); err != nil {
		return nil, apperror.Internal("Gagal menyimpan file gambar.", err)
	}

	return &SavedFile{
		URL:          fmt.Sprintf("/uploads/%s/%s", subdir, storedName),
		OriginalName: filepath.Base(header.Filename),
		StoredName:   storedName,
	}, nil
}

// DeleteByURL menghapus file lokal berdasarkan URL relatif /uploads/... secara aman.
func DeleteByURL(uploadDir, fileURL string) {
	if !strings.HasPrefix(fileURL, "/uploads/") {
		return
	}
	rel := strings.TrimPrefix(fileURL, "/uploads/")
	rel = filepath.FromSlash(rel)
	absUpload, err := filepath.Abs(uploadDir)
	if err != nil {
		return
	}
	absTarget, err := filepath.Abs(filepath.Join(absUpload, rel))
	if err != nil {
		return
	}
	// Pastikan target masih berada di dalam uploadDir (cegah path traversal).
	if !strings.HasPrefix(absTarget, absUpload+string(os.PathSeparator)) {
		return
	}
	err = os.Remove(absTarget)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}
}
