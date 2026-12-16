package router_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/solenfw/calo-hub/internal/auth"
	"github.com/solenfw/calo-hub/internal/handler"
	"github.com/solenfw/calo-hub/internal/models"
	"github.com/solenfw/calo-hub/internal/repository"
	"github.com/solenfw/calo-hub/internal/router"
)

// openGate lets every request through so the dispatch tests exercise routing
// only; the session checks are covered by the TestNewRoutes*Session tests.
type openGate struct{}

func (openGate) RegisterRoutes(chi.Router)                  {}
func (openGate) RequireAuth(next http.Handler) http.Handler { return next }

// sessionStore accepts exactly one session token hash.
type sessionStore struct {
	validHash []byte
}

func (s sessionStore) GetUserByUsername(context.Context, string) (models.User, error) {
	return models.User{}, repository.ErrNotFound
}

func (s sessionStore) RecordLogin(context.Context, models.Session) error { return nil }

func (s sessionStore) GetSessionUser(_ context.Context, tokenHash []byte) (models.User, error) {
	if s.validHash != nil && string(tokenHash) == string(s.validHash) {
		return models.User{ID: 1, Username: "alice", IsActive: true}, nil
	}
	return models.User{}, repository.ErrNotFound
}

func (s sessionStore) DeleteSession(context.Context, []byte) error { return nil }

func TestNewRoutesRejectProtectedRoutesWithoutSession(t *testing.T) {
	store := &recordingCatalogStore{}
	r := router.New(handler.NewAuthHandler(sessionStore{}, true), nil,
		handler.NewCatalogHandler(store), handler.NewReportHandler(store))

	for _, path := range []string{"/catalog/products?q=knife", "/report/", "/report/all/1", "/report/template", "/auth/me"} {
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusUnauthorized {
			t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusUnauthorized)
		}
	}
	if store.called != "" {
		t.Fatalf("handler called = %q without a session", store.called)
	}

	// Login and logout stay reachable without a session.
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/auth/logout", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST /auth/logout status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestHealthCheckIsPublic(t *testing.T) {
	r := router.New(handler.NewAuthHandler(sessionStore{}, true), nil)

	for _, method := range []string{http.MethodGet, http.MethodHead} {
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, httptest.NewRequest(method, router.HealthPath, nil))

		if recorder.Code != http.StatusOK {
			t.Fatalf("%s %s status = %d, want %d without a session", method, router.HealthPath, recorder.Code, http.StatusOK)
		}
		if method == http.MethodGet && recorder.Body.String() != "{\"status\":\"ok\"}\n" {
			t.Fatalf("body = %q", recorder.Body.String())
		}
	}
}

