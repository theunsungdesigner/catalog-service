// Package ports defines the interfaces (ports) that the domain requires from the outside world.
//
// Hexagonal Architecture terminology:
//   - PORT = an interface that the domain declares it needs
//   - ADAPTER = a concrete implementation of a port (Redis, Postgres, in-memory, etc.)
//
// The domain NEVER imports adapters. Adapters import and implement ports.
// This is Dependency Inversion — high-level modules (domain) don't depend on low-level (infra).
//
// Interview talking point:
// "Ports are contracts. They say WHAT the domain needs, not HOW it's implemented.
//  Swapping Redis for Memcached means writing a new adapter — the domain never changes."
package ports

import (
	"context"
	"time"

	"catalog-service/internal/domain"
)

// ItemStore is the PRIMARY port for persistent item storage.
// The domain calls this to read/write items. It doesn't care if it's Firestore, AlloyDB, or memory.
//
// Interview talking point:
// "On DORA, we had an AlloyDB adapter and an in-memory adapter for tests.
//  The domain service didn't change at all between environments."
type ItemStore interface {
	// GetItem returns a single item by ID. Returns domain.ErrItemNotFound if missing.
	GetItem(ctx context.Context, id string) (*domain.Item, error)

	// ListItems returns items matching the given filter criteria.
	ListItems(ctx context.Context, filter domain.ListFilter) ([]*domain.Item, error)

	// SaveItem creates or updates an item (upsert semantics).
	SaveItem(ctx context.Context, item *domain.Item) error

	// DeleteItem removes an item by ID.
	DeleteItem(ctx context.Context, id string) error
}

// ItemCache is the SECONDARY port for caching.
// The domain calls this to reduce load on ItemStore. Redis is the primary adapter,
// but a no-op adapter is used in tests (or when cache is unavailable).
//
// Interview talking point:
// "We used a no-op cache adapter in unit tests so domain logic tests never touch Redis.
//  Integration tests swap in a real Redis adapter. Same domain code — different adapters."
type ItemCache interface {
	// Get retrieves an item from cache. Returns nil, nil on cache miss (not an error).
	Get(ctx context.Context, key string) (*domain.Item, error)

	// Set stores an item in cache with the given TTL.
	Set(ctx context.Context, key string, item *domain.Item, ttl time.Duration) error

	// Delete removes a cache entry. Called after writes to prevent stale reads.
	Delete(ctx context.Context, key string) error
}

// EventPublisher is an optional SECONDARY port for async event publishing.
// Used when we want to notify downstream services (e.g., search index, recommendations)
// that a catalog item has changed — without coupling them directly.
//
// Interview talking point:
// "On DORA we used the transactional outbox pattern — we wrote the event to an outbox table
//  in the same DB transaction as the item write. A separate worker published to Pub/Sub.
//  That way we never had a state where data was saved but the event wasn't sent."
type EventPublisher interface {
	// PublishItemUpdated publishes a domain event when an item is created or updated.
	PublishItemUpdated(ctx context.Context, item *domain.Item) error

	// PublishItemDeleted publishes a domain event when an item is removed.
	PublishItemDeleted(ctx context.Context, id string) error
}
