// Package cache contains adapters for item caching.
// The Redis adapter implements ports.ItemCache using go-redis/v9.
//
// Interview talking point:
// "Redis gave us sub-millisecond reads for hot items. We used TTL-based invalidation
//  as the baseline, plus explicit Delete() calls on writes to bust stale entries immediately.
//  On Voice of Associate, this reduced repeated BigQuery scans and cut UI latency significantly."
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"

	"catalog-service/internal/domain"
)

const defaultTTL = 5 * time.Minute

// RedisCache implements ports.ItemCache backed by Redis.
// It serializes domain.Item to/from JSON — Redis only stores strings/bytes.
type RedisCache struct {
	client *redis.Client
}

// NewRedisCache creates a RedisCache from the provided go-redis client.
// Keeping the client as a parameter (vs. creating it here) makes this testable
// and allows sharing a client across adapters.
func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

// NewRedisClient is a convenience constructor for typical Redis connection config.
// In production, addr and password would come from Secret Manager — never hardcoded.
func NewRedisClient(addr, password string, db int) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
}

// cacheKey creates a namespaced Redis key.
// Namespacing prevents collisions if multiple services share one Redis cluster.
// Pattern: "catalog:item:<id>"
func cacheKey(id string) string {
	return "catalog:item:" + id
}

// Get retrieves an item from Redis.
// Returns nil, nil on cache miss (redis.Nil) — the caller treats nil as a miss, not an error.
// Returns nil, err on connection/deserialization errors — caller should log but continue.
//
// Interview talking point:
// "We distinguish between cache miss (nil, nil) and cache error (nil, err).
//  A miss means go to the store. An error means Redis is unhealthy — we still go to the store
//  but we log the error for alerting. We never fail the user request just because cache is down."
func (c *RedisCache) Get(ctx context.Context, key string) (*domain.Item, error) {
	val, err := c.client.Get(ctx, cacheKey(key)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil // cache miss — not an error
	}
	if err != nil {
		return nil, err // Redis connection or command error
	}

	var item domain.Item
	if err := json.Unmarshal([]byte(val), &item); err != nil {
		// Corrupted cache entry — treat as miss, don't fail
		return nil, nil
	}
	return &item, nil
}

// Set stores an item in Redis with a TTL.
// Uses JSON serialization — simple, debuggable, and language-agnostic.
// (Could use msgpack for better performance if needed at scale.)
func (c *RedisCache) Set(ctx context.Context, key string, item *domain.Item, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = defaultTTL
	}
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, cacheKey(key), data, ttl).Err()
}

// Delete removes a cache entry explicitly.
// Called after writes to prevent stale reads.
// Note: UNLINK is async (non-blocking) — prefer it over DEL for large values.
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	return c.client.Unlink(ctx, cacheKey(key)).Err()
}

// --- No-Op Cache (for testing / graceful degradation) ---

// NoOpCache implements ports.ItemCache but does nothing.
// Use in unit tests to isolate domain logic from Redis.
// Use in staging environments where Redis isn't available.
//
// Interview talking point:
// "We had a NoOpCache adapter so unit tests of domain logic never touched Redis.
//  Swapping adapters is the whole point of the ports pattern."
type NoOpCache struct{}

func (n *NoOpCache) Get(_ context.Context, _ string) (*domain.Item, error) {
	return nil, nil // always miss
}

func (n *NoOpCache) Set(_ context.Context, _ string, _ *domain.Item, _ time.Duration) error {
	return nil // silently succeed
}

func (n *NoOpCache) Delete(_ context.Context, _ string) error {
	return nil // silently succeed
}
