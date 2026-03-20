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

type apiError struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func listItems(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, catalog)
}

func getItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id") // Go 1.22+ path parameter extraction
	for _, item := range catalog {
		if item.ID == id {
			writeJSON(w, http.StatusOK, item)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, apiError{Error: "item not found", Code: 404})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", listItems)
	mux.HandleFunc("GET /items/{id}", getItem)

	http.ListenAndServe(":8080", mux)
}
