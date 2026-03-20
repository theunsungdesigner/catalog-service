# Exercise 02 — Redis Cache-Aside Pattern

**Time limit:** 20 minutes

---

## The Challenge

Extend the HTTP handler from Exercise 01 to add a Redis caching layer using the **cache-aside** pattern.

When a client requests `GET /items/{id}`:
1. Check Redis for the item
2. On **cache hit** — return from Redis (fast path)
3. On **cache miss** — fetch from the in-memory store, write to Redis with a 5-minute TTL, return the item

---

## Requirements

- Use `github.com/redis/go-redis/v9`
- Implement `Get(ctx, key)` and `Set(ctx, key, item, ttl)` functions
- `redis.Nil` is a cache miss — NOT an error. Handle it correctly.
- If Redis is unavailable, fall back gracefully to the in-memory store (don't return 500)
- JSON-serialize items for Redis storage

## Starter Code

```go
package main

import (
    "context"
    "encoding/json"
    "errors"
    "net/http"
    "time"

    "github.com/redis/go-redis/v9"
)

type Item struct {
    ID    string  `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price"`
}

var store = map[string]Item{
    "item-001": {ID: "item-001", Name: "Cordless Drill 20V", Price: 129.99},
    "item-002": {ID: "item-002", Name: "2x4x8 Stud", Price: 4.28},
}

func main() {
    rdb := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })

    mux := http.NewServeMux()
    mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
        id := r.PathValue("id")
        ctx := r.Context()

        // TODO: implement cache-aside
        // 1. Try Redis GET
        // 2. On miss, fetch from store map
        // 3. SET in Redis with 5min TTL
        // 4. Return item as JSON

        _ = rdb // suppress unused warning while you implement
        _ = ctx
        _ = id
        http.Error(w, "not implemented", http.StatusNotImplemented)
    })

    http.ListenAndServe(":8080", mux)
}
```

## Key API to Know

```go
// Cache GET — redis.Nil means miss, not error
val, err := rdb.Get(ctx, "catalog:item:"+id).Result()
if errors.Is(err, redis.Nil) {
    // cache miss — go to store
}

// Cache SET with TTL
rdb.Set(ctx, "catalog:item:"+id, jsonBytes, 5*time.Minute)
```

## Test Your Solution

```bash
# Start Redis (Docker)
docker run -d -p 6379:6379 redis:alpine

# Run the server
go run main.go

# Test cache behavior
curl http://localhost:8080/items/item-001   # miss → store → cache
curl http://localhost:8080/items/item-001   # hit → Redis

# Inspect Redis directly
redis-cli GET "catalog:item:item-001"
redis-cli TTL "catalog:item:item-001"
```

## What They're Looking For

- Do you distinguish `redis.Nil` (miss) from other errors (connection failure)?
- Do you JSON-marshal before SET and unmarshal after GET?
- Do you namespace keys (`catalog:item:<id>` not just `<id>`)?
- Do you handle Redis being down gracefully?

---

## Solution

See `solution/main.go`
