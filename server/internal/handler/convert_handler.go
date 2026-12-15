package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/solenfw/calo-hub/internal/dto"
	"github.com/solenfw/calo-hub/internal/models"
	"github.com/solenfw/calo-hub/internal/repository"
)

// maxConvertCodes caps one conversion request (single or bulk).
const maxConvertCodes = 1000

// ConversionStore defines the brand and code-mapping reads the convert
// endpoints need.
type ConversionStore interface {
	ListBrands(ctx context.Context) ([]models.Brand, error)
	GetProductsByCodes(ctx context.Context, codes []string) ([]models.Products, error)
	GetConversions(ctx context.Context, sourceCodes []string, targetBrand string) ([]models.ConversionMatch, error)
}

var _ ConversionStore = (*repository.ConversionRepository)(nil)

// ConvertHandler converts product codes between brands.
type ConvertHandler struct {
	store ConversionStore
}

// NewConvertHandler wires a conversion store into the convert endpoints.
func NewConvertHandler(store ConversionStore) *ConvertHandler {
	return &ConvertHandler{store: store}
}

// ListBrands returns the registered brands for the brand pickers.
func (h *ConvertHandler) ListBrands(w http.ResponseWriter, r *http.Request) {
	brands, err := h.store.ListBrands(r.Context())
	if err != nil {
		writeRepositoryError(w, err)
		return
	}

	resp := make([]dto.BrandResponse, 0, len(brands))
	for _, b := range brands {
		resp = append(resp, toBrandResponse(b))
	}
	writeJSON(w, http.StatusOK, resp)
}

// Convert converts one or many codes to the requested brand. The source brand
// comes from each code's catalog entry, so codes from different brands can be
// mixed in one request.
func (h *ConvertHandler) Convert(w http.ResponseWriter, r *http.Request) {
	var payload dto.ConvertRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid conversion request")
		return
	}

	codes := normalizeCodes(payload.Codes)
	switch {
	case len(codes) == 0:
		writeError(w, http.StatusBadRequest, "at least one code is required")
		return
	case len(codes) > maxConvertCodes:
		writeError(w, http.StatusBadRequest, fmt.Sprintf("at most %d codes per request", maxConvertCodes))
		return
	}

	target, err := h.findBrand(r.Context(), strings.TrimSpace(payload.To))
	if err != nil {
		writeRepositoryError(w, err)
		return
	}
	if target == nil {
		writeError(w, http.StatusBadRequest, "unknown target brand")
		return
	}

	products, err := h.store.GetProductsByCodes(r.Context(), codes)
	if err != nil {
		writeRepositoryError(w, err)
		return
	}
	byCode := make(map[string]models.Products, len(products))
	var convertible []string
	for _, p := range products {
		byCode[p.Code] = p
		if p.Brand != target.Code {
			convertible = append(convertible, p.Code)
		}
	}

	conversions, err := h.store.GetConversions(r.Context(), convertible, target.Code)
	if err != nil {
		writeRepositoryError(w, err)
		return
	}
	matchesBySource := make(map[string][]dto.ProductResponse)
	for _, m := range conversions {
		matchesBySource[m.SourceCode] = append(matchesBySource[m.SourceCode], toProductResponse(m.Target))
	}

	results := make([]dto.ConversionResult, 0, len(codes))
	for _, code := range codes {
		result := dto.ConversionResult{Input: code, Matches: []dto.ProductResponse{}}
		source, ok := byCode[code]
		switch {
		case !ok:
			result.Status = dto.ConversionNotFound
		case source.Brand == target.Code:
			result.Status = dto.ConversionSameBrand
		case len(matchesBySource[code]) > 0:
			result.Status = dto.ConversionConverted
			result.Matches = matchesBySource[code]
		default:
			result.Status = dto.ConversionNoMatch
		}
		if ok {
			sourceResp := toProductResponse(source)
			result.Source = &sourceResp
		}
		results = append(results, result)
	}

	writeJSON(w, http.StatusOK, dto.ConvertResponse{To: toBrandResponse(*target), Results: results})
}

// findBrand returns the registered brand with this code, or nil.
func (h *ConvertHandler) findBrand(ctx context.Context, code string) (*models.Brand, error) {
	if code == "" {
		return nil, nil
	}
	brands, err := h.store.ListBrands(ctx)
	if err != nil {
		return nil, err
	}
	for _, b := range brands {
		if b.Code == code {
			return &b, nil
		}
	}
	return nil, nil
}

// normalizeCodes trims and uppercases codes (catalog codes are uppercase),
// drops blanks, and removes duplicates while keeping the first occurrence.
func normalizeCodes(raw []string) []string {
	seen := make(map[string]bool, len(raw))
	codes := make([]string, 0, len(raw))
	for _, c := range raw {
		c = strings.ToUpper(strings.TrimSpace(c))
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		codes = append(codes, c)
	}
	return codes
}

func toBrandResponse(b models.Brand) dto.BrandResponse {
	return dto.BrandResponse{Code: b.Code, Name: b.Name}
}

// RegisterRoutes mounts the convert endpoints.
func (h *ConvertHandler) RegisterRoutes(r chi.Router) {
	r.Get("/convert/brands", h.ListBrands)
	r.Post("/convert", h.Convert)
}
