package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func signTestToken(t *testing.T, secret string, userID int64, exp time.Time) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, AuthClaims{
		UserID:   userID,
		Username: "admin",
		Role:     "admin",
		FullName: "Admin Desa",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func TestJWTAuthMiddleware(t *testing.T) {
	secret := "test-secret-campakamulya"
	protected := JWTAuth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := GetAuthClaims(r.Context())
		if !ok || claims.UserID != 7 {
			t.Fatalf("expected valid claims with user ID 7")
		}
		w.WriteHeader(http.StatusOK)
	}))

	t.Run("missing header returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("expired token returns 401", func(t *testing.T) {
		signed := signTestToken(t, secret, 7, time.Now().Add(-time.Hour))
		req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+signed)
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for expired token, got %d", rec.Code)
		}
	})

	t.Run("wrong secret returns 401", func(t *testing.T) {
		signed := signTestToken(t, "wrong-secret", 7, time.Now().Add(time.Hour))
		req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+signed)
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for wrong secret, got %d", rec.Code)
		}
	})

	t.Run("valid token passes", func(t *testing.T) {
		signed := signTestToken(t, secret, 7, time.Now().Add(time.Hour))
		req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+signed)
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})
}

func TestOptionalJWTAuthMiddleware(t *testing.T) {
	secret := "test-secret-campakamulya"
	handler := OptionalJWTAuth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok := GetAuthClaims(r.Context())
		if ok {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))

	t.Run("public request without token proceeds without claims", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/borrowings", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("request with valid token attaches claims", func(t *testing.T) {
		signed := signTestToken(t, secret, 1, time.Now().Add(time.Hour))
		req := httptest.NewRequest(http.MethodGet, "/api/borrowings", nil)
		req.Header.Set("Authorization", "Bearer "+signed)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("expected 202, got %d", rec.Code)
		}
	})
}
