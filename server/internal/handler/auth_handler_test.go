package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/solenfw/calo-hub/internal/auth"
	"github.com/solenfw/calo-hub/internal/dto"
	"github.com/solenfw/calo-hub/internal/models"
	"github.com/solenfw/calo-hub/internal/repository"
)

type fakeAuthStore struct {
	users          map[string]models.User
	getUserErr     error
	recordLoginErr error
	sessionUser    *models.User
	sessionErr     error

	recorded     []models.Session
	deletedHash  []byte
	lookedUpHash []byte
}

func (f *fakeAuthStore) GetUserByUsername(_ context.Context, username string) (models.User, error) {
	if f.getUserErr != nil {
		return models.User{}, f.getUserErr
	}
	user, ok := f.users[strings.ToLower(username)]
	if !ok {
		return models.User{}, repository.ErrNotFound
	}
	return user, nil
}

func (f *fakeAuthStore) RecordLogin(_ context.Context, session models.Session) error {
	if f.recordLoginErr != nil {
		return f.recordLoginErr
	}
	f.recorded = append(f.recorded, session)
	return nil
}

func (f *fakeAuthStore) GetSessionUser(_ context.Context, tokenHash []byte) (models.User, error) {
	f.lookedUpHash = tokenHash
	if f.sessionErr != nil {
		return models.User{}, f.sessionErr
	}
	if f.sessionUser == nil {
		return models.User{}, repository.ErrNotFound
	}
	return *f.sessionUser, nil
}

func (f *fakeAuthStore) DeleteSession(_ context.Context, tokenHash []byte) error {
	f.deletedHash = tokenHash
	return nil
}

var (
	testHashOnce sync.Once
	testHash     string
)

// testPasswordHash hashes "correct horse" once; bcrypt is deliberately slow.
func testPasswordHash(t *testing.T) string {
	t.Helper()
	testHashOnce.Do(func() {
		var err error
		testHash, err = auth.HashPassword("correct horse")
		if err != nil {
			t.Fatalf("hash password: %v", err)
		}
	})
	return testHash
}

func newTestAuthStore(t *testing.T) *fakeAuthStore {
	hash := testPasswordHash(t)
	return &fakeAuthStore{users: map[string]models.User{
		"alice": {ID: 7, Username: "alice", DisplayName: "Alice Nguyen", PasswordHash: hash, IsActive: true},
		"bob":   {ID: 8, Username: "bob", DisplayName: "Bob", PasswordHash: hash, IsActive: false},
	}}
}

func loginRequest(body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func sessionCookie(t *testing.T, recorder *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range recorder.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}
	return nil
}

func TestAuthHandlerLoginSuccess(t *testing.T) {
	store := newTestAuthStore(t)
	h := NewAuthHandler(store, true)
	fixedNow := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	h.now = func() time.Time { return fixedNow }

	recorder := httptest.NewRecorder()
	h.Login(recorder, loginRequest(`{"username":"  ALICE ","password":"correct horse"}`))

	assertJSONSuccess(t, recorder, http.StatusOK, dto.UserResponse{ID: 7, Username: "alice", DisplayName: "Alice Nguyen"})
	if strings.Contains(recorder.Body.String(), "password") {
		t.Fatalf("response leaks password data: %s", recorder.Body.String())
	}

	cookie := sessionCookie(t, recorder)
	if cookie == nil {
		t.Fatal("session cookie not set")
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Fatalf("cookie attributes = %+v, want HttpOnly, Secure, SameSite=Lax, Path=/", cookie)
	}
	if len(store.recorded) != 1 {
		t.Fatalf("recorded sessions = %d, want 1", len(store.recorded))
	}
	session := store.recorded[0]
	if session.UserID != 7 || !session.ExpiresAt.Equal(fixedNow.Add(auth.SessionTTL)) {
		t.Fatalf("session = %+v, want user 7 expiring at %v", session, fixedNow.Add(auth.SessionTTL))
	}
	if string(session.TokenHash) != string(auth.HashToken(cookie.Value)) {
		t.Fatal("stored hash does not match the cookie token")
	}
	if string(session.TokenHash) == cookie.Value {
		t.Fatal("raw token stored instead of its hash")
	}
}

func TestAuthHandlerLoginInsecureCookieForLocalHTTP(t *testing.T) {
	h := NewAuthHandler(newTestAuthStore(t), false)
	recorder := httptest.NewRecorder()
	h.Login(recorder, loginRequest(`{"username":"alice","password":"correct horse"}`))

	if cookie := sessionCookie(t, recorder); cookie == nil || cookie.Secure {
		t.Fatalf("cookie = %+v, want a non-Secure session cookie", cookie)
	}
}

