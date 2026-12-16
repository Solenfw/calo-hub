package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/solenfw/calo-hub/internal/dto"
	"github.com/solenfw/calo-hub/internal/models"
	"github.com/solenfw/calo-hub/internal/repository"
)

type fakeProductSetStore struct {
	categories []models.ProductCategory
	sets       map[int]models.ProductSet
	err        error
}

func (f *fakeProductSetStore) ListCategories(context.Context) ([]models.ProductCategory, error) {
	return f.categories, f.err
}

func (f *fakeProductSetStore) GetSet(_ context.Context, id int) (models.ProductSet, error) {
	if f.err != nil {
		return models.ProductSet{}, f.err
	}
	set, ok := f.sets[id]
	if !ok {
		return models.ProductSet{}, repository.ErrNotFound
	}
	return set, nil
}

func sampleProductSet() models.ProductSet {
	return models.ProductSet{
		ProductSetSummary: models.ProductSetSummary{ID: 1, CategoryID: 1, Label: "1", Code: "15-924-00-04", NameEn: "marTract frame", NameVi: "Khung marTract", ItemCount: 2},
		CategoryLabel:     "A",
		CategoryNameEn:    "MODULAR RETRACTOR SYSTEMS",
		CategoryNameVi:    "BÁNH MO-ĐUN SET",
		Items: []models.ProductSetItem{
			{Position: 1, Code: "15-920-10-07", NameEn: "bracket", NameVi: "khung giữ", Quantity: 2, InCatalog: true},
			{Position: 2, Code: "03-001-00-01", NameEn: "sheet only", NameVi: "", Quantity: 1},
		},
	}
}

func newFakeProductSetStore() *fakeProductSetStore {
	set := sampleProductSet()
	return &fakeProductSetStore{
		categories: []models.ProductCategory{{ID: 1, Label: "A", NameEn: set.CategoryNameEn, NameVi: set.CategoryNameVi, Sets: []models.ProductSetSummary{set.ProductSetSummary}}},
		sets:       map[int]models.ProductSet{1: set},
	}
}

func TestProductSetHandlerListCategories(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewProductSetHandler(newFakeProductSetStore(), nil).ListCategories(recorder, httptest.NewRequest(http.MethodGet, "/sets/categories", nil))

	assertJSONSuccess(t, recorder, http.StatusOK, []dto.ProductCategoryResponse{{
		ID: 1, Label: "A", NameEn: "MODULAR RETRACTOR SYSTEMS", NameVi: "BÁNH MO-ĐUN SET",
		Sets: []dto.ProductSetSummaryResponse{{ID: 1, Label: "1", Code: "15-924-00-04", NameEn: "marTract frame", NameVi: "Khung marTract", ItemCount: 2}},
	}})
}

func TestProductSetHandlerGetSet(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewProductSetHandler(newFakeProductSetStore(), nil).GetSet(recorder,
		requestWithRouteParams(http.MethodGet, "/sets/1", map[string]string{"set_id": "1"}))

	assertJSONSuccess(t, recorder, http.StatusOK, dto.ProductSetResponse{
		ProductSetSummaryResponse: dto.ProductSetSummaryResponse{ID: 1, Label: "1", Code: "15-924-00-04", NameEn: "marTract frame", NameVi: "Khung marTract", ItemCount: 2},
		Category:                  dto.ProductSetCategoryRef{Label: "A", NameEn: "MODULAR RETRACTOR SYSTEMS", NameVi: "BÁNH MO-ĐUN SET"},
		Items: []dto.ProductSetItemResponse{
			{Position: 1, Code: "15-920-10-07", NameEn: "bracket", NameVi: "khung giữ", Quantity: 2, InCatalog: true},
			{Position: 2, Code: "03-001-00-01", NameEn: "sheet only", NameVi: "", Quantity: 1},
		},
	})
}

func TestProductSetHandlerErrors(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		path        string
		storeErr    error
		pdf         bool
		wantStatus  int
		wantMessage string
	}{
		{name: "invalid id", id: "abc", wantStatus: http.StatusBadRequest, wantMessage: "invalid set ID"},
		{name: "zero id", id: "0", wantStatus: http.StatusBadRequest, wantMessage: "invalid set ID"},
		{name: "missing set", id: "42", wantStatus: http.StatusNotFound, wantMessage: "not found"},
		{name: "store error", id: "1", storeErr: errors.New("db down"), wantStatus: http.StatusInternalServerError, wantMessage: "internal server error"},
		{name: "pdf bad lang", id: "1", path: "/sets/1/pdf?lang=fr", pdf: true, wantStatus: http.StatusBadRequest, wantMessage: `lang must be "en" or "vi"`},
		{name: "pdf missing set", id: "42", path: "/sets/42/pdf", pdf: true, wantStatus: http.StatusNotFound, wantMessage: "not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newFakeProductSetStore()
			store.err = tt.storeErr
			h := NewProductSetHandler(store, nil)
			path := tt.path
			if path == "" {
				path = "/sets/" + tt.id
			}
			recorder := httptest.NewRecorder()
			req := requestWithRouteParams(http.MethodGet, path, map[string]string{"set_id": tt.id})
			if tt.pdf {
				h.GetSetPDF(recorder, req)
			} else {
				h.GetSet(recorder, req)
			}
			assertJSONError(t, recorder, tt.wantStatus, tt.wantMessage)
		})
	}
}

func TestProductSetHandlerPDF(t *testing.T) {
	for _, lang := range []string{"", "en", "VI"} {
		recorder := httptest.NewRecorder()
		NewProductSetHandler(newFakeProductSetStore(), nil).GetSetPDF(recorder,
			requestWithRouteParams(http.MethodGet, "/sets/1/pdf?lang="+lang, map[string]string{"set_id": "1"}))

		if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "application/pdf" {
			t.Fatalf("lang %q: status %d, Content-Type %q", lang, recorder.Code, recorder.Header().Get("Content-Type"))
		}
		if body := recorder.Body.Bytes(); len(body) < 5 || string(body[:5]) != "%PDF-" {
			t.Fatalf("lang %q: body is not a PDF", lang)
		}
	}
}

func TestSetPDFContent(t *testing.T) {
	set := sampleProductSet()

	title, rows := setPDFContent(set, "en")
	if title != "marTract frame (15-924-00-04)" || rows[0].Description != "bracket" || rows[0].Quantity != 2 || rows[1].RowNo != 2 {
		t.Fatalf("en: title %q rows %+v", title, rows)
	}

	title, rows = setPDFContent(set, "vi")
	if title != "Khung marTract (15-924-00-04)" || rows[0].Description != "khung giữ" {
		t.Fatalf("vi: title %q rows %+v", title, rows)
	}
	if rows[1].Description != "sheet only" {
		t.Fatalf("vi with empty Vietnamese = %q, want the English fallback", rows[1].Description)
	}

	set.Code = ""
	if title, _ = setPDFContent(set, "en"); title != "marTract frame" {
		t.Fatalf("title without set code = %q", title)
	}
}
