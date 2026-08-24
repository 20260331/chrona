# Chrona

Chrona is a PostgreSQL-backed distributed task scheduler. `chronad` owns the HTTP API, scheduling leases, recovery, and retention; `chrona-worker` claims and executes durable runs; `chronactl` is the API client for operators.

## Start with Docker

```bash
cd chrona
docker compose up --build
```

The operations console and API are available at `http://localhost:8080`. On first visit, enter the development API key `development-key` in the connection dialog. The Compose worker is already registered with `network:http` capability.

The console provides an operational overview, task creation/enablement/manual triggering, run events and logs, Worker draining, and an audit view. It is served by `chronad`, so it does not need a separate frontend container.

```bash
curl -H 'Authorization: Bearer development-key' http://localhost:8080/health/ready
./chronactl --api-key development-key task create examples/http-task.json
./chronactl --api-key development-key task trigger TASK_ID
./chronactl --api-key development-key run list
```

See [docs/operations.md](docs/operations.md) for configuration and recovery behavior, [docs/api.md](docs/api.md) for endpoints, and [docs/development.md](docs/development.md) for the validation procedure.
