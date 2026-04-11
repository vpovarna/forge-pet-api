# Issue #2 — Add DELETE /pets/{id} endpoint (forge:approved)

**GitHub:** vpovarna/forge-pet-api#2  
**Label:** `forge:approved`

## Context

Same scope as Issue #1. The `forge:approved` label marks this as the canonical approved version for forge implementation. If Issue #1 has already been merged, this issue should be closed as a duplicate.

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