func TestNewRoutesAllowProtectedRoutesWithSession(t *testing.T) {
	token, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	store := &recordingCatalogStore{}
	r := router.New(handler.NewAuthHandler(sessionStore{validHash: tokenHash}, true), nil,
		handler.NewCatalogHandler(store))

	req := httptest.NewRequest(http.MethodGet, "/catalog/products?q=knife", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if store.called != "GetProductsByTerms" {
		t.Fatalf("called = %q, want GetProductsByTerms", store.called)
	}
}

type recordingCatalogStore struct {
	called   string
	code     string
	name     string
	reportID int
	terms    []string
}

func (s *recordingCatalogStore) reset() {
	s.called = ""
	s.code = ""
	s.name = ""
	s.reportID = 0
	s.terms = nil
}

func (s *recordingCatalogStore) GetProductByCode(_ context.Context, code string) (models.Products, error) {
	s.called = "GetProductByCode"
	s.code = code
	return models.Products{Code: code}, nil
}

func (s *recordingCatalogStore) GetProductsByTerms(_ context.Context, terms []string) ([]models.Products, error) {
	s.called = "GetProductsByTerms"
	s.terms = append([]string(nil), terms...)
	return []models.Products{}, nil
}

func (s *recordingCatalogStore) GetImagesByCode(_ context.Context, code string) (models.Images, error) {
	s.called = "GetImagesByCode"
	s.code = code
	return models.Images{Code: code, Images: []string{}}, nil
}

func (s *recordingCatalogStore) GetAllMartinReportLists(context.Context) ([]models.MartinReportList, error) {
	s.called = "GetAllMartinReportLists"
	return []models.MartinReportList{}, nil
}

func (s *recordingCatalogStore) GetMartinReportListByName(_ context.Context, name string) (models.MartinReportList, error) {
	s.called = "GetMartinReportListByName"
	s.name = name
	return models.MartinReportList{Name: name}, nil
}

func (s *recordingCatalogStore) GetReportProductsByReportID(_ context.Context, reportID int) ([]models.ReportProduct, error) {
	s.called = "GetReportProductsByReportID"
	s.reportID = reportID
	return []models.ReportProduct{}, nil
}

func (s *recordingCatalogStore) CreateMartinReportList(_ context.Context, name string) (models.MartinReportList, error) {
	s.called = "CreateMartinReportList"
	s.name = name
	return models.MartinReportList{ID: 1, Name: name}, nil
}

func (s *recordingCatalogStore) DeleteMartinReportList(_ context.Context, reportID int) error {
	s.called = "DeleteMartinReportList"
	s.reportID = reportID
	return nil
}

func (s *recordingCatalogStore) SetReportProducts(_ context.Context, reportID int, products []models.ReportProduct) error {
	s.called = "SetReportProducts"
	s.reportID = reportID
	return nil
}

func TestNewRoutesDispatchToExpectedHandler(t *testing.T) {
	store := &recordingCatalogStore{}
	catalogHandler := handler.NewCatalogHandler(store)
	catalogReportHandler := handler.NewReportHandler(store)
	r := router.New(openGate{}, nil, catalogHandler, catalogReportHandler)

	tests := []struct {
		name       string
		path       string
		wantCalled string
		wantCode   string
		wantName   string
		wantID     int
		wantTerms  []string
	}{
		{
			name:       "products search route",
			path:       "/catalog/products?q=knife",
			wantCalled: "GetProductsByTerms",
			wantTerms:  []string{"knife"},
		},
		{
			name:       "product code route",
			path:       "/catalog/products/AA804R",
			wantCalled: "GetProductByCode",
			wantCode:   "AA804R",
		},
		{
			name:       "images route",
			path:       "/catalog/images/AA804R",
			wantCalled: "GetImagesByCode",
			wantCode:   "AA804R",
		},
		{
			name:       "Martin report list route",
			path:       "/report/",
			wantCalled: "GetAllMartinReportLists",
		},
		{
			name:       "Martin report list route without trailing slash",
			path:       "/report",
			wantCalled: "GetAllMartinReportLists",
		},
		{
			name:       "Martin report name route",
			path:       "/report/monthly",
			wantCalled: "GetMartinReportListByName",
			wantName:   "monthly",
		},
		{
			name:       "Martin report PDF route",
			path:       "/report/monthly/pdf",
			wantCalled: "GetReportProductsByReportID",
			wantName:   "monthly",
			wantID:     0,
		},
		{
			name:       "Martin report products route",
			path:       "/report/all/42",
			wantCalled: "GetReportProductsByReportID",
			wantID:     42,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store.reset()
			recorder := httptest.NewRecorder()
			r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			if store.called != tt.wantCalled {
				t.Fatalf("called = %q, want %q", store.called, tt.wantCalled)
			}
			if tt.wantCode != "" && store.code != tt.wantCode {
				t.Fatalf("code = %q, want %q", store.code, tt.wantCode)
			}
			if tt.wantName != "" && store.name != tt.wantName {
				t.Fatalf("name = %q, want %q", store.name, tt.wantName)
			}
			if tt.wantID != 0 && store.reportID != tt.wantID {
				t.Fatalf("report ID = %d, want %d", store.reportID, tt.wantID)
			}
			if tt.wantTerms != nil && !reflect.DeepEqual(store.terms, tt.wantTerms) {
				t.Fatalf("terms = %#v, want %#v", store.terms, tt.wantTerms)
			}
		})
	}
}

func TestNewRoutesServesMartinTemplateDownload(t *testing.T) {
	store := &recordingCatalogStore{}
	r := router.New(openGate{}, nil, handler.NewCatalogHandler(store), handler.NewReportHandler(store))
	recorder := httptest.NewRecorder()

	r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/report/template", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if recorder.Header().Get("Content-Disposition") == "" {
		t.Fatal("Content-Disposition header missing for template download")
	}
	if len(recorder.Body.Bytes()) == 0 {
		t.Fatal("template download body is empty")
	}
	if store.called != "" {
		t.Fatalf("handler called = %q, want no catalog/report store invocation", store.called)
	}
}

func TestNewRoutesRejectsWrongMethod(t *testing.T) {
	store := &recordingCatalogStore{}
	r := router.New(openGate{}, nil, handler.NewCatalogHandler(store))
	recorder := httptest.NewRecorder()

	r.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/catalog/products?q=knife", nil))

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
	if store.called != "" {
		t.Fatalf("handler called = %q, want no handler invocation", store.called)
	}
}

func TestNewRoutesReturnsNotFoundForUnknownPath(t *testing.T) {
	store := &recordingCatalogStore{}
	r := router.New(openGate{}, nil, handler.NewCatalogHandler(store))
	recorder := httptest.NewRecorder()

	r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/catalog/not-a-route", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
	if store.called != "" {
		t.Fatalf("handler called = %q, want no handler invocation", store.called)
	}
}
