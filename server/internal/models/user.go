// Package models keeps the internal domain records used throughout the service.
package models

import "time"

// User is an internal account. Accounts are provisioned by an operator through
// cmd/user; there is no self-service signup.
type User struct {
	ID           int64      `db:"id"`
	Username     string     `db:"username"`
	DisplayName  string     `db:"display_name"`
	PasswordHash string     `db:"password_hash" json:"-"`
	IsActive     bool       `db:"is_active"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
	LastLoginAt  *time.Time `db:"last_login_at"`
}

// Session is a logged-in browser session. Only the SHA-256 hash of the cookie
// token is stored, so a database leak does not expose usable session tokens.
type Session struct {
	TokenHash []byte    `db:"token_hash"`
	UserID    int64     `db:"user_id"`
	CreatedAt time.Time `db:"created_at"`
	ExpiresAt time.Time `db:"expires_at"`
}
