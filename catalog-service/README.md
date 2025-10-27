Catalog Service (Go)

Simple file-backed catalog (stores `books.json` in the working dir).

Endpoints:
- POST /api/books
- GET /api/books
- GET /api/books/:id
- PUT /api/books/:id
- DELETE /api/books/:id
- GET /health

Run locally:

1. go build ./cmd
2. ./catalog

Tests:

go test ./...

Docker:

docker build -t catalog-service:local .
