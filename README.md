# catalog-service — Interview Prep Learning Environment

> **Home Depot · Senior Software Engineer — Golang (Req172688)**
> Interview: Friday 12pm Eastern · 60 minutes

---

## What's In Here

```
catalog-service/
├── README.md                          ← you are here
├── go.mod
├── main.go                            ← composition root — wires everything
├── internal/
│   ├── domain/catalog.go              ← Item struct, business logic, NO infra imports
│   ├── ports/repository.go            ← interfaces (ports) the domain requires
│   ├── adapters/
│   │   ├── cache/redis.go             ← Redis adapter + NoOpCache for testing
│   │   └── store/memory.go            ← in-memory store (seeded with HD products)
│   └── handlers/catalog.go            ← HTTP handlers — thin, no business logic
├── exercises/
│   ├── 01_http_handler/               ← Build: GET /items and GET /items/{id}
│   ├── 02_redis_cache/                ← Build: cache-aside with go-redis/v9
│   └── 03_full_service/               ← Build: full hexagonal service from scratch
└── docs/
    ├── CHEAT_SHEET.md                 ← Go patterns, GCP Q&A, STAR stories, day-of checklist
    └── MOCK_INTERVIEW.md              ← 20+ questions with ideal answers
```

---

## Quick Start

```bash
# Run the service (no Redis needed — uses NoOpCache by default)
cd /Users/jonathonwilson/go/src/catalog-service
go run main.go

# Test the endpoints
curl http://localhost:8080/healthz
curl http://localhost:8080/v1/items
curl http://localhost:8080/v1/items/item-001
curl http://localhost:8080/v1/items/item-999   # 404

# Enable Redis caching
USE_REDIS=true REDIS_ADDR=localhost:6379 go run main.go
```

---

## Recommended Prep Schedule

### Day 1 — Understand the Architecture
1. Read `internal/domain/catalog.go` — internalize what "no infra imports" means
2. Read `internal/ports/repository.go` — understand ports as contracts
3. Read `internal/adapters/cache/redis.go` — study the `redis.Nil` distinction
4. Run the service, hit the endpoints

### Day 2 — Exercises (under time pressure)
1. Do **Exercise 01** from scratch without looking at the solution (15 min)
2. Do **Exercise 02** from scratch (20 min)
3. Start **Exercise 03** — attempt to rebuild the full hexagonal service from memory (25 min)
4. Diff your solution against the reference implementation

### Day 3 (interview eve) — Q&A Drills
1. Quiz yourself on `docs/MOCK_INTERVIEW.md` — say answers out loud
2. Run through `docs/CHEAT_SHEET.md` one-liners — have them instant
3. Complete the Day-Of Checklist at the bottom of the cheat sheet

---

## The Core Mental Model

```
HTTP Request
    │
    ▼
[Handler]          ← translates HTTP ↔ domain types. No business logic.
    │
    ▼
[CatalogService]   ← ALL business logic lives here. No infra imports.
    │         │
    ▼         ▼
[ItemStore] [ItemCache]   ← ports (interfaces). Domain declares what it needs.
    │              │
    ▼              ▼
[MemoryStore] [RedisCache]  ← adapters. Infrastructure implements the ports.
```

**The rule**: arrows only point inward. Infrastructure depends on domain. Domain depends on nothing.

---

## Key Facts for Friday

| Topic | Answer |
|---|---|
| Go version required | 1.21+ |
| Module name | `catalog-service` |
| Required package | `github.com/redis/go-redis/v9` |
| Redis miss signal | `errors.Is(err, redis.Nil)` |
| Path params (safe, any version) | `strings.TrimPrefix(r.URL.Path, "/items/")` |
| Structured logger | `log/slog` (stdlib, Go 1.21+) |
| Graceful shutdown signal | `SIGTERM` (what GKE sends) |
| Cache key pattern | `catalog:item:<id>` |
| Default TTL | 5 minutes |
| Cache on write? | NO — bust cache on write, let reads warm it |
