package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// HandleListPets returns all pets as JSON.
func HandleListPets(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(store.List())
	}
}

// HandleGetPet returns a single pet by ID.
func HandleGetPet(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		pet, ok := store.Get(id)
		if !ok {
			http.Error(w, "pet not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(pet)
	}
}
