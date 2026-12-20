package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-campakamulya/backend/internal/config"
	"inventory-campakamulya/backend/internal/database"
)

func main() {
	migrationsDir := flag.String("migrations", "./database/migrations", "Direktori file migrasi SQL (*.up.sql)")
	seedFile := flag.String("seed", "./database/seeds/001_initial_seed.sql", "Path file SQL seeder awal")
	runSeed := flag.Bool("with-seed", false, "Jalankan seeder awal setelah migrasi selesai")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Gagal memuat konfigurasi: %v", err)
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Gagal terhubung ke PostgreSQL: %v", err)
	}
	defer pool.Close()

	if err := applyMigrations(ctx, pool, *migrationsDir); err != nil {
		log.Fatal(err)
	}
	if *runSeed {
		if err := applySeed(ctx, pool, *seedFile); err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println("Migrasi skema selesai.")
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename   TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`); err != nil {
		return fmt.Errorf("gagal menyiapkan tabel schema_migrations: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil || len(files) == 0 {
		return fmt.Errorf("tidak ada file migrasi ditemukan di %s", dir)
	}
	sort.Strings(files)

	for _, file := range files {
		base := filepath.Base(file)
		var alreadyApplied bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE filename = $1)`, base).Scan(&alreadyApplied); err != nil {
			return fmt.Errorf("gagal memeriksa status migrasi %s: %w", base, err)
		}
		if alreadyApplied {
			log.Printf("[SKIP] %s (sudah diterapkan)", base)
			continue
		}

		sqlBytes, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("gagal membaca %s: %w", file, err)
		}

		// Isi migrasi dan catatannya disimpan bersama: kalau server mati di tengah jalan,
		// migrasi yang sama bisa diulang dengan aman saat dinyalakan lagi.
		if err := database.WithTx(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations (filename) VALUES ($1)`, base)
			return err
		}); err != nil {
			return fmt.Errorf("gagal menjalankan migrasi %s: %w", base, err)
		}
		log.Printf("[OK] Migrasi diterapkan: %s", base)
	}

	return nil
}

// applySeed mengisi data awal hanya pada database baru. Jika sudah ada pengguna, seeder dilewati,
// supaya barang contoh yang sudah dihapus admin tidak muncul lagi setiap server dinyalakan ulang.
func applySeed(ctx context.Context, pool *pgxpool.Pool, file string) error {
	var initialized bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users)`).Scan(&initialized); err != nil {
		return fmt.Errorf("gagal memeriksa data awal: %w", err)
	}
	if initialized {
		log.Println("[SKIP] Seeder (database sudah berisi data)")
		return nil
	}

	seedBytes, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("gagal membaca file seeder %s: %w", file, err)
	}
	if _, err := pool.Exec(ctx, string(seedBytes)); err != nil {
		return fmt.Errorf("gagal menjalankan seeder %s: %w", file, err)
	}
	log.Printf("[OK] Seeder dijalankan: %s", file)
	return nil
}
