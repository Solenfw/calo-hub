package dto

// ProductSetSummaryResponse is a set in the category list (no items).
type ProductSetSummaryResponse struct {
	ID        int    `json:"id"`
	Label     string `json:"label"`
	Code      string `json:"code"`
	NameEn    string `json:"name_en"`
	NameVi    string `json:"name_vi"`
	ItemCount int    `json:"item_count"`
}

// ProductCategoryResponse is a category with its sets.
type ProductCategoryResponse struct {
	ID     int                         `json:"id"`
	Label  string                      `json:"label"`
	NameEn string                      `json:"name_en"`
	NameVi string                      `json:"name_vi"`
	Sets   []ProductSetSummaryResponse `json:"sets"`
}

// ProductSetCategoryRef names the category a set belongs to.
type ProductSetCategoryRef struct {
	Label  string `json:"label"`
	NameEn string `json:"name_en"`
	NameVi string `json:"name_vi"`
}

// ProductSetItemResponse is one line of a set.
type ProductSetItemResponse struct {
	Position  int    `json:"position"`
	Code      string `json:"code"`
	NameEn    string `json:"name_en"`
	NameVi    string `json:"name_vi"`
	Quantity  int    `json:"quantity"`
	InCatalog bool   `json:"in_catalog"`
}

// ProductSetResponse is a set with its items.
type ProductSetResponse struct {
	ProductSetSummaryResponse
	Category ProductSetCategoryRef    `json:"category"`
	Items    []ProductSetItemResponse `json:"items"`
}
