package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"simulation-client/logging"
	"simulation-client/models"
	"simulation-client/views"
)

var defaultPanelOrder = []string{
	"industry_stock:Size",
	"industry_stock:Value",
	"industry_stock:Price",
	"class_stock:Size",
	"class_stock:Value",
	"class_stock:Price",
	"commodities",
}

type reorderFlexibleIndexRequest struct {
	Order []string `json:"order"`
}

func ShowFlexibleIndex(w http.ResponseWriter, r *http.Request, u *models.User, sim *models.Simulation) {
	data := views.CreateTemplateData(u, "")

	var order []string
	fallbackDim := data.DisplayDimension

	if sim != nil {
		if len(sim.FlexibleIndexOrder) > 0 {
			order = sim.FlexibleIndexOrder
		}
		if dim := normalizeDimension(sim.Manager.DisplayDimension); dim != "" {
			fallbackDim = dim
			data.DisplayDimension = dim
		}
	}

	data.Panels = buildFlexiblePanels(order, fallbackDim)

	if err := views.Tpl.ExecuteTemplate(w, "flexible-index.html", data); err != nil {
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
		normalizedOrder = append([]string(nil), defaultPanelOrder...)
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

func buildFlexiblePanels(order []string, fallbackDim string) []views.FlexibleIndexPanel {
	if len(order) == 0 {
		order = defaultPanelOrder
	}

	seen := make(map[string]struct{}, len(order))
	panels := make([]views.FlexibleIndexPanel, 0, len(order))

	for _, rawKey := range order {
		id, dim, key := parsePanelKey(rawKey, fallbackDim)
		if id == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}

		panel, ok := flexiblePanelTemplate(id, dim)
		if !ok {
			continue
		}

		seen[key] = struct{}{}
		panels = append(panels, panel)
	}

	return panels
}

func normalizePanelOrder(order []string, fallbackDim string) []string {
	seen := make(map[string]struct{}, len(order))
	out := make([]string, 0, len(order))

	for _, rawKey := range order {
		id, dim, key := parsePanelKey(rawKey, fallbackDim)
		if id == "" {
			continue
		}
		if _, ok := flexiblePanelTemplate(id, dim); !ok {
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

func parsePanelKey(raw string, fallbackDim string) (id string, dim string, key string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", ""
	}

	if base, explicitDim, ok := strings.Cut(raw, ":"); ok {
		id = strings.TrimSpace(base)
		dim = normalizeDimension(explicitDim)
	} else {
		id = raw
		if panelSupportsDimension(id) {
			dim = normalizeDimension(fallbackDim)
			if dim == "" {
				dim = "Size"
			}
		}
	}

	if id == "" {
		return "", "", ""
	}
	if dim == "" {
		return id, "", id
	}
	return id, dim, id + ":" + dim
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

func flexiblePanelTemplate(id string, dim string) (views.FlexibleIndexPanel, bool) {
	switch id {
	case "commodities":
		return views.FlexibleIndexPanel{
			ID:           "commodities",
			Dimension:    "",
			Title:        "Commodities",
			DrilldownURL: "/views/commodities",
			WidthClass:   "w3-col l12",
		}, true

	case "industry_stock":
		if dim == "" {
			dim = "Size"
		}
		return views.FlexibleIndexPanel{
			ID:           "industry_stock",
			Dimension:    dim,
			Title:        fmt.Sprintf("Industry Stocks (%s)", dim),
			DrilldownURL: fmt.Sprintf("/views/industry-stocks?dim=%s", dim),
			WidthClass:   "w3-col l6",
		}, true

	case "class_stock":
		if dim == "" {
			dim = "Size"
		}
		return views.FlexibleIndexPanel{
			ID:           "class_stock",
			Dimension:    dim,
			Title:        fmt.Sprintf("Class Stocks (%s)", dim),
			DrilldownURL: fmt.Sprintf("/views/class-stocks?dim=%s", dim),
			WidthClass:   "w3-col l6",
		}, true

	default:
		return views.FlexibleIndexPanel{}, false
	}
}