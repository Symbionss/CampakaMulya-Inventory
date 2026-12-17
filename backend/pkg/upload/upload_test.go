package upload

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func createMultipartFileHeader(t *testing.T, filename string, content []byte) (multipart.File, *multipart.FileHeader) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	file, header, err := req.FormFile("file")
	if err != nil {
		t.Fatalf("FormFile: %v", err)
	}
	return file, header
}

func TestSaveImageValidation(t *testing.T) {
	tmpDir := t.TempDir()
	// Minimal valid 1x1 PNG bytes
	validPNG := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
		0x42, 0x60, 0x82,
	}

	t.Run("accept valid png image", func(t *testing.T) {
		f, h := createMultipartFileHeader(t, "foto.png", validPNG)
		defer f.Close()

		saved, err := SaveImage(f, h, tmpDir, "items", 5)
		if err != nil {
			t.Fatalf("expected valid png to succeed, got %v", err)
		}
		if filepath.Ext(saved.StoredName) != ".png" {
			t.Fatalf("expected .png extension, got %s", saved.StoredName)
		}
		if _, err := os.Stat(filepath.Join(tmpDir, "items", saved.StoredName)); err != nil {
			t.Fatalf("expected saved file on disk: %v", err)
		}
	})

	t.Run("reject fake png containing plain text", func(t *testing.T) {
		f, h := createMultipartFileHeader(t, "fake.png", []byte("not really an image"))
		defer f.Close()

		if _, err := SaveImage(f, h, tmpDir, "items", 5); err == nil {
			t.Fatal("expected error for spoofed image MIME")
		}
	})

	t.Run("reject disallowed extension", func(t *testing.T) {
		f, h := createMultipartFileHeader(t, "script.svg", []byte("<svg></svg>"))
		defer f.Close()

		if _, err := SaveImage(f, h, tmpDir, "items", 5); err == nil {
			t.Fatal("expected error for disallowed extension")
		}
	})
}
