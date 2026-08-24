# Chrona Evaluation Guide

The evaluation image contains the complete Chrona source tree and the Go 1.26.5
toolchain. It is intended for isolated source editing, compilation, and testing.

## Standard Commands

Run these commands from the project root or from the evaluation image:

```bash
go build ./...
go test ./...
```

`chronad` requires PostgreSQL plus `CHRONA_DATABASE_URL`, `CHRONA_API_KEY`, and
`CHRONA_WORKER_TOKEN`. Start the full local service with:

```bash
docker compose up --build
curl --fail -H 'Authorization: Bearer development-key' http://127.0.0.1:8080/health/ready
```

Stop the local service with `docker compose down`.

## Evaluation Image

Build each supported architecture:

```bash
./build_benzhi_docker.sh chrona-eval-amd64 linux/amd64
./build_benzhi_docker.sh chrona-eval-arm64 linux/arm64
```

Validate the retained toolchain and offline project build:

```bash
docker run --rm --network none --platform linux/amd64 chrona-eval-amd64:latest go version
docker run --rm --network none --platform linux/amd64 chrona-eval-amd64:latest go build ./...
docker run --rm --network none --platform linux/arm64 chrona-eval-arm64:latest go version
docker run --rm --network none --platform linux/arm64 chrona-eval-arm64:latest go build ./...
```

Use `docker run -it chrona-eval-amd64:latest` for an interactive shell.
