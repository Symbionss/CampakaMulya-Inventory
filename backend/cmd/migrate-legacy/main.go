package main

import (
	"context"
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"inventory-campakamulya/backend/internal/config"
	"inventory-campakamulya/backend/internal/database"
)

var mimeToExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

func main() {
	oldDBURL := flag.String("old-db", os.Getenv("OLD_DATABASE_URL"), "Connection string PostgreSQL lama")
	dryRun := flag.Bool("dry-run", false, "Simulasi migrasi tanpa commit ke database baru")
	flag.Parse()

	if strings.TrimSpace(*oldDBURL) == "" {
		log.Fatal("OLD_DATABASE_URL atau flag -old-db wajib diisi.")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Gagal memuat konfigurasi: %v", err)
	}
	if err := cfg.EnsureUploadDirs(); err != nil {
		log.Fatalf("Gagal menyiapkan direktori upload: %v", err)
	}

	ctx := context.Background()
	oldPool, err := database.NewPool(ctx, *oldDBURL)
	if err != nil {
		log.Fatalf("Gagal terhubung ke database lama: %v", err)
	}
	defer oldPool.Close()

	newPool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Gagal terhubung ke database baru: %v", err)
	}
	defer newPool.Close()

	tx, err := newPool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		log.Fatalf("Gagal memulai transaksi database baru: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := migrateUsers(ctx, oldPool, tx); err != nil {
		log.Fatalf("Migrasi users gagal: %v", err)
	}
	if err := migrateItems(ctx, oldPool, tx, cfg.UploadDir); err != nil {
		log.Fatalf("Migrasi items gagal: %v", err)
	}
	if err := migrateTransactions(ctx, oldPool, tx); err != nil {
		log.Fatalf("Migrasi transactions gagal: %v", err)
	}
	if err := migrateBorrowings(ctx, oldPool, tx, cfg.UploadDir); err != nil {
		log.Fatalf("Migrasi borrowings gagal: %v", err)
	}
	if err := migratePublicReturns(ctx, oldPool, tx, cfg.UploadDir); err != nil {
		log.Fatalf("Migrasi public_returns gagal: %v", err)
	}
	if err := migratePublicConfig(ctx, oldPool, tx, cfg.UploadDir); err != nil {
		log.Fatalf("Migrasi public_config gagal: %v", err)
	}
	if err := syncSequences(ctx, tx); err != nil {
		log.Fatalf("Sinkronisasi sequence gagal: %v", err)
	}

	if *dryRun {
		log.Println("[DRY-RUN] Semua langkah valid. Rollback dilakukan tanpa menyimpan perubahan.")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("Gagal commit migrasi data: %v", err)
	}
	log.Println("Migrasi data dari PostgreSQL lama ke skema baru berhasil diselesaikan.")
}

// EnsureBcryptHash mengonversi password plaintext/legacy menjadi hash bcrypt jika belum berformat bcrypt.
func EnsureBcryptHash(rawPassword string) (string, error) {
	trimmed := strings.TrimSpace(rawPassword)
	if trimmed == "" {
		trimmed = "campakamulya123"
	}
	if strings.HasPrefix(trimmed, "$2a$") || strings.HasPrefix(trimmed, "$2b$") || strings.HasPrefix(trimmed, "$2y$") {
		return trimmed, nil
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(trimmed), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// ExtractBase64ImageToFile menyimpan string data URI base64 menjadi file gambar lokal di uploadDir/subdir.
// Jika value sudah berupa URL/path biasa atau kosong, nilai dikembalikan apa adanya.
func ExtractBase64ImageToFile(value *string, uploadDir, subdir string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, nil
	}
	if !strings.HasPrefix(trimmed, "data:image/") {
		return &trimmed, nil
	}

	commaIdx := strings.Index(trimmed, ",")
	if commaIdx == -1 {
		return nil, fmt.Errorf("format data URI gambar tidak valid")
	}

	rawB64 := trimmed[commaIdx+1:]
	decoded, err := base64.StdEncoding.DecodeString(rawB64)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(rawB64)
		if err != nil {
			return nil, fmt.Errorf("gagal decode base64 gambar: %w", err)
		}
	}

	mimeType := http.DetectContentType(decoded)
	ext, ok := mimeToExt[mimeType]
	if !ok {
		return nil, fmt.Errorf("tipe gambar base64 tidak didukung (%s)", mimeType)
	}

	targetDir := filepath.Join(uploadDir, subdir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}
	filename := uuid.NewString() + ext
	if err := os.WriteFile(filepath.Join(targetDir, filename), decoded, 0o644); err != nil {
		return nil, err
	}

	outURL := fmt.Sprintf("/uploads/%s/%s", subdir, filename)
	return &outURL, nil
}

