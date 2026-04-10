package main

import "sync"

// Pet represents a pet in the store.
type Pet struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Species string `json:"species"`
}

// Store is a thread-safe in-memory pet store.
type Store struct {
	mu    sync.RWMutex
	pets  map[int]Pet
	nextID int
}

// NewStore creates an empty store.
func NewStore() *Store {
	return &Store{
		pets:   make(map[int]Pet),
		nextID: 1,
	}
}

// Add inserts a pet and assigns it an ID.
func (s *Store) Add(p Pet) Pet {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = s.nextID
	s.nextID++
	s.pets[p.ID] = p
	return p
}

// Get returns a pet by ID, or false if not found.
func (s *Store) Get(id int) (Pet, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pets[id]
	return p, ok
}

// List returns all pets.
func (s *Store) List() []Pet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Pet, 0, len(s.pets))
	for _, p := range s.pets {
		out = append(out, p)
	}
	return out
}
