package main

import (
	"encoding/json"
	"net/http"
	"strings"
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


// CUSTOM: handler for GET /items — you write this
func getItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json") // PACKAGE: net/http
	w.WriteHeader(200)                                  // PACKAGE: net/http
	json.NewEncoder(w).Encode(catalog)                  // PACKAGE: encoding/json
}

// CUSTOM: handler for GET /items/{id} — you write this
func getItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/items/") // Params PACKAGE: strings

	for _, item := range catalog {
		if item.ID == id {
			w.Header().Set("Content-Type", "application/json") // PACKAGE: net/http
			w.WriteHeader(200)                                  // PACKAGE: net/http
			json.NewEncoder(w).Encode(item)                     // PACKAGE: encoding/json
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")                               // PACKAGE: net/http
	w.WriteHeader(404)                                                                // PACKAGE: net/http
	json.NewEncoder(w).Encode(map[string]any{"error": "item not found", "code": 404}) // PACKAGE: encoding/json
}

func main() {
	mux := http.NewServeMux()              // PACKAGE: net/http — creates the router
	mux.HandleFunc("/items", getItems)     // PACKAGE: net/http — wires path → your handler
	mux.HandleFunc("/items/", getItem)     // PACKAGE: net/http — trailing slash catches /items/{id}
	http.ListenAndServe(":8080", mux)      // PACKAGE: net/http — starts the server
}
