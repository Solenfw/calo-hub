package dto

// BrandResponse is a registered brand. Code is the value used in API calls and
// products.brand; Name is the display label.
type BrandResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// ConvertRequest converts one or more codes to the target brand To (a brand code).
type ConvertRequest struct {
	Codes []string `json:"codes"`
	To    string   `json:"to"`
}

// Conversion statuses.
const (
	ConversionConverted = "converted"  // at least one target-brand equivalent
	ConversionNoMatch   = "no_match"   // known code, no equivalent on record
	ConversionSameBrand = "same_brand" // code already belongs to the target brand
	ConversionNotFound  = "not_found"  // code is not in the catalog
)

// ConversionResult is the outcome for one input code.
type ConversionResult struct {
	Input   string            `json:"input"`
	Status  string            `json:"status"`
	Source  *ProductResponse  `json:"source"`
	Matches []ProductResponse `json:"matches"`
}

// ConvertResponse lists one result per distinct input code, in input order.
type ConvertResponse struct {
	To      BrandResponse      `json:"to"`
	Results []ConversionResult `json:"results"`
}
