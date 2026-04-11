# Issue #4 — Add POST /pets endpoint with JSON validation

**GitHub:** vpovarna/forge-pet-api#4  
**Label:** none

## Context

The API has no way to create pets at runtime (the store is seeded only in `main.go`). This adds `POST /pets` to accept a JSON body, validate required fields, persist the pet, and return the created resource with its assigned ID.

---

## Phase 1 — Handler

**File:** `handler.go`  
**Depends on:** nothing (reuses existing `store.Add`)

Add `HandleCreatePet`:

```go
func HandleCreatePet(store *Store) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var input struct {
            Name    string `json:"name"`
            Species string `json:"species"`
        }
        if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
            http.Error(w, "invalid JSON", http.StatusBadRequest)
            return
        }
        if input.Name == "" || input.Species == "" {
            http.Error(w, "name and species are required", http.StatusBadRequest)
            return
        }
        pet := store.Add(Pet{Name: input.Name, Species: input.Species})
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(pet)
    }
}
```

Reuses: `store.Add` (`store.go:28`), `Pet` struct (`store.go:6`)

---

## Phase 2 — Route registration

**File:** `main.go`  
**Depends on:** Phase 1

```go
mux.HandleFunc("POST /pets", HandleCreatePet(store))
```

---

## Phase 3 — Tests

**File:** `handler_test.go`  
**Depends on:** Phase 1

Table-driven `TestHandleCreatePet`:

| case            | body                              | want |
|-----------------|-----------------------------------|------|
| valid pet       | `{"name":"Rex","species":"Dog"}`  | 201  |
| missing name    | `{"name":"","species":"Dog"}`     | 400  |
| missing species | `{"name":"Rex","species":""}`     | 400  |
| malformed JSON  | `{bad json}`                      | 400  |

For the 201 case also assert: `ID > 0`, `Name == "Rex"`, `Species == "Dog"`.

---

## Verification

```bash
go test ./...
go vet ./...
```
