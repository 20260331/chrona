# Development

Chrona requires Go 1.26 or later. PostgreSQL is required for service execution; the included Compose file supplies PostgreSQL 16.

```bash
go build ./...
go vet ./...
docker compose config
docker compose up --build
```

The project intentionally has no `*_test.go` files for this requested delivery. Verify source volume and file count with:

```bash
find . -name '*.go' ! -name '*_test.go' -print0 | xargs -0 wc -l
find . -name '*.go' ! -name '*_test.go' | wc -l
```

All Go files must be formatted with `gofmt -w $(find . -name '*.go' -type f)`. The migration runner reads numbered `migrations/*.up.sql` files, takes a database advisory lock, verifies migration checksums, and is run by `chronad migrate` or automatically before `chronad serve` starts.
