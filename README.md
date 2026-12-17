# Inventory Barang Desa Campaka Mulya (V2 — Go + Vue + PostgreSQL)

Rancang bangun ulang sistem informasi inventaris, peminjaman, penyewaan, dan pengembalian barang Desa Campaka Mulya dengan fokus pada:
- **Backend**: Golang (Go 1.23+, Chi Router, `pgx/v5`, `bcrypt`, `golang-jwt`)
- **Frontend**: Vue 3 (Vite, Pinia, Vue Router, Tailwind CSS, Lucide Icons)
- **Database**: PostgreSQL
- **UI/UX**: Minimalis, bersih, dan mudah dipahami oleh pengguna awam teknologi

## Struktur Folder
- `backend/` — REST API, bisnis logic, unit/integration tests, serta CLI migrasi (`cmd/migrate-schema`, `cmd/migrate-legacy`)
- `frontend/` — Antarmuka pengguna Vue 3 (Portal Publik `/` & Panel Admin `/admin/*`) serta uji E2E Playwright
- `database/` — Skema SQL, migrasi PostgreSQL (`migrations/`), dan data awal (*seeder*)
- `docs/` — Dokumentasi alur, spesifikasi API, arsitektur backend, dan panduan deployment

## Dokumen Referensi
- [Alur Pengerjaan (Tahap 1–7)](./docs/ALUR-PENGERJAAN.md)
- [Spesifikasi Kontrak API](./docs/API-SPEC.md)
- [Arsitektur Backend Go](./docs/ARSITEKTUR-BACKEND.md)
- [Panduan Database & Migrasi](./database/README.md)
- [Panduan Deployment & Operasional Server](./docs/DEPLOYMENT.md)

## Menjalankan Cepat dengan Docker
```bash
cp .env.example .env
docker compose up -d --build
```

## Pengujian Lokal
```bash
# Backend Go unit & integration tests
cd backend && go test ./...

# Frontend production build & Playwright E2E
cd frontend && npm run build && npm run test:e2e
```