func migrateUsers(ctx context.Context, oldPool *pgxpool.Pool, tx pgx.Tx) error {
	rows, err := oldPool.Query(ctx, `
		SELECT id, username, COALESCE(password_hash, ''), COALESCE(role, 'admin'),
		       COALESCE(full_name, username), email, COALESCE(status, 'active'),
		       COALESCE(join_date, CURRENT_DATE), COALESCE(created_at, NOW())
		FROM users`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var id int64
		var username, pw, role, fullName, status string
		var email *string
		var joinDate, createdAt time.Time

		if err := rows.Scan(&id, &username, &pw, &role, &fullName, &email, &status, &joinDate, &createdAt); err != nil {
			return err
		}
		hashed, err := EnsureBcryptHash(pw)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO users (id, username, password_hash, role, full_name, email, status, join_date, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (username) DO NOTHING`,
			id, username, hashed, role, fullName, email, status, joinDate, createdAt,
		); err != nil {
			return err
		}
		count++
	}
	log.Printf("Migrasi users: %d baris diproses", count)
	return rows.Err()
}

func migrateItems(ctx context.Context, oldPool *pgxpool.Pool, tx pgx.Tx, uploadDir string) error {
	rows, err := oldPool.Query(ctx, `
		SELECT id, name, code, COALESCE(category, 'Umum'), COALESCE(stock, 0), COALESCE(min_stock, 0),
		       COALESCE(condition, 'Baik'), COALESCE(location, ''), COALESCE(price, 0),
		       image_url, COALESCE(service_mode, 'borrow'), COALESCE(created_at, NOW()), COALESCE(updated_at, NOW())
		FROM items`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var id int64
		var name, code, category, condition, location, serviceMode string
		var stock, minStock int
		var price float64
		var imageRaw *string
		var createdAt, updatedAt time.Time

		if err := rows.Scan(&id, &name, &code, &category, &stock, &minStock, &condition, &location, &price, &imageRaw, &serviceMode, &createdAt, &updatedAt); err != nil {
			return err
		}
		// Data lama bisa berisi 'both'; sekarang satu barang hanya pinjam ATAU sewa.
		if serviceMode != "borrow" && serviceMode != "rent" {
			if price > 0 {
				serviceMode = "rent"
			} else {
				serviceMode = "borrow"
			}
		}
		imageURL, err := ExtractBase64ImageToFile(imageRaw, uploadDir, "items")
		if err != nil {
			log.Printf("[WARN] Item #%d gambar gagal dikonversi: %v", id, err)
			imageURL = nil
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO items (id, name, code, category, stock, min_stock, condition, location, price, image_url, service_mode, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			ON CONFLICT (code) DO NOTHING`,
			id, name, code, category, stock, minStock, condition, location, price, imageURL, serviceMode, createdAt, updatedAt,
		); err != nil {
			return err
		}
		count++
	}
	log.Printf("Migrasi items: %d baris diproses", count)
	return rows.Err()
}

