package router

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"

	"inventory-campakamulya/backend/internal/config"
	"inventory-campakamulya/backend/internal/handler"
	"inventory-campakamulya/backend/internal/middleware"
	"inventory-campakamulya/backend/pkg/response"
)

// Handlers mengelompokkan seluruh HTTP handler aplikasi untuk registrasi route.
type Handlers struct {
	Health      *handler.HealthHandler
	Auth        *handler.AuthHandler
	Item        *handler.ItemHandler
	Transaction *handler.TransactionHandler
	Borrowing   *handler.BorrowingHandler
	Return      *handler.ReturnHandler
	Config      *handler.ConfigHandler
	Dashboard   *handler.DashboardHandler
}

// noDirListFS mencegah listing direktori pada static file server /uploads/.
type noDirListFS struct {
	root http.FileSystem
}

func (n noDirListFS) Open(name string) (http.File, error) {
	f, err := n.root.Open(name)
	if err != nil {
		return nil, err
	}
	stat, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if stat.IsDir() {
		_ = f.Close()
		return nil, fs.ErrNotExist
	}
	return f, nil
}

// New menyusun seluruh middleware dan routing aplikasi.
func New(cfg *config.Config, h Handlers) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recovery)
	r.Use(middleware.RequestLogger)
	r.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	// Static file serving untuk gambar upload (/uploads/items/..., dll.)
	absUploadDir, err := filepath.Abs(cfg.UploadDir)
	if err != nil {
		absUploadDir = cfg.UploadDir
	}
	_ = os.MkdirAll(absUploadDir, 0o755)
	fileServer := http.StripPrefix("/uploads/", http.FileServer(noDirListFS{root: http.Dir(absUploadDir)}))
	r.Get("/uploads/*", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	r.Route("/api", func(api chi.Router) {
		// Endpoint Publik
		api.Get("/health", h.Health.Check)
		api.Get("/public-config", h.Config.GetPublic)
		api.Get("/items", h.Item.List)
		api.Get("/items/{id}", h.Item.GetByID)
		api.With(middleware.OptionalJWTAuth(cfg.JWTSecret)).Get("/borrowings", h.Borrowing.List)
		api.Post("/borrowings", h.Borrowing.Create)
		api.Post("/borrowings/{id}/request-return", h.Borrowing.RequestReturn)
		api.Post("/returns-public", h.Return.Create)
		api.Post("/auth/login", h.Auth.Login)

		// Endpoint Terproteksi Admin (JWT Middleware)
		api.Group(func(admin chi.Router) {
			admin.Use(middleware.JWTAuth(cfg.JWTSecret))

			admin.Get("/auth/me", h.Auth.Me)
			admin.Post("/auth/change-password", h.Auth.ChangePassword)

			admin.Post("/items", h.Item.Create)
			admin.Put("/items/{id}", h.Item.Update)
			admin.Delete("/items/{id}", h.Item.Delete)

			admin.Get("/transactions", h.Transaction.List)
			admin.Post("/transactions/in", h.Transaction.StockIn)
			admin.Post("/transactions/out", h.Transaction.StockOut)

			admin.Patch("/borrowings/{id}/approve", h.Borrowing.Approve)
			admin.Patch("/borrowings/{id}/reject", h.Borrowing.Reject)
			admin.Patch("/borrowings/{id}/hide-from-tracking", h.Borrowing.HideFromTracking)
			admin.Post("/borrowings/{id}/verify-return", h.Borrowing.VerifyReturn)

			admin.Get("/returns-public", h.Return.List)
			admin.Post("/returns-public/{id}/verify", h.Return.Verify)

			admin.Get("/admin/public-config", h.Config.GetAdmin)
			admin.Put("/public-config", h.Config.Update)

			admin.Get("/dashboard/summary", h.Dashboard.Summary)
		})
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan.")
	})

	return r
}
