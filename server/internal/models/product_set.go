package models

// ProductCategory groups product sets (e.g. "MODULAR RETRACTOR SYSTEMS").
type ProductCategory struct {
	ID     int
	Label  string
	NameEn string
	NameVi string
	Sets   []ProductSetSummary
}

// ProductSetSummary is a set without its items. Names already prefer the
// catalog text when the set code is in products.
type ProductSetSummary struct {
	ID         int
	CategoryID int
	Label      string
	Code       string // empty when the set has no code
	NameEn     string
	NameVi     string
	ItemCount  int
}

// ProductSet is a set with its items, plus the category it belongs to.
type ProductSet struct {
	ProductSetSummary
	CategoryLabel  string
	CategoryNameEn string
	CategoryNameVi string
	Items          []ProductSetItem
}

// ProductSetItem is one line of a set. Descriptions prefer the catalog text;
// InCatalog reports whether the code exists in products.
type ProductSetItem struct {
	Position  int
	Code      string
	NameEn    string
	NameVi    string
	Quantity  int
	InCatalog bool
}
