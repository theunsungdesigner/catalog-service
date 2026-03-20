# Senior Go Interview — Cheat Sheet
### Home Depot · Req172688 · Friday 12pm Eastern · 60 min

---

## Your One-Line Identity

> "I'm a backend-focused engineer with 6+ years at Home Depot. I built Go services on GKE and Cloud Run — the DORA Metrics Platform served the entire engineering org. I've worked deeply with hexagonal architecture, Redis caching, and the transactional outbox pattern in production."

---

## Architecture One-Liners (memorize these)

**Hexagonal Architecture:**
> "Ports are interfaces the domain declares it needs. Adapters are the implementations. Domain logic never imports infrastructure. You swap adapters — Redis → Memcached, Firestore → AlloyDB — without touching domain code."

**Transactional Outbox:**
> "Write the domain event to an outbox table in the same DB transaction as your data. A separate worker reads and publishes. Guarantees no state where data is saved but the event wasn't sent. Gives you retry and DLQ behavior for free."

**Cache-Aside:**
> "Check cache first. On miss, read from store, write to cache with TTL, return item. On writes, bust the cache entry. Never cache in the write path — let reads warm it."

**Redis vs BigQuery split:**
> "BigQuery handles analytical workloads — aggregations, trends, historical queries. Redis handles low-latency interactive reads — sub-millisecond responses for pre-computed values. We separated ingestion from presentation."

---

## Go Patterns — Quick Reference

### HTTP Handler (net/http, works any Go version)
```go
func (h *Handler) GetItem(w http.ResponseWriter, r *http.Request) {
    id := strings.TrimPrefix(r.URL.Path, "/items/")  // works on any Go version
    item, err := h.svc.GetItem(r.Context(), id)
    if err != nil {
        if errors.Is(err, domain.ErrItemNotFound) {
            writeError(w, 404, "not found")
            return
        }
        writeError(w, 500, "internal error")
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(200)
    json.NewEncoder(w).Encode(item)
}
```

> **Note:** `r.PathValue("id")` is cleaner but requires Go 1.22+. If the environment is unknown, use `strings.TrimPrefix(r.URL.Path, "/items/")` — safe on any version.

### Redis Cache-Aside
```go
// GET — distinguish miss (nil,nil) from error (nil,err)
val, err := rdb.Get(ctx, "catalog:item:"+id).Result()
if errors.Is(err, redis.Nil) {
    return nil, nil  // miss — not an error!
}

// SET with TTL
data, _ := json.Marshal(item)
rdb.Set(ctx, "catalog:item:"+id, data, 5*time.Minute)

// DELETE (invalidate after write)
rdb.Unlink(ctx, "catalog:item:"+id)  // async DEL — prefer for large values
```

### Domain Service (cache-aside pattern)
```go
func (s *CatalogService) GetItem(ctx context.Context, id string) (*Item, error) {
    if cached, _ := s.cache.Get(ctx, id); cached != nil {
        return cached, nil  // HIT
    }
    item, err := s.store.GetItem(ctx, id)
    if err != nil {
        return nil, err
    }
    _ = s.cache.Set(ctx, id, item, 5*time.Minute)  // non-blocking write
    return item, nil
}
```

### Port Interface (what domain declares)
```go
type ItemStore interface {
    GetItem(ctx context.Context, id string) (*Item, error)
    ListItems(ctx context.Context, filter ListFilter) ([]*Item, error)
    SaveItem(ctx context.Context, item *Item) error
}

type ItemCache interface {
    Get(ctx context.Context, key string) (*Item, error)
    Set(ctx context.Context, key string, item *Item, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
}
```

### Error Wrapping
```go
// Define sentinel errors in domain package
var ErrItemNotFound = errors.New("catalog item not found")

// Wrap with context
return nil, fmt.Errorf("GetItem %s: %w", id, ErrItemNotFound)

// Check anywhere in the call stack
if errors.Is(err, domain.ErrItemNotFound) { ... }
```

### Graceful Shutdown (what GKE/Cloud Run expects)
```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
<-quit
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()
srv.Shutdown(ctx)
```

---

## GCP Architecture Q&A

| Question | Your Answer |
|---|---|
| How would you deploy this? | Cloud Run for stateless HTTP — auto-scales to zero, no cluster mgmt. GKE + Helm if we need a service mesh or more control. |
| Where would catalog data live? | Firestore for document-style items — flexible schema, auto-scaling. AlloyDB if we need relational queries. BigQuery for analytics on top. |
| How do you handle cache invalidation at scale? | TTL baseline + explicit Delete on writes. For propagation across instances: Pub/Sub event on item update triggers cache bust. Same outbox pattern from DORA — write event in same transaction as data change. |
| How do you secure the service? | Secret Manager for Redis creds + API keys. IAM service accounts with least-privilege for Cloud Run. No secrets in env vars or source. |
| How do you make it observable? | Structured JSON logs → Cloud Logging. Metrics via Cloud Monitoring. Distributed tracing via Cloud Trace. `/healthz` endpoint for liveness probes. |
| How do you test this? | Unit tests with mock adapters (NoOpCache + in-memory store) — fast, no infra. Integration tests with real Redis + Firestore (test containers or GCP emulator). E2E via Ginkgo suites (same as DORA). |

---

## STAR Stories — Quick Recall

### Taking Ownership — DORA Alerting
**S:** Pipeline failures were silently failing — nobody knew
**T:** Gap I identified myself, wasn't assigned to me
**A:** Built alerting pipeline on BigQuery without being asked
**R:** Engineering leads could respond proactively to failures

### Learning Quickly — Payments Go + Karate
**S:** Joined Go microservices team — neither Go microservices nor Karate used in prod before
**T:** Ramp fast, contribute meaningfully
**A:** Learned fast, wrote integration tests in Karate, delivered working Go services
**R:** Strong enough to earn FTE conversion

### Technical Debt vs Delivery — Voice of Associate
**S:** Known API inefficiency before launch window
**T:** Ship vs. fix debate under deadline
**A:** Deliberate call to ship, documented the debt with a follow-up ticket
**R:** Launched on time, refactored after — both concerns addressed

### Senior Behavior — Hexagonal Migration
**S:** Team was feeling microservice sprawl pain — tight infra coupling made testing hard
**T:** Improve testability and reduce coupling
**A:** Championed hexagonal architecture, defined port interfaces, led migration
**R:** Domain logic became independently testable — migrated Cloud Run → GKE without rewriting business logic

---

## Why You're Re-Applying (have this ready)

> "I was laid off in a broad restructuring — not performance-related. My DORA platform served the entire engineering org, and I left with strong relationships across the company. The Go role is a direct continuation of that work, and frankly, I know the systems, the culture, and the codebase patterns better than any external candidate would."

---

## Day-Of Checklist

- [ ] `go version` — confirm 1.21+
- [ ] `go mod init catalog-service` ready
- [ ] `go get github.com/redis/go-redis/v9` downloaded
- [ ] React project scaffolded (Vite: `npm create vite@latest`)
- [ ] VS Code + Go extension open
- [ ] `pkg.go.dev` tab open
- [ ] Camera + audio tested
- [ ] Join 10 minutes early
- [ ] Laptop plugged in, quiet space
