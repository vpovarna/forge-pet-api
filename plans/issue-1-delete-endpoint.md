# Issue #1 — Add DELETE /pets/{id} endpoint

**GitHub:** vpovarna/forge-pet-api#1  
**Label:** none

## Context

The API currently supports `GET /pets` and `GET /pets/{id}`. This adds the ability to remove a pet by ID from the in-memory store. Returns 204 on success, 404 if the pet does not exist.

---

## Phase 1 — Store layer

**File:** `store.go`  
**Depends on:** nothing

Add a `Delete` method to `Store`:

```go
// Delete removes a pet by ID. Returns true if found and deleted, false otherwise.
func (s *Store) Delete(id int) bool {
    s.mu.Lock()
    defer s.mu.Unlock()
    if _, ok := s.pets[id]; !ok {
        return false
    }
    delete(s.pets, id)
    return true
}
```

---

## Phase 2 — Handler

**File:** `handler.go`  
**Depends on:** Phase 1

Add `HandleDeletePet`:

```go
func HandleDeletePet(store *Store) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idStr := r.PathValue("id")
        id, err := strconv.Atoi(idStr)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }
        if !store.Delete(id) {
            http.Error(w, "pet not found", http.StatusNotFound)
            return
        }
        w.WriteHeader(http.StatusNoContent)
    }
}
```

---

## Phase 3 — Route registration

**File:** `main.go`  
**Depends on:** Phase 2

```go
mux.HandleFunc("DELETE /pets/{id}", HandleDeletePet(store))
```

---

## Phase 4 — Tests

**File:** `handler_test.go`  
**Depends on:** Phase 2

Table-driven `TestHandleDeletePet`:

| case             | path      | want |
|------------------|-----------|------|
| existing pet     | /pets/1   | 204  |
| non-existent pet | /pets/999 | 404  |
| invalid id       | /pets/abc | 400  |

---

## Verification

```bash
go test ./...
go vet ./...
```