func migrateTransactions(ctx context.Context, oldPool *pgxpool.Pool, tx pgx.Tx) error {
	rows, err := oldPool.Query(ctx, `
		SELECT id, item_id, item_name, type, quantity, date, user_id, COALESCE(user_name, ''),
		       COALESCE(notes, ''), COALESCE(total_price, 0), COALESCE(created_at, NOW())
		FROM transactions`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var id, quantity int64
		var itemID, userID *int64
		var itemName, txType, userName, notes string
		var txDate, createdAt time.Time
		var totalPrice float64

		if err := rows.Scan(&id, &itemID, &itemName, &txType, &quantity, &txDate, &userID, &userName, &notes, &totalPrice, &createdAt); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO transactions (id, item_id, item_name, type, quantity, date, user_id, user_name, notes, total_price, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			ON CONFLICT (id) DO NOTHING`,
			id, itemID, itemName, txType, quantity, txDate, userID, userName, notes, totalPrice, createdAt,
		); err != nil {
			return err
		}
		count++
	}
	log.Printf("Migrasi transactions: %d baris diproses", count)
	return rows.Err()
}

func migrateBorrowings(ctx context.Context, oldPool *pgxpool.Pool, tx pgx.Tx, uploadDir string) error {
	rows, err := oldPool.Query(ctx, `
		SELECT id, COALESCE(borrow_type, 'peminjaman'), item_id, item_name, borrower_name, borrower_phone,
		       COALESCE(borrower_address, ''), COALESCE(quantity, 1), COALESCE(status, 'pending'), COALESCE(notes, ''),
		       COALESCE(submitted_at, NOW()), requested_borrow_date, approved_at, borrow_date, expected_return, return_date,
		       COALESCE(duration_days, 1), COALESCE(rental_duration_days, 0), COALESCE(rental_total_price, 0),
		       COALESCE(return_request_status, 'none'), return_requested_at, return_verified_at, return_verified_by,
		       return_photo_url, condition_on_return, COALESCE(return_notes, ''),
		       payment_proof_url, payment_proof_name, COALESCE(payment_status, 'not_required'),
		       COALESCE(whatsapp_status, 'pending'), whatsapp_response, hidden_from_tracking_at,
		       COALESCE(created_at, NOW()), COALESCE(updated_at, NOW())
		FROM borrowings`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var id int64
		var borrowType, itemName, borrowerName, borrowerPhone, borrowerAddress, status, notes string
		var returnReqStatus, returnNotes, paymentStatus, waStatus string
		var itemID *int64
		var quantity, durationDays, rentalDays int
		var rentalTotal float64
		var submittedAt, createdAt, updatedAt time.Time
		var reqDate, borrowDate, expRet, retDate, approvedAt, retReqAt, retVerAt, hiddenAt *time.Time
		var retVerBy, retPhotoRaw, condRet, payProofRaw, payProofName, waResp *string

		if err := rows.Scan(
			&id, &borrowType, &itemID, &itemName, &borrowerName, &borrowerPhone,
			&borrowerAddress, &quantity, &status, &notes,
			&submittedAt, &reqDate, &approvedAt, &borrowDate, &expRet, &retDate,
			&durationDays, &rentalDays, &rentalTotal,
			&returnReqStatus, &retReqAt, &retVerAt, &retVerBy,
			&retPhotoRaw, &condRet, &returnNotes,
			&payProofRaw, &payProofName, &paymentStatus,
			&waStatus, &waResp, &hiddenAt,
			&createdAt, &updatedAt,
		); err != nil {
			return err
		}

		retPhotoURL, err := ExtractBase64ImageToFile(retPhotoRaw, uploadDir, "returns")
		if err != nil {
			retPhotoURL = nil
		}
		payProofURL, err := ExtractBase64ImageToFile(payProofRaw, uploadDir, "payments")
		if err != nil {
			payProofURL = nil
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO borrowings (
				id, borrow_type, item_id, item_name, borrower_name, borrower_phone, borrower_address,
				quantity, status, notes, submitted_at, requested_borrow_date, approved_at, borrow_date,
				expected_return, return_date, duration_days, rental_duration_days, rental_total_price,
				return_request_status, return_requested_at, return_verified_at, return_verified_by,
				return_photo_url, condition_on_return, return_notes, payment_proof_url, payment_proof_name,
				payment_status, whatsapp_status, whatsapp_response, hidden_from_tracking_at, created_at, updated_at
			)
			VALUES (
				$1, $2, $3, $4, $5, $6, $7,
				$8, $9, $10, $11, $12, $13, $14,
				$15, $16, $17, $18, $19,
				$20, $21, $22, $23,
				$24, $25, $26, $27, $28,
				$29, $30, $31, $32, $33, $34
			)
			ON CONFLICT (id) DO NOTHING`,
			id, borrowType, itemID, itemName, borrowerName, borrowerPhone, borrowerAddress,
			quantity, status, notes, submittedAt, reqDate, approvedAt, borrowDate,
			expRet, retDate, durationDays, rentalDays, rentalTotal,
			returnReqStatus, retReqAt, retVerAt, retVerBy,
			retPhotoURL, condRet, returnNotes, payProofURL, payProofName,
			paymentStatus, waStatus, waResp, hiddenAt, createdAt, updatedAt,
		); err != nil {
			return err
		}
		count++
	}
	log.Printf("Migrasi borrowings: %d baris diproses", count)
	return rows.Err()
}

