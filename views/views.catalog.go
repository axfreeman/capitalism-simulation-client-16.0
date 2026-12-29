// Package views provides presentation types, template data structures, and
// UI catalog metadata for rendering HTML templates.
//
// This file (views.catalog.go) defines the canonical panel catalog for the
// customizable flexible-index economy screen. Each entry maps a panel key
// (such as "commodities" or "industry_stock:Value") to its explicit Go
// template name, display title, and layout hints so that panel ordering,
// toolbar selectors, and template rendering stay in sync without duplicating
// conditional branches across handlers and HTML templates.
//
// Catalog entries are intended to be treated as read-only configuration:
// handlers in controllers should validate and normalize persisted order keys
// against the catalog, while templates should rely on the registered
// template names and layout metadata rather than hardcoding component lists.
package views

// PanelSpec describes a single customizable component that can appear on the
// flexible-index economy screen.
type PanelSpec struct {
	Key          string
	ID           string
	Dimension    string
	TemplateName string
	Title        string
	Category     string
	FullWidth    bool
}

// FlexibleIndexCatalogOrder defines the canonical display order for the
// panel catalog (for example, in the "Add panel" selector).
var FlexibleIndexCatalogOrder = []string{
	"industry_stock:Size",
	"industry_stock:Value",
	"industry_stock:Price",
	"class_stock:Size",
	"class_stock:Value",
	"class_stock:Price",
	"commodities",
}

// FlexibleIndexCatalog maps canonical panel keys (including id:dimension
// composite keys) to their rendering metadata.
var FlexibleIndexCatalog = map[string]PanelSpec{
	"industry_stock:Size": {
		Key:          "industry_stock:Size",
		ID:           "industry_stock",
		Dimension:    "Size",
		TemplateName: "industry-table-sizes.html",
		Title:        "Industries (Size)",
		Category:     "Stocks",
	},
	"industry_stock:Value": {
		Key:          "industry_stock:Value",
		ID:           "industry_stock",
		Dimension:    "Value",
		TemplateName: "industry-table-values.html",
		Title:        "Industries (Value)",
		Category:     "Stocks",
	},
	"industry_stock:Price": {
		Key:          "industry_stock:Price",
		ID:           "industry_stock",
		Dimension:    "Price",
		TemplateName: "industry-table-prices.html",
		Title:        "Industries (Price)",
		Category:     "Stocks",
	},
	"class_stock:Size": {
		Key:          "class_stock:Size",
		ID:           "class_stock",
		Dimension:    "Size",
		TemplateName: "class-table-sizes.html",
		Title:        "Classes (Size)",
		Category:     "Stocks",
	},
	"class_stock:Value": {
		Key:          "class_stock:Value",
		ID:           "class_stock",
		Dimension:    "Value",
		TemplateName: "class-table-values.html",
		Title:        "Classes (Value)",
		Category:     "Stocks",
	},
	"class_stock:Price": {
		Key:          "class_stock:Price",
		ID:           "class_stock",
		Dimension:    "Price",
		TemplateName: "class-table-prices.html",
		Title:        "Classes (Price)",
		Category:     "Stocks",
	},
	"commodities": {
		Key:          "commodities",
		ID:           "commodities",
		TemplateName: "commodity-table.html",
		Title:        "Commodities",
		Category:     "Markets",
		FullWidth:    true,
	},
}

// LookupPanelSpec returns the catalog entry for key, with an optional
// fallback dimension when key is a bare panel ID such as "industry_stock".
func LookupPanelSpec(key, fallbackDimension string) (PanelSpec, bool) {
	if spec, ok := FlexibleIndexCatalog[key]; ok {
		return spec, true
	}
	if fallbackDimension != "" {
		scoped := key + ":" + fallbackDimension
		if spec, ok := FlexibleIndexCatalog[scoped]; ok {
			return spec, true
		}
	}
	return PanelSpec{}, false
}