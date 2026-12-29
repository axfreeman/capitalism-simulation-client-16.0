// Package controllers implements HTTP handlers and orchestration logic for
// simulation routes.
//
// The flexible-index handlers in this file (ShowFlexibleIndex and
// ReorderFlexibleIndex) manage rendering and persistence for the customizable
// economy overview screen. Panel keys are validated, normalized, and resolved
// directly against views.FlexibleIndexCatalog so display titles, layout
// widths, and template mappings stay aligned with the catalog while preserving
// backward compatibility for legacy bare IDs and casing variants.
package controllers

import (
	"encoding/json"
	"net/http"
	"strings"

	"simulation-client/logging"
	"simulation-client/models"
	"simulation-client/views"
)

type reorderFlexibleIndexRequest struct {
	Order []string `json:"order"`
}

func ShowFlexibleIndex(w http.ResponseWriter, r *http.Request, u *models.User, sim *models.Simulation) {
	data := views.CreateTemplateData(u, "")

	fallbackDim := data.DisplayDimension
	var rawOrder []string

	if sim != nil {
		if dim := normalizeDimension(sim.Manager.DisplayDimension); dim != "" {
			fallbackDim = dim
			data.DisplayDimension = dim
		}
		if len(sim.FlexibleIndexOrder) > 0 {
			rawOrder = sim.FlexibleIndexOrder
		}
	}

	resolvedOrder := normalizePanelOrder(rawOrder, fallbackDim)
	if len(resolvedOrder) == 0 {
		resolvedOrder = append([]string(nil), views.FlexibleIndexCatalogOrder...)
	}

	if sim != nil {
		sim.FlexibleIndexOrder = resolvedOrder
	}

	// If another template needs the active order without adding PanelOrder to
	// TemplateData, pass a small payload struct to ExecuteTemplate instead.
	viewModel := struct {
		views.TemplateData
		ActivePanelOrder []string
	}{
		TemplateData:     data,
		ActivePanelOrder: resolvedOrder,
	}

	// little check to see if we have a valid non-empty viewModel
	// uncomment for debug diagnostics
	// logging.TraceInfof(logging.BrightBlue,
	// 	"flexible-index debug: sim=%v catalogLen=%d orderLen=%d resolved=%v",
	// 	sim != nil,
	// 	len(views.FlexibleIndexCatalog),
	// 	len(views.FlexibleIndexCatalogOrder),
	// 	resolvedOrder,
	// )	
	// logging.TraceInfof(
	// 	logging.BrightBlue,"flexible-index viewModel: type=%T order=%v catalogLen=%d",
	// 	viewModel,
	// 	viewModel.ActivePanelOrder,
	// 	len(viewModel.Catalog),
	// )

	if err := views.Tpl.ExecuteTemplate(w, "flexible-index.html", viewModel); err != nil {
		logging.TraceErrorf("failed rendering flexible-index.html: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func ReorderFlexibleIndex(w http.ResponseWriter, r *http.Request, u *models.User, sim *models.Simulation) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req reorderFlexibleIndexRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	fallbackDim := "Size"
	if sim != nil {
		if dim := normalizeDimension(sim.Manager.DisplayDimension); dim != "" {
			fallbackDim = dim
		}
	}

	normalizedOrder := normalizePanelOrder(req.Order, fallbackDim)
	if len(normalizedOrder) == 0 {
		normalizedOrder = append([]string(nil), views.FlexibleIndexCatalogOrder...)
	}

	if sim != nil {
		sim.FlexibleIndexOrder = normalizedOrder
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": "ok",
		"order":  normalizedOrder,
	})
}

func normalizePanelOrder(order []string, fallbackDim string) []string {
	seen := make(map[string]struct{}, len(order))
	out := make([]string, 0, len(order))

	for _, rawKey := range order {
		_, key, ok := resolveCatalogSpec(rawKey, fallbackDim)
		if !ok {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}

	return out
}

func resolveCatalogSpec(raw string, fallbackDim string) (views.PanelSpec, string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return views.PanelSpec{}, "", false
	}

	// Direct canonical match (e.g. "commodities", "industry_stock:Value").
	if spec, ok := views.FlexibleIndexCatalog[raw]; ok {
		return spec, spec.Key, true
	}

	// Legacy/bare key fallback: normalize "industry_stock" or "id:size" into id:Dimension.
	if base, explicitDim, hasColon := strings.Cut(raw, ":"); hasColon {
		id := strings.TrimSpace(base)
		dim := normalizeDimension(explicitDim)
		if id != "" && dim != "" {
			key := id + ":" + dim
			if spec, ok := views.FlexibleIndexCatalog[key]; ok {
				return spec, spec.Key, true
			}
		}
		return views.PanelSpec{}, "", false
	}

	if panelSupportsDimension(raw) {
		dim := normalizeDimension(fallbackDim)
		if dim == "" {
			dim = "Size"
		}
		key := raw + ":" + dim
		if spec, ok := views.FlexibleIndexCatalog[key]; ok {
			return spec, spec.Key, true
		}
	}

	return views.PanelSpec{}, "", false
}

func panelSupportsDimension(id string) bool {
	switch id {
	case "industry_stock", "class_stock":
		return true
	default:
		return false
	}
}

func normalizeDimension(dim string) string {
	switch strings.ToLower(strings.TrimSpace(dim)) {
	case "size":
		return "Size"
	case "value":
		return "Value"
	case "price":
		return "Price"
	default:
		return ""
	}
}