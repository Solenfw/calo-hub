package auth

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPasswordPolicy(t *testing.T) {
	for name, password := range map[string]string{
		"too short": strings.Repeat("a", MinPasswordLength-1),
		"too long":  strings.Repeat("a", maxPasswordBytes+1),
	} {
		if _, err := HashPassword(password); !errors.Is(err, ErrPasswordPolicy) {
			t.Errorf("%s: err = %v, want ErrPasswordPolicy", name, err)
		}
	}

	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !CheckPassword(hash, "correct horse") {
		t.Fatal("CheckPassword rejected the right password")
	}
	if CheckPassword(hash, "correct horsE") {
		t.Fatal("CheckPassword accepted a wrong password")
	}
}

func TestDummyHashMatchesRealCost(t *testing.T) {
	cost, err := bcrypt.Cost(dummyHash)
	if err != nil {
		t.Fatalf("dummy hash is not a bcrypt hash: %v", err)
	}
	if cost != bcryptCost {
		t.Fatalf("dummy hash cost = %d, want %d so unknown-user logins take as long as real ones", cost, bcryptCost)
	}
}

func TestSessionTokens(t *testing.T) {
	token, hash, err := NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}
	other, _, _ := NewSessionToken()
	if token == other {
		t.Fatal("two tokens are identical")
	}
	if string(HashToken(token)) != string(hash) {
		t.Fatal("HashToken does not match the hash returned with the token")
	}
	if _, err := ParseToken(token); err != nil {
		t.Fatalf("ParseToken(valid) = %v", err)
	}
	for _, bad := range []string{"", "short", token + "x", strings.Repeat("!", len(token))} {
		if _, err := ParseToken(bad); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("ParseToken(%q) = %v, want ErrInvalidToken", bad, err)
		}
	}
}
