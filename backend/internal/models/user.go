package models

import "time"

// User merepresentasikan akun pengelola sistem pada tabel users.
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	FullName     string    `json:"full_name"`
	Email        *string   `json:"email"`
	Status       string    `json:"status"`
	JoinDate     string    `json:"join_date"`
	CreatedAt    time.Time `json:"created_at"`
}
