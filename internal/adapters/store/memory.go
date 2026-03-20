// Package store contains adapters for item persistence.
// This is an in-memory adapter — useful for local dev and unit tests
// without needing a live database.
//
// In production, you'd swap this for a Firestore or AlloyDB adapter
// that implements the same ports.ItemStore interface.
package store

import (
	"context"
	"sync"
	"time"

	"catalog-service/internal/domain"
)

// MemoryStore is an in-memory implementation of ports.ItemStore.
// Thread-safe via RWMutex — safe for concurrent HTTP handlers.
//
// Swap this for FirestoreStore or AlloyDBStore in production by
// implementing the same ItemStore interface — zero domain changes needed.
type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]*domain.Item
}

// NewMemoryStore creates a seeded in-memory store for development and testing.
func NewMemoryStore() *MemoryStore {
	s := &MemoryStore{
		items: make(map[string]*domain.Item),
	}
	s.seed()
	return s
}

// seed populates the store with realistic Home Depot catalog data.
func (s *MemoryStore) seed() {
	now := time.Now()
	seedItems := []*domain.Item{
		{
			ID:          "item-001",
			SKU:         "HDX-DRL-200",
			Name:        "20V MAX Cordless Drill",
			Description: "Compact 20V drill with 2-speed settings, LED light, and 1/2-inch keyless chuck.",
			Category:    domain.CategoryTools,
			Price:       129.99,
			InStock:     true,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "item-002",
			SKU:         "HDX-LMB-2X4",
			Name:        "2x4x8 Whitewood Stud",
			Description: "Common dimensional lumber for framing, furring, and general construction.",
			Category:    domain.CategoryLumber,
			Price:       4.28,
			InStock:     true,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "item-003",
			SKU:         "HDX-PPE-001",
			Name:        "1/2 in. PVC Schedule 40 Pipe",
			Description: "10 ft. schedule 40 PVC pipe for cold water supply lines.",
			Category:    domain.CategoryPlumbing,
			Price:       8.47,
			InStock:     false,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "item-004",
			SKU:         "HDX-ELC-BRK",
			Name:        "15-Amp Single-Pole Circuit Breaker",
			Description: "Square D Homeline 15A plug-on circuit breaker.",
			Category:    domain.CategoryElectrical,
			Price:       7.98,
			InStock:     true,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "item-005",
			SKU:         "HDX-PNT-WHT",
			Name:        "BEHR Premium Interior Eggshell Paint",
			Description: "1 gallon ultra pure white interior eggshell enamel.",
			Category:    domain.CategoryPaint,
			Price:       44.98,
			InStock:     true,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}
	for _, item := range seedItems {
		s.items[item.ID] = item
	}
}

// GetItem retrieves an item by ID. O(1) lookup.
func (s *MemoryStore) GetItem(_ context.Context, id string) (*domain.Item, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.items[id]
	if !ok {
		return nil, domain.ErrItemNotFound
	}
	// Return a copy to prevent external mutation of internal state
	copy := *item
	return &copy, nil
}

// ListItems returns items matching the filter. Supports category and in-stock filtering.
func (s *MemoryStore) ListItems(_ context.Context, filter domain.ListFilter) ([]*domain.Item, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []*domain.Item
	for _, item := range s.items {
		if filter.Category != "" && item.Category != filter.Category {
			continue
		}
		if filter.InStock != nil && item.InStock != *filter.InStock {
			continue
		}
		copy := *item
		results = append(results, &copy)
	}

	// Apply pagination
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := filter.Offset
	if offset >= len(results) {
		return []*domain.Item{}, nil
	}
	end := offset + limit
	if end > len(results) {
		end = len(results)
	}
	return results[offset:end], nil
}

// SaveItem creates or updates an item (upsert).
func (s *MemoryStore) SaveItem(_ context.Context, item *domain.Item) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	copy := *item
	s.items[item.ID] = &copy
	return nil
}

// DeleteItem removes an item. Returns ErrItemNotFound if it doesn't exist.
func (s *MemoryStore) DeleteItem(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		return domain.ErrItemNotFound
	}
	delete(s.items, id)
	return nil
}
