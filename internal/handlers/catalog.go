// Package handlers contains HTTP handlers — the "driving adapter" in hexagonal architecture.
// Handlers translate HTTP requests into domain service calls and HTTP responses.
// They should contain ZERO business logic — only request parsing, service calls, and response encoding.
//
// Interview talking point:
// "Handlers are thin. They don't know anything about caches or databases.
//  They call the domain service, which calls ports, which call adapters.
//  If we switch from net/http to gRPC, we write new handlers — domain logic unchanged."
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"catalog-service/internal/domain"
)

// catalogServicer is a local interface the handler depends on.
// This avoids importing the domain package's concrete service and keeps handlers decoupled.
// We could also define this in ports — either works.
type catalogServicer interface {
	GetItem(ctx context.Context, id string) (*domain.Item, error)
	ListItems(ctx context.Context, filter domain.ListFilter) ([]*domain.Item, error)
	SaveItem(ctx context.Context, item *domain.Item) error
}

// Handler holds the HTTP handler for catalog operations.
type Handler struct {
	service catalogServicer
	logger  *slog.Logger
}

// NewHandler creates a Handler wired to the given service.
func NewHandler(service catalogServicer, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// RegisterRoutes attaches all catalog routes to the given mux.
// Using a method on Handler keeps route registration co-located with handlers.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", h.HealthCheck)
	mux.HandleFunc("GET /v1/items/{id}", h.GetItem)
	mux.HandleFunc("GET /v1/items", h.ListItems)
	mux.HandleFunc("POST /v1/items", h.SaveItem)
}

// HealthCheck handles GET /healthz.
// Essential for GKE liveness probes and Cloud Run health checks.
// Responds 200 OK with a simple JSON body.
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

// GetItem handles GET /v1/items/{id}.
// Uses Go 1.22+ path value extraction — no third-party router needed.
//
// Flow: parse id → call service.GetItem → encode response or error
func (h *Handler) GetItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "item id is required")
		return
	}

	item, err := h.service.GetItem(r.Context(), id)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "GetItem failed", "id", id, "err", err)
		if errors.Is(err, domain.ErrItemNotFound) {
			writeError(w, http.StatusNotFound, "item not found")
			return
		}
		if errors.Is(err, domain.ErrInvalidID) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, item)
}

// ListItems handles GET /v1/items.
// Supports optional query params: category, in_stock.
func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) {
	filter := domain.ListFilter{
		Limit:  20,
		Offset: 0,
	}

	if cat := r.URL.Query().Get("category"); cat != "" {
		filter.Category = domain.Category(cat)
	}
	if inStock := r.URL.Query().Get("in_stock"); inStock == "true" {
		t := true
		filter.InStock = &t
	} else if inStock == "false" {
		f := false
		filter.InStock = &f
	}

	items, err := h.service.ListItems(r.Context(), filter)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "ListItems failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Always return an array, never null — good API hygiene
	if items == nil {
		items = []*domain.Item{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
	})
}

// SaveItem handles POST /v1/items.
// Decodes the request body, calls domain validation, and persists.
func (h *Handler) SaveItem(w http.ResponseWriter, r *http.Request) {
	var item domain.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if err := h.service.SaveItem(r.Context(), &item); err != nil {
		h.logger.ErrorContext(r.Context(), "SaveItem failed", "id", item.ID, "err", err)
		if errors.Is(err, domain.ErrInvalidID) || errors.Is(err, domain.ErrInvalidPayload) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

// --- Response helpers ---

// apiError is the standard error response shape.
type apiError struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// At this point headers are sent — can't change status. Just log.
		slog.Error("writeJSON encode failed", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{Error: msg, Code: status})
}
