package domain

import (
	"time"
)

type User struct {
	ID        string    `db:"id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	Password  string    `db:"password"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
	Roles     []Role    `db:"-"`
}

type Session struct {
	ID           string    `db:"id"`
	Email        string    `db:"email"`
	IsRevoked    bool      `db:"is_revoked"`
	RefreshToken string    `db:"refresh_token"`
	ExpiresAt    time.Time `db:"expires_at"`
}

type Role struct {
	ID   string `db:"id"`
	Name string `db:"name"`
}