func TestAuthHandlerLoginFailures(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		getUserErr  error
		recordErr   error
		wantStatus  int
		wantMessage string
	}{
		{name: "malformed JSON", body: `{`, wantStatus: http.StatusBadRequest, wantMessage: "username and password are required"},
		{name: "missing password", body: `{"username":"alice"}`, wantStatus: http.StatusBadRequest, wantMessage: "username and password are required"},
		{name: "blank username", body: `{"username":"  ","password":"x"}`, wantStatus: http.StatusBadRequest, wantMessage: "username and password are required"},
		{name: "wrong password", body: `{"username":"alice","password":"wrong horse"}`, wantStatus: http.StatusUnauthorized, wantMessage: invalidCredentialsMessage},
		{name: "unknown user", body: `{"username":"mallory","password":"correct horse"}`, wantStatus: http.StatusUnauthorized, wantMessage: invalidCredentialsMessage},
		{name: "disabled user with right password", body: `{"username":"bob","password":"correct horse"}`, wantStatus: http.StatusUnauthorized, wantMessage: invalidCredentialsMessage},
		{name: "store error", body: `{"username":"alice","password":"correct horse"}`, getUserErr: errors.New("db down"), wantStatus: http.StatusInternalServerError, wantMessage: "internal server error"},
		{name: "session write error", body: `{"username":"alice","password":"correct horse"}`, recordErr: errors.New("db down"), wantStatus: http.StatusInternalServerError, wantMessage: "internal server error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newTestAuthStore(t)
			store.getUserErr = tt.getUserErr
			store.recordLoginErr = tt.recordErr
			recorder := httptest.NewRecorder()

			NewAuthHandler(store, true).Login(recorder, loginRequest(tt.body))

			assertJSONError(t, recorder, tt.wantStatus, tt.wantMessage)
			if sessionCookie(t, recorder) != nil {
				t.Fatal("session cookie set on failed login")
			}
			if len(store.recorded) != 0 {
				t.Fatal("session recorded on failed login")
			}
		})
	}
}

func TestAuthHandlerLogout(t *testing.T) {
	token, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeAuthStore{}
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	recorder := httptest.NewRecorder()

	NewAuthHandler(store, true).Logout(recorder, req)

	assertJSONSuccess(t, recorder, http.StatusOK, map[string]string{"status": "logged out"})
	if string(store.deletedHash) != string(tokenHash) {
		t.Fatal("logout did not delete the session for the cookie token")
	}
	if cookie := sessionCookie(t, recorder); cookie == nil || cookie.MaxAge >= 0 {
		t.Fatalf("cookie = %+v, want an expiring session cookie", cookie)
	}
}

func TestAuthHandlerRequireAuth(t *testing.T) {
	token, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	alice := models.User{ID: 7, Username: "alice", DisplayName: "Alice Nguyen", IsActive: true}

	tests := []struct {
		name        string
		cookie      string
		sessionUser *models.User
		sessionErr  error
		wantStatus  int
		wantCleared bool
	}{
		{name: "no cookie", wantStatus: http.StatusUnauthorized},
		{name: "malformed cookie", cookie: "not-a-token", wantStatus: http.StatusUnauthorized},
		{name: "expired or revoked session", cookie: token, wantStatus: http.StatusUnauthorized, wantCleared: true},
		{name: "store error", cookie: token, sessionErr: errors.New("db down"), wantStatus: http.StatusInternalServerError},
		{name: "valid session", cookie: token, sessionUser: &alice, wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeAuthStore{sessionUser: tt.sessionUser, sessionErr: tt.sessionErr}
			h := NewAuthHandler(store, true)
			var gotUser models.User
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotUser, _ = UserFromContext(r.Context())
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/catalog/products", nil)
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: tt.cookie})
			}
			recorder := httptest.NewRecorder()
			h.RequireAuth(next).ServeHTTP(recorder, req)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if tt.cookie == "not-a-token" && store.lookedUpHash != nil {
				t.Fatal("malformed cookie reached the store")
			}
			if tt.sessionUser != nil {
				if string(store.lookedUpHash) != string(tokenHash) {
					t.Fatal("middleware looked up the wrong token hash")
				}
				if gotUser.ID != tt.sessionUser.ID {
					t.Fatalf("context user = %+v, want %+v", gotUser, *tt.sessionUser)
				}
			}
			cleared := sessionCookie(t, recorder)
			if tt.wantCleared != (cleared != nil && cleared.MaxAge < 0) {
				t.Fatalf("cookie cleared = %v, want %v", cleared != nil, tt.wantCleared)
			}
		})
	}
}

func TestAuthHandlerMe(t *testing.T) {
	alice := models.User{ID: 7, Username: "alice", DisplayName: "Alice Nguyen", PasswordHash: "secret-hash", IsActive: true}
	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req = req.WithContext(context.WithValue(req.Context(), userContextKey, alice))
	recorder := httptest.NewRecorder()

	NewAuthHandler(&fakeAuthStore{}, true).Me(recorder, req)

	assertJSONSuccess(t, recorder, http.StatusOK, dto.UserResponse{ID: 7, Username: "alice", DisplayName: "Alice Nguyen"})
	if strings.Contains(recorder.Body.String(), "secret-hash") {
		t.Fatal("password hash leaked in /auth/me")
	}
}
