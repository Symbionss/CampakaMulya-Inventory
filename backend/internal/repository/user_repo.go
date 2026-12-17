package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"inventory-campakamulya/backend/internal/database"
	"inventory-campakamulya/backend/internal/models"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) GetByUsername(ctx context.Context, db database.DBTX, username string) (*models.User, error) {
	const query = `
		SELECT id, username, password_hash, role, full_name, email, status,
		       TO_CHAR(join_date, 'YYYY-MM-DD') AS join_date, created_at
		FROM users
		WHERE username = $1
		LIMIT 1`

	var u models.User
	err := db.QueryRow(ctx, query, username).Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.FullName,
		&u.Email, &u.Status, &u.JoinDate, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, db database.DBTX, id int64) (*models.User, error) {
	const query = `
		SELECT id, username, password_hash, role, full_name, email, status,
		       TO_CHAR(join_date, 'YYYY-MM-DD') AS join_date, created_at
		FROM users
		WHERE id = $1
		LIMIT 1`

	var u models.User
	err := db.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.FullName,
		&u.Email, &u.Status, &u.JoinDate, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) UpdatePasswordHash(ctx context.Context, db database.DBTX, id int64, passwordHash string) error {
	const query = `UPDATE users SET password_hash = $1 WHERE id = $2`
	_, err := db.Exec(ctx, query, passwordHash, id)
	return err
}
