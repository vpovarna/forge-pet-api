# Pet API

A minimal Go REST API for managing pets.

## Development Commands

```bash
# Build
go build ./...

# Run tests
go test ./...
go test -v ./...

# Lint / vet
go vet ./...
gofmt -l .
gofmt -w .
```

## Conventions

- Standard library only — no external dependencies
- Table-driven tests for all handlers
- `net/http` for routing (no frameworks)
- JSON request/response bodies
- In-memory store (no database)