func migratePublicReturns(ctx context.Context, oldPool *pgxpool.Pool, tx pgx.Tx, uploadDir string) error {
	rows, err := oldPool.Query(ctx, `
		SELECT id, COALESCE(type, 'linked'), borrowing_id, item_id, item_name, COALESCE(borrow_type, 'peminjaman'),
		       returner_name, returner_phone, COALESCE(condition_on_return, 'Baik'), COALESCE(return_notes, ''),
		       return_photo_url, COALESCE(submitted_at, NOW()), COALESCE(status, 'pending'), verified_at, verified_by,
		       COALESCE(created_at, NOW()), COALESCE(updated_at, NOW())
		FROM public_returns`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var id int64
		var retType, itemName, borrowType, retName, retPhone, cond, retNotes, status string
		var borrowingID, itemID *int64
		var retPhotoRaw, verifiedBy *string
		var submittedAt, createdAt, updatedAt time.Time
		var verifiedAt *time.Time

		if err := rows.Scan(
			&id, &retType, &borrowingID, &itemID, &itemName, &borrowType,
			&retName, &retPhone, &cond, &retNotes,
			&retPhotoRaw, &submittedAt, &status, &verifiedAt, &verifiedBy,
			&createdAt, &updatedAt,
		); err != nil {
			return err
		}

		retPhotoURL, err := ExtractBase64ImageToFile(retPhotoRaw, uploadDir, "returns")
		if err != nil {
			retPhotoURL = nil
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO public_returns (
				id, type, borrowing_id, item_id, item_name, borrow_type,
				returner_name, returner_phone, condition_on_return, return_notes,
				return_photo_url, submitted_at, status, verified_at, verified_by,
				created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
			ON CONFLICT (id) DO NOTHING`,
			id, retType, borrowingID, itemID, itemName, borrowType,
			retName, retPhone, cond, retNotes,
			retPhotoURL, submittedAt, status, verifiedAt, verifiedBy,
			createdAt, updatedAt,
		); err != nil {
			return err
		}

		if borrowingID != nil {
			if _, err := tx.Exec(ctx, `UPDATE borrowings SET linked_return_id = $1 WHERE id = $2 AND linked_return_id IS NULL`, id, *borrowingID); err != nil {
				return err
			}
		}
		count++
	}
	log.Printf("Migrasi public_returns: %d baris diproses", count)
	return rows.Err()
}

func migratePublicConfig(ctx context.Context, oldPool *pgxpool.Pool, tx pgx.Tx, uploadDir string) error {
	row := oldPool.QueryRow(ctx, `
		SELECT COALESCE(rental_qris_link, ''), COALESCE(rental_qris_image_url, ''),
		       COALESCE(admin_whatsapp_number, ''), COALESCE(whatsapp_api_url, ''),
		       COALESCE(whatsapp_api_token, ''), COALESCE(whatsapp_message_template, '')
		FROM public_config
		LIMIT 1`)

	var qrisLink, qrisImgRaw, waNum, waURL, waToken, waTmpl string
	if err := row.Scan(&qrisLink, &qrisImgRaw, &waNum, &waURL, &waToken, &waTmpl); err != nil {
		if err == pgx.ErrNoRows {
			log.Println("Migrasi public_config: tidak ada data di DB lama")
			return nil
		}
		return err
	}

	qrisURL := qrisImgRaw
	if converted, err := ExtractBase64ImageToFile(&qrisImgRaw, uploadDir, "qris"); err == nil && converted != nil {
		qrisURL = *converted
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO public_config (
			id, rental_qris_link, rental_qris_image_url, admin_whatsapp_number,
			whatsapp_api_url, whatsapp_api_token, whatsapp_message_template
		)
		VALUES (1, $1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET
			rental_qris_link = EXCLUDED.rental_qris_link,
			rental_qris_image_url = EXCLUDED.rental_qris_image_url,
			admin_whatsapp_number = EXCLUDED.admin_whatsapp_number,
			whatsapp_api_url = EXCLUDED.whatsapp_api_url,
			whatsapp_api_token = EXCLUDED.whatsapp_api_token,
			whatsapp_message_template = EXCLUDED.whatsapp_message_template`,
		qrisLink, qrisURL, waNum, waURL, waToken, waTmpl,
	)
	if err != nil {
		return err
	}
	log.Println("Migrasi public_config: berhasil")
	return nil
}

func syncSequences(ctx context.Context, tx pgx.Tx) error {
	tables := []string{"users", "items", "transactions", "borrowings", "public_returns"}
	for _, tbl := range tables {
		query := fmt.Sprintf(`SELECT setval(pg_get_serial_sequence('%s', 'id'), COALESCE((SELECT MAX(id) FROM %s), 1), true)`, tbl, tbl)
		if _, err := tx.Exec(ctx, query); err != nil {
			return err
		}
	}
	return nil
}
