package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/solenfw/calo-hub/internal/dto"
	"github.com/solenfw/calo-hub/internal/models"
	"github.com/solenfw/calo-hub/internal/repository"
	"github.com/solenfw/calo-hub/internal/service/pdf"
)

// ProductSetStore defines the product category/set reads the handlers need.
type ProductSetStore interface {
	ListCategories(ctx context.Context) ([]models.ProductCategory, error)
	GetSet(ctx context.Context, id int) (models.ProductSet, error)
}

var _ ProductSetStore = (*repository.ProductSetRepository)(nil)

// ProductSetHandler serves the Product Categories page: the category/set tree,
// one set's items, and a set as PDF.
type ProductSetHandler struct {
	store   ProductSetStore
	catalog CatalogStore
}

// NewProductSetHandler wires the set store and, for PDF images, the catalog.
func NewProductSetHandler(store ProductSetStore, catalog CatalogStore) *ProductSetHandler {
	return &ProductSetHandler{store: store, catalog: catalog}
}

// ListCategories returns every category with its sets.
func (h *ProductSetHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.store.ListCategories(r.Context())
	if err != nil {
		writeRepositoryError(w, err)
		return
	}

	resp := make([]dto.ProductCategoryResponse, 0, len(categories))
	for _, c := range categories {
		sets := make([]dto.ProductSetSummaryResponse, 0, len(c.Sets))
		for _, s := range c.Sets {
			sets = append(sets, toProductSetSummaryResponse(s))
		}
		resp = append(resp, dto.ProductCategoryResponse{ID: c.ID, Label: c.Label, NameEn: c.NameEn, NameVi: c.NameVi, Sets: sets})
	}
	writeJSON(w, http.StatusOK, resp)
}

// GetSet returns one set with its items.
func (h *ProductSetHandler) GetSet(w http.ResponseWriter, r *http.Request) {
	set, ok := h.loadSet(w, r)
	if !ok {
		return
	}

	items := make([]dto.ProductSetItemResponse, 0, len(set.Items))
	for _, item := range set.Items {
		items = append(items, dto.ProductSetItemResponse{
			Position:  item.Position,
			Code:      item.Code,
			NameEn:    item.NameEn,
			NameVi:    item.NameVi,
			Quantity:  item.Quantity,
			InCatalog: item.InCatalog,
		})
	}
	writeJSON(w, http.StatusOK, dto.ProductSetResponse{
		ProductSetSummaryResponse: toProductSetSummaryResponse(set.ProductSetSummary),
		Category:                  dto.ProductSetCategoryRef{Label: set.CategoryLabel, NameEn: set.CategoryNameEn, NameVi: set.CategoryNameVi},
		Items:                     items,
	})
}

// GetSetPDF renders a set with the report PDF layout. ?lang=vi uses the
// Vietnamese names and descriptions; the default is English.
func (h *ProductSetHandler) GetSetPDF(w http.ResponseWriter, r *http.Request) {
	lang := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang")))
	if lang == "" {
		lang = "en"
	}
	if lang != "en" && lang != "vi" {
		writeError(w, http.StatusBadRequest, `lang must be "en" or "vi"`)
		return
	}

	set, ok := h.loadSet(w, r)
	if !ok {
		return
	}

	title, rows := setPDFContent(set, lang)
	rows, err := resolveProductImages(r.Context(), h.catalog, rows)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to resolve set images")
		return
	}

	pdfBytes, err := pdf.GeneratePDF(r.Context(), "", title, rows)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate PDF")
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}

// setPDFContent returns the PDF title and rows for a set in lang ("en" or
// "vi"). Vietnamese falls back to English where a Vietnamese text is empty.
func setPDFContent(set models.ProductSet, lang string) (string, []models.ReportProduct) {
	pick := func(en, vi string) string {
		if lang == "vi" && strings.TrimSpace(vi) != "" {
			return vi
		}
		return en
	}

	rows := make([]models.ReportProduct, 0, len(set.Items))
	for i, item := range set.Items {
		rows = append(rows, models.ReportProduct{
			RowNo:       i + 1,
			Code:        item.Code,
			Description: pick(item.NameEn, item.NameVi),
			Quantity:    item.Quantity,
		})
	}

	title := pick(set.NameEn, set.NameVi)
	if set.Code != "" {
		title += " (" + set.Code + ")"
	}
	return title, rows
}

// loadSet parses {set_id} and fetches the set, writing the error response
// itself when it cannot.
func (h *ProductSetHandler) loadSet(w http.ResponseWriter, r *http.Request) (models.ProductSet, bool) {
	id, err := strconv.Atoi(strings.TrimSpace(chi.URLParam(r, "set_id")))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid set ID")
		return models.ProductSet{}, false
	}
	set, err := h.store.GetSet(r.Context(), id)
	if err != nil {
		writeRepositoryError(w, err)
		return models.ProductSet{}, false
	}
	return set, true
}

func toProductSetSummaryResponse(s models.ProductSetSummary) dto.ProductSetSummaryResponse {
	return dto.ProductSetSummaryResponse{
		ID:        s.ID,
		Label:     s.Label,
		Code:      s.Code,
		NameEn:    s.NameEn,
		NameVi:    s.NameVi,
		ItemCount: s.ItemCount,
	}
}

// RegisterRoutes mounts the product set endpoints.
func (h *ProductSetHandler) RegisterRoutes(r chi.Router) {
	r.Get("/sets/categories", h.ListCategories)
	r.Get("/sets/{set_id}", h.GetSet)
	r.Get("/sets/{set_id}/pdf", h.GetSetPDF)
}
