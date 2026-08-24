# Operations

## Configuration

Configuration is read from `CHRONA_*` environment variables. The main service requires `CHRONA_DATABASE_URL`, `CHRONA_API_KEY`, and `CHRONA_WORKER_TOKEN`; workers require `CHRONA_SERVER_URL`, `CHRONA_WORKER_TOKEN`, and a stable `CHRONA_WORKER_ID`.

Run migrations separately during controlled deployments with `chronad migrate`. `chronad serve` also checks and applies unapplied migrations before it opens the listener. `/health/live` reports process liveness and `/health/ready` reports database reachability. `/metrics` exposes the in-process Prometheus text endpoint.

## Operations console

`chronad` serves the browser console from `/`. It uses the same-origin `/api/v1` API and asks the operator to supply an API key before loading operational data. The current UI covers dashboard status, task creation and controls, run inspection with events/logs, Worker draining, and audit browsing. Deploy it behind TLS because browser storage retains the API key for the current operator profile.

## Scaling

Run multiple `chronad` replicas against one database. They acquire 20-second leases on fixed scheduler shards and only materialize due schedules from held shards. A unique `(task_id, nominal_time)` index remains the duplicate occurrence guard during failover. Run as many workers as capacity requires; a worker claims only work compatible with its advertised capabilities.

## Failure recovery

Worker claims use 30-second leases renewed every 10 seconds. Recovery marks expired attempts lost; runs become pending when attempts remain or dead-lettered when exhausted. Successful external work can still be delivered again when a process dies before completion reporting, so HTTP receivers should honor Chrona's `Idempotency-Key` header.

To drain a worker, use `chronactl worker drain WORKER_ID`; it stops new claims while current handlers finish. Use `chronactl run requeue RUN_ID` to create a new logical run from a failed/dead-lettered execution.

## Backups and retention

Back up PostgreSQL normally, including `tasks`, `task_versions`, `runs`, `attempts`, and `run_events`. Restore to an isolated database before pointing production Chrona replicas at it. Retention code prunes logs, events, finished runs, and offline workers according to configured durations; retain enough events for the audit obligations of the deployment.
