package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testStore() *Store {
	s := NewStore()
	s.Add(Pet{Name: "Buddy", Species: "Dog"})
	s.Add(Pet{Name: "Whiskers", Species: "Cat"})
	return s
}

func TestHandleListPets(t *testing.T) {
	store := testStore()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /pets", HandleListPets(store))

	req := httptest.NewRequest("GET", "/pets", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var pets []Pet
	if err := json.NewDecoder(rec.Body).Decode(&pets); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(pets) != 2 {
		t.Fatalf("len = %d, want 2", len(pets))
	}
}

func TestHandleGetPet(t *testing.T) {
	store := testStore()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /pets/{id}", HandleGetPet(store))

	tests := []struct {
		name   string
		path   string
		status int
	}{
		{"found", "/pets/1", http.StatusOK},
		{"not found", "/pets/999", http.StatusNotFound},
		{"invalid id", "/pets/abc", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}
