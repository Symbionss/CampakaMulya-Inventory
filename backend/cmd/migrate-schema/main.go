package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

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

	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename   TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`); err != nil {
		log.Fatalf("Gagal menyiapkan tabel schema_migrations: %v", err)
	}

	files, err := filepath.Glob(filepath.Join(*migrationsDir, "*.up.sql"))
	if err != nil || len(files) == 0 {
		log.Fatalf("Tidak ada file migrasi ditemukan di %s", *migrationsDir)
	}
	sort.Strings(files)

	for _, file := range files {
		base := filepath.Base(file)
		var alreadyApplied bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE filename = $1)`, base).Scan(&alreadyApplied); err != nil {
			log.Fatalf("Gagal memeriksa status migrasi %s: %v", base, err)
		}
		if alreadyApplied {
			log.Printf("[SKIP] %s (sudah diterapkan)", base)
			continue
		}

		sqlBytes, err := os.ReadFile(file)
		if err != nil {
			log.Fatalf("Gagal membaca %s: %v", file, err)
		}

		if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
			log.Fatalf("Gagal menjalankan migrasi %s: %v", base, err)
		}

		if _, err := pool.Exec(ctx, `INSERT INTO schema_migrations (filename) VALUES ($1) ON CONFLICT DO NOTHING`, base); err != nil {
			log.Fatalf("Gagal mencatat migrasi %s: %v", base, err)
		}
		log.Printf("[OK] Migrasi diterapkan: %s", base)
	}

	if *runSeed {
		seedBytes, err := os.ReadFile(*seedFile)
		if err != nil {
			log.Fatalf("Gagal membaca file seeder %s: %v", *seedFile, err)
		}
		if _, err := pool.Exec(ctx, string(seedBytes)); err != nil {
			log.Fatalf("Gagal menjalankan seeder %s: %v", *seedFile, err)
		}
		log.Printf("[OK] Seeder dijalankan: %s", *seedFile)
	}

	fmt.Println("Migrasi skema selesai.")
}
