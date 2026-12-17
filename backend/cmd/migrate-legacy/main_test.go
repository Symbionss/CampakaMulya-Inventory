package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestEnsureBcryptHash(t *testing.T) {
	t.Run("hashes plaintext password into bcrypt", func(t *testing.T) {
		hash, err := EnsureBcryptHash("rahasia123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("rahasia123")); err != nil {
			t.Fatalf("generated hash does not verify: %v", err)
		}
	})

	t.Run("preserves existing bcrypt hash", func(t *testing.T) {
		existing := "$2a$10$O3oK5GHhmbNirDIDQMt1GeVH9jGdHfmWMhNcuyubE6Oqo.3ZwzY1C"
		got, err := EnsureBcryptHash(existing)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != existing {
			t.Fatalf("expected existing hash preserved")
		}
	})
}

func TestExtractBase64ImageToFile(t *testing.T) {
	tmpDir := t.TempDir()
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

	t.Run("converts data URI png to local file", func(t *testing.T) {
		dataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(validPNG)
		out, err := ExtractBase64ImageToFile(&dataURI, tmpDir, "items")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out == nil || !strings.HasPrefix(*out, "/uploads/items/") || !strings.HasSuffix(*out, ".png") {
			t.Fatalf("unexpected output URL: %v", out)
		}
		storedName := strings.TrimPrefix(*out, "/uploads/items/")
		if _, err := os.Stat(filepath.Join(tmpDir, "items", storedName)); err != nil {
			t.Fatalf("expected file on disk: %v", err)
		}
	})

	t.Run("keeps normal URL path unchanged", func(t *testing.T) {
		existing := "/uploads/items/existing.jpg"
		out, err := ExtractBase64ImageToFile(&existing, tmpDir, "items")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out == nil || *out != existing {
			t.Fatalf("expected %s, got %v", existing, out)
		}
	})
}
