package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

type Item struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// In-memory store simulates a database
var store = map[string]Item{
	"item-001": {ID: "item-001", Name: "Cordless Drill 20V", Price: 129.99},
	"item-002": {ID: "item-002", Name: "2x4x8 Stud", Price: 4.28},
}

func cacheKey(id string) string {
	return "catalog:item:" + id // always namespace your keys
}

// cacheGet retrieves an item from Redis.
// Returns nil, nil on miss — distinguishing miss from error is critical.
func cacheGet(ctx context.Context, rdb *redis.Client, id string) (*Item, error) {
	val, err := rdb.Get(ctx, cacheKey(id)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil // miss — not an error
	}
	if err != nil {
		return nil, err // real error — caller should log and fall through
	}
	var item Item
	if err := json.Unmarshal([]byte(val), &item); err != nil {
		return nil, nil // corrupt cache entry — treat as miss
	}
	return &item, nil
}

// cacheSet stores an item in Redis with a TTL.
func cacheSet(ctx context.Context, rdb *redis.Client, item *Item, ttl time.Duration) error {
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return rdb.Set(ctx, cacheKey(item.ID), data, ttl).Err()
}

func main() {
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	mux := http.NewServeMux()

	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		ctx := r.Context()

		// 1. Try cache first
		if cached, err := cacheGet(ctx, rdb, id); err != nil {
			log.Printf("cache error (falling through to store): %v", err)
		} else if cached != nil {
			log.Printf("cache HIT: %s", id)
			writeJSON(w, http.StatusOK, cached)
			return
		}

		// 2. Cache miss — fetch from store
		log.Printf("cache MISS: %s", id)
		item, ok := store[id]
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found", "code": 404})
			return
		}

		// 3. Populate cache (don't fail on cache write error)
		if err := cacheSet(ctx, rdb, &item, 5*time.Minute); err != nil {
			log.Printf("cache set error (non-fatal): %v", err)
		}

		writeJSON(w, http.StatusOK, item)
	})

	log.Println("listening on :8080")
	http.ListenAndServe(":8080", mux)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
