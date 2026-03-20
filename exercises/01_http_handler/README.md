# Exercise 01 — HTTP Handler

**Time limit:** 15 minutes (practice under time pressure)

---

## The Challenge

You're given a list of hardcoded catalog items. Build a working HTTP server with two endpoints:

1. `GET /items` — return all items as a JSON array
2. `GET /items/{id}` — return a single item by ID, or `404` if not found

---

## Requirements

- Use only `net/http` and `encoding/json` (standard library)
- Return `Content-Type: application/json` on all responses
- Return a proper JSON error body on 404: `{"error": "item not found", "code": 404}`
- The server must listen on port `8080`

## Starter Code

```go
package main

import (
    "encoding/json"
    "net/http"
)

type Item struct {
    ID    string  `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price"`
}

var catalog = []Item{
    {ID: "item-001", Name: "Cordless Drill 20V", Price: 129.99},
    {ID: "item-002", Name: "2x4x8 Stud", Price: 4.28},
    {ID: "item-003", Name: "PVC Pipe 1/2in", Price: 8.47},
}

func main() {
    mux := http.NewServeMux()

    // TODO: register GET /items handler
    // TODO: register GET /items/{id} handler

    http.ListenAndServe(":8080", mux)
}
```

## Test Your Solution

```bash
# Start the server
go run main.go

# In another terminal:
curl http://localhost:8080/items
curl http://localhost:8080/items/item-001
curl http://localhost:8080/items/item-999   # should return 404
```

## What They're Looking For

- Do you use `strings.TrimPrefix(r.URL.Path, "/items/")` to extract the ID safely on any Go version?
- Do you set Content-Type before WriteHeader?
- Do you handle the 404 case explicitly?
- Is your JSON output clean (no trailing whitespace, proper field names)?

---

## Solution

See `solution/main.go`
