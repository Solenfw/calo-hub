package models

// Brand is a registered product brand. Code is the value stored in
// products.brand; Name is what the UI shows.
type Brand struct {
	Code string `db:"code"`
	Name string `db:"name"`
}

// ConversionMatch is one target product that a source code converts to.
type ConversionMatch struct {
	SourceCode string
	Target     Products
}
