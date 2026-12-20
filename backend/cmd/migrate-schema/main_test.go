package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Memakai skema PostgreSQL tersendiri supaya tidak bentrok dengan uji integrasi paket lain.
func TestPostgresMigrateAndSeed(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL belum diatur")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "migrate_schema_test"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA IF EXISTS migrate_schema_test CASCADE; CREATE SCHEMA migrate_schema_test`); err != nil {
		t.Fatal(err)
	}
	count := func(query string) (n int) {
		if err := pool.QueryRow(ctx, query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	const migrations, seed = "../../../database/migrations", "../../../database/seeds/001_initial_seed.sql"
	start := func() {
		if err := applyMigrations(ctx, pool, migrations); err != nil {
			t.Fatal(err)
		}
		if err := applySeed(ctx, pool, seed); err != nil {
			t.Fatal(err)
		}
	}

	start()
	if n := count(`SELECT COUNT(*) FROM items`); n != 8 {
		t.Fatalf("expected 8 seeded items, got %d", n)
	}

	// Barang contoh yang dihapus admin tidak boleh muncul lagi setelah restart.
	if _, err := pool.Exec(ctx, `DELETE FROM items WHERE code = 'INV-CMG-006'`); err != nil {
		t.Fatal(err)
	}
	start()
	if n := count(`SELECT COUNT(*) FROM items`); n != 7 {
		t.Fatalf("expected deleted item to stay deleted after restart, got %d items", n)
	}

	// Migrasi yang gagal di tengah jalan tidak meninggalkan perubahan maupun catatan.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "999999_rusak.up.sql"), []byte(`CREATE TABLE setengah_jadi (id INT); SELECT tidak_ada();`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := applyMigrations(ctx, pool, dir); err == nil {
		t.Fatal("expected broken migration to fail")
	}
	if n := count(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'migrate_schema_test' AND table_name = 'setengah_jadi'`); n != 0 {
		t.Fatal("expected broken migration to be rolled back")
	}
}
