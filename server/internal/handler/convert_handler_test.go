package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/solenfw/calo-hub/internal/dto"
	"github.com/solenfw/calo-hub/internal/models"
)

type fakeConversionStore struct {
	brands      []models.Brand
	products    map[string]models.Products
	conversions map[string][]string // source code -> target codes
	err         error

	lookedUp []string
	sources  []string
}

func (f *fakeConversionStore) ListBrands(context.Context) ([]models.Brand, error) {
	return f.brands, f.err
}

func (f *fakeConversionStore) GetProductsByCodes(_ context.Context, codes []string) ([]models.Products, error) {
	f.lookedUp = codes
	var out []models.Products
	for _, c := range codes {
		if p, ok := f.products[c]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeConversionStore) GetConversions(_ context.Context, sources []string, brand string) ([]models.ConversionMatch, error) {
	f.sources = sources
	var out []models.ConversionMatch
	for _, s := range sources {
		for _, target := range f.conversions[s] {
			if p := f.products[target]; p.Brand == brand {
				out = append(out, models.ConversionMatch{SourceCode: s, Target: p})
			}
		}
	}
	return out, nil
}

func newConversionFixture() *fakeConversionStore {
	product := func(code, brand string) models.Products {
		return models.Products{Code: code, Eng: code + " eng", Viet: code + " viet", Brand: brand}
	}
	return &fakeConversionStore{
		brands: []models.Brand{{Code: "BBraun", Name: "Aesculap (B. Braun)"}, {Code: "Martin", Name: "Martin"}},
		products: map[string]models.Products{
			"10-000-01-07": product("10-000-01-07", "Martin"),
			"10-000-02-07": product("10-000-02-07", "Martin"),
			"BA503R":       product("BA503R", "BBraun"),
			"BA504R":       product("BA504R", "BBraun"),
			"GC461R":       product("GC461R", "BBraun"),
		},
		conversions: map[string][]string{
			"10-000-01-07": {"BA503R", "BA504R"},
			"BA503R":       {"10-000-01-07"},
		},
	}
}

func jsonUnmarshal(recorder *httptest.ResponseRecorder, v any) error {
	if recorder.Code != http.StatusOK {
		return fmt.Errorf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	return json.Unmarshal(recorder.Body.Bytes(), v)
}

func convertRequest(body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/convert", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func TestConvertHandlerListBrands(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewConvertHandler(newConversionFixture()).ListBrands(recorder, httptest.NewRequest(http.MethodGet, "/convert/brands", nil))

	assertJSONSuccess(t, recorder, http.StatusOK, []dto.BrandResponse{
		{Code: "BBraun", Name: "Aesculap (B. Braun)"},
		{Code: "Martin", Name: "Martin"},
	})
}

func TestConvertHandlerConvertStatuses(t *testing.T) {
	store := newConversionFixture()
	recorder := httptest.NewRecorder()

	// Mixed brands, lowercase, padding, blanks and a duplicate in one request.
	body := `{"to":"BBraun","codes":[" 10-000-01-07 ","10-000-02-07","ba503r","NOPE","","10-000-01-07"]}`
	NewConvertHandler(store).Convert(recorder, convertRequest(body))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	var got dto.ConvertResponse
	if err := jsonUnmarshal(recorder, &got); err != nil {
		t.Fatal(err)
	}

	if got.To != (dto.BrandResponse{Code: "BBraun", Name: "Aesculap (B. Braun)"}) {
		t.Fatalf("to = %+v", got.To)
	}
	type row struct {
		input, status string
		matches       []string
		hasSource     bool
	}
	var rows []row
	for _, r := range got.Results {
		var codes []string
		for _, m := range r.Matches {
			codes = append(codes, m.Code)
		}
		rows = append(rows, row{r.Input, r.Status, codes, r.Source != nil})
	}
	want := []row{
		{"10-000-01-07", dto.ConversionConverted, []string{"BA503R", "BA504R"}, true},
		{"10-000-02-07", dto.ConversionNoMatch, nil, true},
		{"BA503R", dto.ConversionSameBrand, nil, true},
		{"NOPE", dto.ConversionNotFound, nil, false},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("results = %+v\nwant      %+v", rows, want)
	}
	if !strings.Contains(recorder.Body.String(), `"matches":[]`) {
		t.Fatal("results without matches must encode matches as [] (not null)")
	}

	// Same-brand and unknown codes never reach the conversion lookup.
	if !reflect.DeepEqual(store.sources, []string{"10-000-01-07", "10-000-02-07"}) &&
		!reflect.DeepEqual(store.sources, []string{"10-000-02-07", "10-000-01-07"}) {
		t.Fatalf("conversion lookup sources = %v, want only the Martin codes", store.sources)
	}
}

func TestConvertHandlerReverseDirection(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewConvertHandler(newConversionFixture()).Convert(recorder,
		convertRequest(`{"to":"Martin","codes":["BA503R","GC461R"]}`))

	var got dto.ConvertResponse
	if err := jsonUnmarshal(recorder, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 2 ||
		got.Results[0].Status != dto.ConversionConverted || got.Results[0].Matches[0].Code != "10-000-01-07" ||
		got.Results[1].Status != dto.ConversionNoMatch {
		t.Fatalf("results = %+v", got.Results)
	}
}

func TestConvertHandlerValidation(t *testing.T) {
	tooMany := make([]string, maxConvertCodes+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf(`"C%d"`, i)
	}

	tests := []struct {
		name        string
		body        string
		storeErr    error
		wantStatus  int
		wantMessage string
	}{
		{name: "malformed JSON", body: `{`, wantStatus: http.StatusBadRequest, wantMessage: "invalid conversion request"},
		{name: "no codes", body: `{"to":"Martin","codes":[]}`, wantStatus: http.StatusBadRequest, wantMessage: "at least one code is required"},
		{name: "only blank codes", body: `{"to":"Martin","codes":["  ",""]}`, wantStatus: http.StatusBadRequest, wantMessage: "at least one code is required"},
		{name: "too many codes", body: `{"to":"Martin","codes":[` + strings.Join(tooMany, ",") + `]}`, wantStatus: http.StatusBadRequest, wantMessage: fmt.Sprintf("at most %d codes per request", maxConvertCodes)},
		{name: "missing brand", body: `{"codes":["BA503R"]}`, wantStatus: http.StatusBadRequest, wantMessage: "unknown target brand"},
		{name: "unknown brand", body: `{"to":"Stema","codes":["BA503R"]}`, wantStatus: http.StatusBadRequest, wantMessage: "unknown target brand"},
		{name: "store error", body: `{"to":"Martin","codes":["BA503R"]}`, storeErr: errors.New("db down"), wantStatus: http.StatusInternalServerError, wantMessage: "internal server error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newConversionFixture()
			store.err = tt.storeErr
			recorder := httptest.NewRecorder()

			NewConvertHandler(store).Convert(recorder, convertRequest(tt.body))

			assertJSONError(t, recorder, tt.wantStatus, tt.wantMessage)
		})
	}
}
