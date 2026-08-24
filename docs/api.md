# API

All public endpoints use `Authorization: Bearer API_KEY` and JSON bodies. The public root is `/api/v1`; worker control routes live under `/internal/v1` and require `X-Chrona-Worker-Token`.

| Endpoint | Purpose |
| --- | --- |
| `GET, POST /api/v1/tasks` | List or create definitions. `POST` supports `Idempotency-Key`. |
| `GET, PATCH, DELETE /api/v1/tasks/{id}` | Read, update with `If-Match`, or disable/delete a task. |
| `POST /api/v1/tasks/{id}:enable` | Enable future scheduling. |
| `POST /api/v1/tasks/{id}:disable` | Disable future scheduling. |
| `POST /api/v1/tasks/{id}:trigger` | Create a manual run. |
| `GET /api/v1/runs` | Filtered run history. |
| `GET /api/v1/runs/{id}` | Current run state. |
| `GET /api/v1/runs/{id}/events` | Ordered transition history. |
| `GET /api/v1/runs/{id}/logs` | Worker logs. |
| `POST /api/v1/runs/{id}:cancel` | Cancel a pending run or request cooperative cancellation. |
| `POST /api/v1/runs/{id}:retry` | Create a new run from a terminal run. |
| `GET /api/v1/workers` | Worker status and capabilities. |
| `POST /api/v1/workers/{id}:drain` | Stop new claims. |

Errors use `{ "error": { "code", "message", "request_id" } }`. List responses use `{ "items": [], "next_cursor": "" }`; the cursor is optional and opaque.

The worker API registers a worker, heartbeats it, claims runs, starts/renews/completes attempts, and uploads bounded log batches. It is an internal trust boundary and must never be exposed to public networks.
