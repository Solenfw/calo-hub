// Package repository contains database access for application domain data.
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/solenfw/calo-hub/internal/models"
)

// ErrConflict marks a write rejected by a uniqueness constraint, such as a
// username that is already taken.
var ErrConflict = errors.New("conflicting record already exists")

const userColumns = `id, username, display_name, password_hash, is_active, created_at, updated_at, last_login_at`

// UserRepository reads and writes accounts and their login sessions.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository creates a user repository backed by a pgx connection pool.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// GetUserByUsername fetches one account; usernames match case-insensitively.
func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+userColumns+` FROM users WHERE lower(username) = lower($1)`, username)
	if err != nil {
		return models.User{}, err
	}
	defer rows.Close()

	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.User])
	if err != nil {
		return models.User{}, mapRepositoryError(err)
	}
	return user, nil
}

// ListUsers returns every account ordered by username.
func (r *UserRepository) ListUsers(ctx context.Context) ([]models.User, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+userColumns+` FROM users ORDER BY lower(username)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToStructByName[models.User])
}

// CreateUser inserts an active account. It returns ErrConflict when the
// username is already taken, ignoring case.
func (r *UserRepository) CreateUser(ctx context.Context, username, displayName, passwordHash string) (models.User, error) {
	rows, err := r.pool.Query(ctx, `
		INSERT INTO users (username, display_name, password_hash)
		VALUES ($1, $2, $3)
		RETURNING `+userColumns,
		username, displayName, passwordHash)
	if err != nil {
		return models.User{}, err
	}
	defer rows.Close()

	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.User])
	if err != nil {
		return models.User{}, mapWriteError(err)
	}
	return user, nil
}

// SetPassword replaces an account's password hash and signs out all of its
// sessions so the old password stops granting access immediately.
func (r *UserRepository) SetPassword(ctx context.Context, username, passwordHash string) error {
	return r.updateUserAndRevokeSessions(ctx,
		`UPDATE users SET password_hash = $2, updated_at = now() WHERE lower(username) = lower($1) RETURNING id`,
		username, passwordHash)
}

// SetActive enables or disables an account. Disabling also signs out all of
// its sessions.
func (r *UserRepository) SetActive(ctx context.Context, username string, active bool) error {
	if active {
		result, err := r.pool.Exec(ctx,
			`UPDATE users SET is_active = TRUE, updated_at = now() WHERE lower(username) = lower($1)`, username)
		if err != nil {
			return err
		}
		if result.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	}
	return r.updateUserAndRevokeSessions(ctx,
		`UPDATE users SET is_active = FALSE, updated_at = now() WHERE lower(username) = lower($1) RETURNING id`,
		username)
}

// updateUserAndRevokeSessions runs an UPDATE ... RETURNING id and deletes that
// user's sessions in the same transaction.
func (r *UserRepository) updateUserAndRevokeSessions(ctx context.Context, update string, args ...any) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID int64
	if err := tx.QueryRow(ctx, update, args...).Scan(&userID); err != nil {
		return mapRepositoryError(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RecordLogin stores a new session, records the login time, and prunes expired
// sessions so the table does not grow without bound.
func (r *UserRepository) RecordLogin(ctx context.Context, session models.Session) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= now()`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		session.TokenHash, session.UserID, session.ExpiresAt,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE users SET last_login_at = now() WHERE id = $1`, session.UserID,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// GetSessionUser returns the active account that owns an unexpired session.
// Expired sessions and disabled accounts both map to ErrNotFound.
func (r *UserRepository) GetSessionUser(ctx context.Context, tokenHash []byte) (models.User, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT u.id, u.username, u.display_name, u.password_hash, u.is_active,
		       u.created_at, u.updated_at, u.last_login_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND u.is_active`,
		tokenHash)
	if err != nil {
		return models.User{}, err
	}
	defer rows.Close()

	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.User])
	if err != nil {
		return models.User{}, mapRepositoryError(err)
	}
	return user, nil
}

// DeleteSession removes one session. Deleting a missing session is not an
// error, so logout is idempotent.
func (r *UserRepository) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// mapWriteError converts unique violations to ErrConflict.
func mapWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrConflict
	}
	return mapRepositoryError(err)
}
