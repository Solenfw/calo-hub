package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/solenfw/calo-hub/internal/models"
)

func resetUserTables(t *testing.T) *UserRepository {
	t.Helper()
	pool := repositoryTestPool(t)
	if _, err := pool.Exec(context.Background(), `TRUNCATE sessions, users RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate users: %v", err)
	}
	return NewUserRepository(pool)
}

func countSessions(t *testing.T, userID int64) int {
	t.Helper()
	var n int
	if err := repositoryTestPool(t).QueryRow(context.Background(),
		`SELECT count(*) FROM sessions WHERE user_id = $1`, userID).Scan(&n); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	return n
}

func TestUserRepositoryCreateAndLookup(t *testing.T) {
	repo := resetUserTables(t)
	ctx := context.Background()

	created, err := repo.CreateUser(ctx, "Alice", "Alice Nguyen", "hash-1")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if created.ID == 0 || !created.IsActive || created.LastLoginAt != nil {
		t.Fatalf("created = %+v, want an active user with an ID and no login", created)
	}

	got, err := repo.GetUserByUsername(ctx, "aLiCe")
	if err != nil {
		t.Fatalf("GetUserByUsername: %v", err)
	}
	if got.ID != created.ID || got.Username != "Alice" || got.PasswordHash != "hash-1" {
		t.Fatalf("got = %+v, want %+v", got, created)
	}

	if _, err := repo.CreateUser(ctx, "ALICE", "", "hash-2"); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate CreateUser error = %v, want ErrConflict", err)
	}
	if _, err := repo.GetUserByUsername(ctx, "nobody"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user error = %v, want ErrNotFound", err)
	}

	if _, err := repo.CreateUser(ctx, "bob", "", "hash-3"); err != nil {
		t.Fatalf("CreateUser bob: %v", err)
	}
	users, err := repo.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	if len(users) != 2 || users[0].Username != "Alice" || users[1].Username != "bob" {
		t.Fatalf("ListUsers = %+v, want Alice then bob", users)
	}
}

func TestUserRepositorySessions(t *testing.T) {
	repo := resetUserTables(t)
	ctx := context.Background()
	user, err := repo.CreateUser(ctx, "alice", "", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	live := models.Session{TokenHash: []byte("live-hash"), UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}
	if err := repo.RecordLogin(ctx, live); err != nil {
		t.Fatalf("RecordLogin: %v", err)
	}
	got, err := repo.GetSessionUser(ctx, live.TokenHash)
	if err != nil || got.ID != user.ID {
		t.Fatalf("GetSessionUser = %+v, %v; want user %d", got, err, user.ID)
	}
	if got.LastLoginAt == nil {
		t.Fatal("RecordLogin did not set last_login_at")
	}

	if _, err := repo.GetSessionUser(ctx, []byte("unknown")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown session error = %v, want ErrNotFound", err)
	}

	t.Run("expired sessions are rejected and pruned on the next login", func(t *testing.T) {
		expired := models.Session{TokenHash: []byte("old-hash"), UserID: user.ID, ExpiresAt: time.Now().Add(-time.Minute)}
		if _, err := repositoryTestPool(t).Exec(ctx,
			`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
			expired.TokenHash, expired.UserID, expired.ExpiresAt); err != nil {
			t.Fatalf("insert expired session: %v", err)
		}
		if _, err := repo.GetSessionUser(ctx, expired.TokenHash); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expired session error = %v, want ErrNotFound", err)
		}
		if err := repo.RecordLogin(ctx, models.Session{TokenHash: []byte("new-hash"), UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
			t.Fatalf("RecordLogin: %v", err)
		}
		if n := countSessions(t, user.ID); n != 2 {
			t.Fatalf("sessions = %d, want 2 (expired one pruned)", n)
		}
	})

	t.Run("logout deletes the session idempotently", func(t *testing.T) {
		if err := repo.DeleteSession(ctx, []byte("new-hash")); err != nil {
			t.Fatalf("DeleteSession: %v", err)
		}
		if err := repo.DeleteSession(ctx, []byte("new-hash")); err != nil {
			t.Fatalf("second DeleteSession: %v", err)
		}
		if _, err := repo.GetSessionUser(ctx, []byte("new-hash")); !errors.Is(err, ErrNotFound) {
			t.Fatalf("deleted session error = %v, want ErrNotFound", err)
		}
	})
}

func TestUserRepositoryPasswordAndActivationRevokeSessions(t *testing.T) {
	repo := resetUserTables(t)
	ctx := context.Background()
	user, err := repo.CreateUser(ctx, "alice", "", "old-hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	login := func(hash string) {
		t.Helper()
		if err := repo.RecordLogin(ctx, models.Session{TokenHash: []byte(hash), UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
			t.Fatalf("RecordLogin: %v", err)
		}
	}

	login("s1")
	if err := repo.SetPassword(ctx, "ALICE", "new-hash"); err != nil {
		t.Fatalf("SetPassword: %v", err)
	}
	if n := countSessions(t, user.ID); n != 0 {
		t.Fatalf("sessions after password change = %d, want 0", n)
	}
	got, _ := repo.GetUserByUsername(ctx, "alice")
	if got.PasswordHash != "new-hash" {
		t.Fatalf("password hash = %q, want new-hash", got.PasswordHash)
	}

	login("s2")
	if err := repo.SetActive(ctx, "alice", false); err != nil {
		t.Fatalf("SetActive(false): %v", err)
	}
	if n := countSessions(t, user.ID); n != 0 {
		t.Fatalf("sessions after disable = %d, want 0", n)
	}

	// A session created while disabled (e.g. a race) still does not authenticate.
	login("s3")
	if _, err := repo.GetSessionUser(ctx, []byte("s3")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("disabled user session error = %v, want ErrNotFound", err)
	}

	if err := repo.SetActive(ctx, "alice", true); err != nil {
		t.Fatalf("SetActive(true): %v", err)
	}
	if _, err := repo.GetSessionUser(ctx, []byte("s3")); err != nil {
		t.Fatalf("session after re-enable: %v", err)
	}

	for name, err := range map[string]error{
		"SetPassword":     repo.SetPassword(ctx, "nobody", "x"),
		"SetActive false": repo.SetActive(ctx, "nobody", false),
		"SetActive true":  repo.SetActive(ctx, "nobody", true),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s on missing user = %v, want ErrNotFound", name, err)
		}
	}
}
