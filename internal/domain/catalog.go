// Package domain contains the core business logic and types.
// This layer has NO imports from infrastructure packages — no Redis, no HTTP, no DB drivers.
// This is the heart of hexagonal architecture: the domain is pure Go.
package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

// --- Core Domain Errors ---

var (
	ErrItemNotFound   = errors.New("catalog item not found")
	ErrInvalidID      = errors.New("item id must not be empty")
	ErrInvalidPayload = errors.New("invalid item payload")
)

// --- Domain Types ---

// Category represents a product classification.
type Category string

const (
	CategoryTools      Category = "tools"
	CategoryLumber     Category = "lumber"
	CategoryPlumbing   Category = "plumbing"
	CategoryElectrical Category = "electrical"
	CategoryPaint      Category = "paint"
)

// Item represents a catalog product. This is the central domain object.
// All business rules about what makes a valid Item live here.
type Item struct {
	ID          string    `json:"id"`
	SKU         string    `json:"sku"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    Category  `json:"category"`
	Price       float64   `json:"price"`
	InStock     bool      `json:"in_stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate enforces business rules on an Item.
// Business logic belongs in the domain — not in handlers or adapters.
func (i *Item) Validate() error {
	if strings.TrimSpace(i.ID) == "" {
		return ErrInvalidID
	}
	if strings.TrimSpace(i.Name) == "" {
		return errors.New("item name must not be empty")
	}
	if i.Price < 0 {
		return errors.New("item price must not be negative")
	}
	return nil
}

// ListFilter holds query parameters for filtering catalog items.
// Domain defines what filters make sense — adapters translate to SQL/Redis keys.
type ListFilter struct {
	Category Category
	InStock  *bool // nil means "no filter"
	Limit    int
	Offset   int
}

// --- Port interfaces (defined in domain to avoid import cycles) ---
// These are duplicated in internal/ports/repository.go for documentation purposes.
// In a larger codebase, the domain would import a shared contracts package.

type itemStore interface {
	GetItem(ctx context.Context, id string) (*Item, error)
	ListItems(ctx context.Context, filter ListFilter) ([]*Item, error)
	SaveItem(ctx context.Context, item *Item) error
	DeleteItem(ctx context.Context, id string) error
}

type itemCache interface {
	Get(ctx context.Context, key string) (*Item, error)
	Set(ctx context.Context, key string, item *Item, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// --- Domain Service ---

// CatalogService contains the core use-case logic.
// It depends only on the port interfaces — never on adapters directly.
// This is the "dependency inversion" core of hexagonal architecture.
type CatalogService struct {
	store itemStore
	cache itemCache
}

// NewCatalogService wires the service with its dependencies (ports).
// Called from main.go after constructing the adapters.
func NewCatalogService(store itemStore, cache itemCache) *CatalogService {
	return &CatalogService{store: store, cache: cache}
}

// GetItem implements the cache-aside pattern:
// 1. Check cache → 2. On miss, fetch from store → 3. Populate cache
//
// Interview talking point:
// "Cache-aside keeps the domain in control of caching strategy.
//  We never let the infrastructure layer make caching decisions."
func (s *CatalogService) GetItem(ctx context.Context, id string) (*Item, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidID
	}

	// 1. Cache check
	if cached, err := s.cache.Get(ctx, id); err == nil && cached != nil {
		return cached, nil // cache HIT — return immediately
	}

	// 2. Cache miss — go to authoritative store
	item, err := s.store.GetItem(ctx, id)
	if err != nil {
		return nil, err
	}

	// 3. Populate cache for next request
	// Fire-and-forget: don't fail the user request if cache write fails.
	_ = s.cache.Set(ctx, id, item, 5*time.Minute)

	return item, nil
}

// ListItems returns filtered catalog items.
// List endpoints aren't cached here — cache individual items on GET by ID.
func (s *CatalogService) ListItems(ctx context.Context, filter ListFilter) ([]*Item, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20 // sensible default
	}
	return s.store.ListItems(ctx, filter)
}

// SaveItem validates, persists, and busts the cache for the updated item.
func (s *CatalogService) SaveItem(ctx context.Context, item *Item) error {
	if err := item.Validate(); err != nil {
		return err
	}
	item.UpdatedAt = time.Now()
	if err := s.store.SaveItem(ctx, item); err != nil {
		return err
	}
	// Invalidate stale cache entry immediately after write
	_ = s.cache.Delete(ctx, item.ID)
	return nil
}
