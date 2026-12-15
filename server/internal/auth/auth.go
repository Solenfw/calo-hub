// Package auth holds the password and session-token primitives shared by the
// HTTP layer and the account management CLI (cmd/user).
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	// SessionCookieName is the HttpOnly cookie that carries the session token.
	SessionCookieName = "calo_session"
	// SessionTTL is how long a session stays valid after login.
	SessionTTL = 7 * 24 * time.Hour
	// MinPasswordLength is enforced when an operator sets a password.
	MinPasswordLength = 8

	bcryptCost = 12
	// bcrypt ignores input past 72 bytes; reject longer passwords instead of
	// silently truncating them.
	maxPasswordBytes = 72
	tokenBytes       = 32
)

// ErrPasswordPolicy is returned when a new password is too short or too long.
var ErrPasswordPolicy = fmt.Errorf("password must be %d to %d bytes long", MinPasswordLength, maxPasswordBytes)

// HashPassword validates the password policy and returns a bcrypt hash.
func HashPassword(password string) (string, error) {
	if len(password) < MinPasswordLength || len(password) > maxPasswordBytes {
		return "", ErrPasswordPolicy
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword reports whether password matches the stored bcrypt hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash is a cost-12 bcrypt hash of a random, discarded secret. It is
// precomputed so even the first unknown-user login costs the same as a wrong
// password; generating it lazily would make that first request slower.
var dummyHash = []byte("$2a$12$HYt65BrELjLAjZ9cc7Sc2uLC64.XLriMHd6ohOq6WV2AKEDIqv/7a")

// SpendPasswordCheck runs a bcrypt comparison against a throwaway hash. Login
// calls it when the username is unknown so that failure takes as long as a
// wrong password and does not reveal which accounts exist.
func SpendPasswordCheck(password string) {
	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
}

// NewSessionToken returns a random cookie token and the hash stored for it.
func NewSessionToken() (token string, tokenHash []byte, err error) {
	buf := make([]byte, tokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(buf)
	return token, HashToken(token), nil
}

// HashToken maps a cookie token to the value stored in sessions.token_hash.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// ErrInvalidToken marks a cookie value that cannot be a session token.
var ErrInvalidToken = errors.New("invalid session token")

// ParseToken rejects cookie values that are not well-formed tokens before they
// reach the database.
func ParseToken(raw string) (string, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || len(decoded) != tokenBytes {
		return "", ErrInvalidToken
	}
	return raw, nil
}
