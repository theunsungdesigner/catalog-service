// +build ignore

package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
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

func getItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(catalog)
}

func getItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/items/")
	for _, item := range catalog {
		if item.ID == id {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(200)
			json.NewEncoder(w).Encode(item)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(404)
	json.NewEncoder(w).Encode(map[string]any{"error": "item not found", "code": 404})
}

func main() {
	// GOROUTINE: launch a background worker — runs concurrently with the server
	go func() {
		for {
			log.Println("worker: still alive")
			time.Sleep(5 * time.Second)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/items", getItems)
	mux.HandleFunc("/items/", getItem)
	http.ListenAndServe(":8080", mux) // blocks here — keeps main alive, goroutine keeps running
}
