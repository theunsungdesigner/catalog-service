# Mock Interview Q&A
### Home Depot · Senior Software Engineer — Golang · Req172688

Use this as a self-quiz. Cover the answer column, read the question, say your answer out loud, then uncover.

---

## Section 1 — Go Language

**Q: What's the difference between a goroutine and a thread?**

Goroutines are multiplexed onto OS threads by the Go runtime. They start at ~2KB of stack (vs ~1MB for OS threads) and the runtime dynamically grows the stack as needed. You can have millions of goroutines; OS threads are expensive. The Go scheduler uses M:N threading — M goroutines on N OS threads — with work-stealing for load balancing.

---

**Q: How does Go handle errors? Why doesn't it have exceptions?**

Go treats errors as values — `error` is just an interface with an `Error() string` method. Functions return `(value, error)` tuples. This makes error handling explicit at the call site — you can't accidentally ignore an error (well, you can with `_`, but it's visible). No hidden control flow. `errors.Is` and `errors.As` let you check error types/values through wrapping chains.

---

**Q: What is `context.Context` and why is it threaded through all function calls?**

`context.Context` carries deadlines, cancellation signals, and request-scoped values across goroutines and API boundaries. If a client disconnects or a timeout fires, the context is cancelled — and any downstream operations checking `ctx.Done()` can exit cleanly. Threading it as the first parameter to every function is a Go convention that enables cancellation propagation without global state. It's especially important in HTTP services — `r.Context()` is cancelled when the client disconnects.

---

**Q: Explain Go interfaces. How are they different from interfaces in Java?**

Go interfaces are satisfied implicitly — no `implements` keyword. If your type has the methods the interface requires, it satisfies it. This enables duck typing with static type safety. You can define an interface for a type you don't own (like `redis.Client`). In Java, you have to declare `implements X` at the class definition. Go's approach is better for decoupling and testing — you can retrofit interfaces onto third-party types.

---

**Q: What's the difference between `errors.Is` and `errors.As`?**

`errors.Is(err, target)` checks if any error in the chain equals the target value — useful for sentinel errors like `domain.ErrItemNotFound`. `errors.As(err, &target)` checks if any error in the chain can be assigned to a specific type and extracts it — useful when you need to inspect the error's fields (e.g., a `*pgconn.PgError` with a `.Code`).

---

**Q: When would you use a `sync.RWMutex` vs a `sync.Mutex`?**

`RWMutex` allows multiple concurrent readers OR one exclusive writer. Use it when reads heavily outnumber writes (like the in-memory store in catalog-service — many GET requests, few writes). `Mutex` is simpler — one goroutine at a time, read or write. If you're not sure, start with `Mutex` and profile before optimizing to `RWMutex`.

---

**Q: What is a goroutine leak and how do you prevent it?**

A goroutine leak happens when a goroutine is started but never terminates — usually because it's blocked on a channel receive or a context that never cancels. Preventing it: always pass a context to goroutines that do I/O, close channels when done writing, and use `errgroup` or `WaitGroup` to ensure goroutines are tracked and reaped. In production, `runtime.NumGoroutine()` as a metric helps detect leaks.

---

## Section 2 — Architecture

**Q: Walk me through hexagonal architecture. Why did you adopt it on DORA?**

Hexagonal architecture (ports & adapters) puts domain logic at the center. The domain declares what it needs via interfaces (ports) — like `ItemStore` and `ItemCache`. Adapters are the implementations — Redis, Firestore, in-memory. The domain never imports adapters; adapters implement port interfaces.

On DORA, we adopted it because microservice sprawl had created tight coupling to infrastructure. Testing required live databases and Redis. Once we moved to hexagonal, domain logic tests used in-memory adapters — fast and isolated. When we migrated from Cloud Run to GKE, we wrote new deployment adapters; domain logic was untouched.

One-liner: *"Ports are contracts. Swap Redis for Memcached — write a new adapter, change nothing in the domain."*

---

**Q: Explain the transactional outbox pattern. When would you use it?**

When you need to write data to a database AND publish an event, doing them separately creates a race — what if the DB write succeeds but the event publish fails? You get inconsistent state.

The outbox pattern: write both the domain record AND an outbox event record in the same DB transaction. A separate worker polls the outbox table, publishes events to Pub/Sub (or Kafka), marks them as sent. Now the data write and event publish are atomic from the DB's perspective.

I used this on DORA when persisting deployment records to AlloyDB and forwarding events to Code Climate. Gives you retry, DLQ behavior, and auditability. Use it whenever "exactly-once delivery" semantics matter.

---

**Q: How does cache invalidation work in your service? What are the failure modes?**

Two strategies: TTL-based expiry (baseline) and explicit deletion on writes.

TTL expiry means stale data is guaranteed to clear within 5 minutes. Explicit delete after a write gives immediate consistency. The failure modes: (1) delete succeeds but next read re-caches stale data before the write commits — use a short TTL to limit blast radius. (2) delete fails — TTL will eventually clean it up. (3) thundering herd — many requests miss simultaneously after cache bust — mitigate with a short random TTL jitter or probabilistic early expiration.

At scale, you'd add a Pub/Sub event on item update that triggers cache invalidation across all instances. Same outbox pattern — event in same transaction as data write.

---

**Q: How would you design this catalog service to handle 10,000 requests/second?**

Starting point: Cloud Run auto-scales horizontally — easy first move. Redis cluster with read replicas handles the cache layer. Firestore scales automatically for reads; if write throughput is the bottleneck, shard by category or use AlloyDB with connection pooling.

