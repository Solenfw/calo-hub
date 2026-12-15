package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/solenfw/calo-hub/internal/auth"
	"github.com/solenfw/calo-hub/internal/dto"
	"github.com/solenfw/calo-hub/internal/models"
	"github.com/solenfw/calo-hub/internal/repository"
)

// AuthStore defines the account and session operations the auth handlers need.
type AuthStore interface {
	GetUserByUsername(ctx context.Context, username string) (models.User, error)
	RecordLogin(ctx context.Context, session models.Session) error
	GetSessionUser(ctx context.Context, tokenHash []byte) (models.User, error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
}

var _ AuthStore = (*repository.UserRepository)(nil)

const invalidCredentialsMessage = "invalid username or password"

type contextKey struct{}

var userContextKey = contextKey{}

// UserFromContext returns the account attached by RequireAuth.
func UserFromContext(ctx context.Context) (models.User, bool) {
	user, ok := ctx.Value(userContextKey).(models.User)
	return user, ok
}

// AuthHandler serves login/logout and guards protected routes with a session
// cookie.
type AuthHandler struct {
	store        AuthStore
	cookieSecure bool
	now          func() time.Time
}

// NewAuthHandler wires an account store into the auth endpoints. cookieSecure
// should be true whenever the app is served over HTTPS.
func NewAuthHandler(store AuthStore, cookieSecure bool) *AuthHandler {
	return &AuthHandler{store: store, cookieSecure: cookieSecure, now: time.Now}
}

// Login checks a username and password and starts a session on success.
// Unknown users, disabled users, and wrong passwords get the same response.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var payload dto.LoginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}
	username := strings.TrimSpace(payload.Username)
	if username == "" || payload.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	user, err := h.store.GetUserByUsername(r.Context(), username)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		auth.SpendPasswordCheck(payload.Password)
		writeError(w, http.StatusUnauthorized, invalidCredentialsMessage)
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if !auth.CheckPassword(user.PasswordHash, payload.Password) || !user.IsActive {
		writeError(w, http.StatusUnauthorized, invalidCredentialsMessage)
		return
	}

	token, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	expiresAt := h.now().Add(auth.SessionTTL)
	if err := h.store.RecordLogin(r.Context(), models.Session{
		TokenHash: tokenHash,
		UserID:    user.ID,
		ExpiresAt: expiresAt,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	log.Printf("login: user %q signed in", user.Username)
	h.setSessionCookie(w, token, expiresAt)
	writeJSON(w, http.StatusOK, toUserResponse(user))
}

// Logout ends the current session, if any, and clears the cookie. It is safe
// to call without a valid session.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if token, ok := sessionTokenFromRequest(r); ok {
		if err := h.store.DeleteSession(r.Context(), auth.HashToken(token)); err != nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}
	h.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

// Me returns the logged-in account. It must be mounted behind RequireAuth.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(user))
}

// RequireAuth rejects requests without a valid session and attaches the
// session's account to the request context.
func (h *AuthHandler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := sessionTokenFromRequest(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		user, err := h.store.GetSessionUser(r.Context(), auth.HashToken(token))
		switch {
		case errors.Is(err, repository.ErrNotFound):
			// Expired, revoked, or disabled: drop the stale cookie so the
			// frontend stops treating the browser as signed in.
			h.clearSessionCookie(w)
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		case err != nil:
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey, user)))
	})
}

// RegisterRoutes mounts the auth endpoints. Login and logout are public; /me
// carries its own RequireAuth.
func (h *AuthHandler) RegisterRoutes(r chi.Router) {
	r.Post("/auth/login", h.Login)
	r.Post("/auth/logout", h.Logout)
	r.With(h.RequireAuth).Get("/auth/me", h.Me)
}

func sessionTokenFromRequest(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(auth.SessionCookieName)
	if err != nil {
		return "", false
	}
	token, err := auth.ParseToken(cookie.Value)
	if err != nil {
		return "", false
	}
	return token, true
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(auth.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func toUserResponse(user models.User) dto.UserResponse {
	return dto.UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
	}
}
