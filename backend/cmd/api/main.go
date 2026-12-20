package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"inventory-campakamulya/backend/internal/config"
	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/handler"
	"inventory-campakamulya/backend/internal/repository"
	"inventory-campakamulya/backend/internal/router"
	"inventory-campakamulya/backend/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Gagal memuat konfigurasi: %v", err)
	}

	if err := cfg.EnsureUploadDirs(); err != nil {
		log.Fatalf("Gagal menyiapkan direktori upload: %v", err)
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Koneksi database gagal: %v", err)
	}
	defer pool.Close()

	// Repositories
	userRepo := repository.NewUserRepository()
	itemRepo := repository.NewItemRepository()
	txRepo := repository.NewTransactionRepository()
	borrowingRepo := repository.NewBorrowingRepository()
	returnRepo := repository.NewPublicReturnRepository()
	configRepo := repository.NewConfigRepository()
	dashboardRepo := repository.NewDashboardRepository()

	// Services
	waService := service.NewWhatsAppService()
	authService := service.NewAuthService(pool, userRepo, cfg.JWTSecret, cfg.JWTExpiryHours)
	itemService := service.NewItemService(pool, itemRepo, txRepo, cfg.UploadDir)
	txService := service.NewTransactionService(pool, txRepo, itemRepo)
	borrowingService := service.NewBorrowingService(pool, borrowingRepo, itemRepo, txRepo, returnRepo, configRepo, waService)
	borrowingService.SetPolicy(service.BorrowingPolicy{
		PendingExpiryDays:  cfg.PendingExpiryDays,
		MaxPendingPerPhone: cfg.MaxPendingPerPhone,
		MaxDailyPerPhone:   cfg.MaxDailyPerPhone,
	})
	returnService := service.NewReturnService(pool, returnRepo, borrowingRepo, itemRepo, txRepo)
	configService := service.NewConfigService(pool, configRepo, cfg.UploadDir)
	dashboardService := service.NewDashboardService(pool, dashboardRepo)

	// Handlers
	handlers := router.Handlers{
		Health:      handler.NewHealthHandler(pool),
		Auth:        handler.NewAuthHandler(authService),
		Item:        handler.NewItemHandler(itemService, cfg.UploadDir, cfg.MaxUploadMB),
		Transaction: handler.NewTransactionHandler(txService),
		Borrowing:   handler.NewBorrowingHandler(borrowingService, cfg.UploadDir, cfg.MaxUploadMB),
		Return:      handler.NewReturnHandler(returnService, cfg.UploadDir, cfg.MaxUploadMB),
		Config:      handler.NewConfigHandler(configService, cfg.UploadDir, cfg.MaxUploadMB),
		Dashboard:   handler.NewDashboardHandler(dashboardService),
	}

	httpHandler := router.New(cfg, handlers)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpHandler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	workerCtx, stopWorker := context.WithCancel(ctx)
	defer stopWorker()
	go borrowingService.RunExpiryWorker(workerCtx)

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Server Inventaris Desa Campaka Mulya berjalan di http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Fatalf("Server berhenti karena error: %v", err)
	case sig := <-stop:
		log.Printf("Menerima sinyal %s, menghentikan server dengan aman...", sig)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("Error saat shutdown server: %v", err)
		}
	}
}