For hot items (think a sale on a specific SKU): pre-warm the cache on catalog updates, add a CDN layer (Cloud CDN) for items that rarely change. For the write path: async updates via Pub/Sub — update the catalog write service, publish an event, downstream services update their read replicas.

Observability is critical at scale — you need per-item cache hit rate, p99 latency, error rates per endpoint. Without those, you're flying blind.

---

**Q: What's the difference between Cloud Run and GKE? When do you use each?**

Cloud Run is managed serverless containers. You push a container, it scales to zero when idle, auto-scales on traffic. No cluster to manage. Perfect for stateless HTTP services — exactly what catalog-service is. Lower operational overhead.

GKE is managed Kubernetes. More control — you manage pods, node pools, networking. Necessary for stateful workloads, services needing custom admission webhooks, GPU workloads, or when you need fine-grained traffic management with a service mesh (Istio). On DORA we migrated from Cloud Run to GKE because we needed tighter control over pod scheduling and needed to co-locate metric collectors with services.

Default: Cloud Run. Upgrade to GKE when you have a specific need it can't meet.

---

## Section 3 — System Design (open-ended)

**Q: Design a caching strategy for a product catalog that has 10 million SKUs, where 20% of items get 80% of traffic.**

This is the classic Pareto / hot-key problem.

Layer 1 — In-process cache (Go `sync.Map` or LRU): for the top 1000 hottest items, sub-microsecond. Evict on TTL or explicit signal.

Layer 2 — Redis: 5-minute TTL for all items. Namespace by `catalog:item:<id>`. Use Redis cluster with read replicas — don't put all load on one node.

Layer 3 — CDN (Cloud CDN): for catalog data that changes infrequently (images, base descriptions), cache at the edge. Cache-control headers drive this.

Layer 4 — Firestore/AlloyDB: authoritative source, only hit on miss through all layers.

Invalidation: Pub/Sub event on catalog update → subscribers call `Redis.Unlink(key)` → next read re-warms from Firestore.

For the hot 20%: pre-warm on deploy, monitor hit rate per key, alert if hit rate drops (could indicate a change in traffic pattern or a cache invalidation bug).

---

**Q: You get a page at 2am — p99 latency on `GET /items/{id}` spiked from 20ms to 2s. Walk me through your debugging.**

1. Check Cloud Monitoring — is it all items or specific IDs? Specific IDs → hot key problem or cache miss spike. All items → systemic.

2. Check cache hit rate — did Redis hit rate drop? If yes → cache eviction (memory pressure?) or cache invalidation bug.

3. Check Redis latency — is Redis itself slow? `redis-cli --latency` or Cloud Monitoring Redis metrics.

4. Check Firestore read latency — if cache hit rate is fine but Firestore is slow → Firestore contention, hotspot, or quota.

5. Check Cloud Run instance count — did we scale up? Startup latency on new instances could explain a spike.

6. Check recent deploys — did anything go out in the last hour?

On DORA I built proactive alerting on BigQuery precisely to avoid being reactive. You need pre-built dashboards for cache hit rate, store latency, and error rate before the 2am page.

---

## Section 4 — Behavioral

**Q: Tell me about a time you took ownership of something outside your scope.**

DORA Platform — Proactive Alerting. Pipeline failures were silently failing — build pipelines died and nobody knew. It wasn't in my ticket. I identified the gap, built an alerting pipeline on top of BigQuery data, and presented it to the team. Engineering leads could then respond proactively instead of hearing about failures from other teams. That's the kind of thing a senior engineer does — sees a problem and fixes it without waiting to be asked.

---

**Q: Tell me about a time you had to balance technical debt against a deadline.**

Voice of Associate survey platform. We had a known API inefficiency — redundant calls to the Qualtrics API that we'd planned to batch. Survey launch was fixed to an employee feedback cycle with an immovable date. The fix would take a week we didn't have. I made the deliberate call to ship, documented the debt with a clear ticket and the expected performance impact, and added Redis caching as a short-term mitigation. We launched on time, and I came back and did the proper fix the following sprint. Both concerns got addressed — just not simultaneously.

---

**Q: How do you mentor junior engineers?**

I focus on teaching mental models over solutions. If someone asks "how do I fix this Redis bug," I'll walk through WHY we distinguish `redis.Nil` from other errors, not just give them the code. I also do a lot of design reviews — catching structural problems (like tight coupling or missing error handling) before they hit code review. On the hexagonal architecture migration, I ran whiteboard sessions with the team on ports vs adapters before we wrote a single line. Understanding the why makes the pattern stick.

---

**Q: Why do you want to come back to Home Depot after being laid off?**

The work on DORA was genuinely impactful — serving the entire engineering org, driving decisions about deployment frequency and change failure rate. I know the systems, the culture, the tech stack, and I have strong relationships across teams. Starting fresh somewhere else means rebuilding all of that context from zero. The Go senior role is a direct continuation of what I was already doing at a senior level. I left under circumstances that had nothing to do with performance or fit — and I'd rather come back and do the work than spend a year rebuilding context somewhere new.

---

## Section 5 — Questions TO ASK (saves you, signals seniority)

1. *"What's the current biggest pain point on the team — the thing that wakes engineers up at 2am?"*
2. *"How does the team handle architectural decisions — RFC process, ADRs, or more informal?"*
3. *"What does the on-call rotation look like and how mature is the alerting stack?"*
4. *"What's the expected first 30/60/90 day ramp for this role?"*
5. *"What does a senior engineer here do differently than a mid-level engineer — what's the expectation gap?"*
