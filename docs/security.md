# Security

Chrona separates public API credentials from Worker control credentials. Use independently generated high-entropy values for `CHRONA_API_KEY` and `CHRONA_WORKER_TOKEN`, pass them through a deployment secret store, and rotate them by deploying all clients with the replacement value.

Task payloads may cause side effects. HTTP requests include run and attempt identities plus a stable `Idempotency-Key`; downstream services must deduplicate this value because Chrona has at-least-once delivery. The command handler is disabled unless explicitly enabled. Enable it only for workers isolated to a restricted work root and operating-system identity.

Redact secrets from task payloads, handler output, and logs. Do not expose `/internal/v1`, `/metrics`, or PostgreSQL directly to the internet. The bundled minimal PostgreSQL driver is intentionally scoped to Chrona's trusted Compose connection; use a standard full PostgreSQL driver if deployment requires TLS, SCRAM, or external database authentication.
