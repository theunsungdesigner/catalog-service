# Exercise 03 — Full Hexagonal Service

**Time limit:** 25 minutes (this is the real interview challenge)

---

## The Challenge

Refactor the flat main.go from Exercise 02 into a proper **hexagonal (ports & adapters)** architecture.

Your goal is to produce the structure below — without looking at the main `catalog-service` source.

```
my-solution/
├── go.mod
├── main.go
└── internal/
    ├── domain/
    │   └── item.go          # Item struct, Validate(), domain errors
    ├── ports/
    │   └── ports.go         # ItemStore and ItemCache interfaces
    ├── adapters/
    │   ├── store/
    │   │   └── memory.go    # in-memory implementation of ItemStore
    │   └── cache/
    │       └── redis.go     # Redis implementation of ItemCache + NoOpCache
    └── handlers/
        └── catalog.go       # HTTP handlers — calls domain service only
```

---

## Rules

1. `domain/item.go` must import ZERO infrastructure packages
2. `ports/ports.go` defines interfaces — no implementation
3. Adapters implement ports — they never know about each other
4. Handlers call only the domain service — not adapters directly
5. `main.go` is the only place that wires everything together

---

## Grading Criteria (what the interviewer watches for)

| Criteria | Signal |
|---|---|
| Domain has no infra imports | You understand the core rule |
| Ports are interfaces, not structs | You know Go interface design |
| Cache miss returns nil, nil (not error) | You understand the pattern |
| Graceful Redis fallback | You think about production failure modes |
| Errors wrapped with `errors.Is` | You know idiomatic Go error handling |
| Context threaded through all calls | You know Go concurrency conventions |
| Proper HTTP status codes | You know REST conventions |
| `Content-Type: application/json` set | You sweat the details |

---

## Stretch Goals (if you finish early)

1. Add `DELETE /v1/items/{id}` that deletes from store and busts cache
2. Add a `GET /healthz` endpoint that pings Redis and returns its status
3. Add request logging middleware that logs method, path, duration, and status code
4. Write a table-driven unit test for the domain `GetItem` with a mock cache + store

---

## Solution

See the main `catalog-service` source in `../../` — that IS the solution.
The domain, ports, adapters, and handlers there are the canonical answer.

Work through it from memory first. Then diff your solution against the reference implementation.
