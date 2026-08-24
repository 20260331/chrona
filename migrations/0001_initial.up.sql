CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    checksum TEXT NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO tenants (id, slug) VALUES ('00000000-0000-0000-0000-000000000001', 'default')
ON CONFLICT (slug) DO NOTHING;

CREATE TABLE IF NOT EXISTS tasks (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL DEFAULT true,
    version BIGINT NOT NULL DEFAULT 1,
    kind TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    required_capabilities TEXT[] NOT NULL DEFAULT '{}',
    concurrency_policy TEXT NOT NULL DEFAULT 'allow',
    timeout_seconds INTEGER NOT NULL DEFAULT 300,
    labels JSONB NOT NULL DEFAULT '{}'::jsonb,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, name),
    CHECK (kind IN ('http', 'command')),
    CHECK (concurrency_policy IN ('allow', 'forbid', 'replace')),
    CHECK (timeout_seconds BETWEEN 1 AND 86400)
);

CREATE TABLE IF NOT EXISTS task_schedules (
    task_id UUID PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    expression TEXT,
    at_time TIMESTAMPTZ,
    timezone TEXT NOT NULL DEFAULT 'UTC',
    next_run_at TIMESTAMPTZ,
    misfire_policy TEXT NOT NULL DEFAULT 'run_once',
    max_catch_up_runs INTEGER NOT NULL DEFAULT 10,
    CHECK (kind IN ('cron', 'once')),
    CHECK ((kind = 'cron' AND expression IS NOT NULL) OR (kind = 'once' AND at_time IS NOT NULL)),
    CHECK (misfire_policy IN ('skip', 'run_once', 'catch_up'))
);

CREATE TABLE IF NOT EXISTS task_retry_policies (
    task_id UUID PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
    max_attempts INTEGER NOT NULL DEFAULT 3,
    initial_backoff_seconds INTEGER NOT NULL DEFAULT 10,
    max_backoff_seconds INTEGER NOT NULL DEFAULT 3600,
    multiplier DOUBLE PRECISION NOT NULL DEFAULT 2,
    jitter_ratio DOUBLE PRECISION NOT NULL DEFAULT 0.2,
    CHECK (max_attempts BETWEEN 1 AND 20),
    CHECK (initial_backoff_seconds BETWEEN 1 AND 3600),
    CHECK (max_backoff_seconds BETWEEN initial_backoff_seconds AND 86400),
    CHECK (multiplier BETWEEN 1 AND 10),
    CHECK (jitter_ratio BETWEEN 0 AND 1)
);

CREATE TABLE IF NOT EXISTS task_versions (
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    version BIGINT NOT NULL,
    definition JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (task_id, version)
);

CREATE TABLE IF NOT EXISTS workers (
    id TEXT PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    status TEXT NOT NULL DEFAULT 'active',
    capabilities TEXT[] NOT NULL DEFAULT '{}',
    max_concurrency INTEGER NOT NULL DEFAULT 1,
    last_heartbeat_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    drain_started_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (status IN ('active', 'draining', 'offline'))
);

CREATE TABLE IF NOT EXISTS runs (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    task_id UUID NOT NULL REFERENCES tasks(id),
    task_version BIGINT NOT NULL,
    nominal_time TIMESTAMPTZ,
    trigger_type TEXT NOT NULL DEFAULT 'schedule',
    status TEXT NOT NULL DEFAULT 'pending',
    reason TEXT NOT NULL DEFAULT '',
    attempt_count INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL,
    available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    worker_id TEXT,
    result JSONB NOT NULL DEFAULT '{}'::jsonb,
    cancellation_requested_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (status IN ('pending', 'leased', 'running', 'retry_wait', 'cancelling', 'succeeded', 'failed', 'cancelled', 'dead_lettered'))
);
CREATE UNIQUE INDEX IF NOT EXISTS runs_scheduled_occurrence ON runs(task_id, nominal_time) WHERE nominal_time IS NOT NULL;
CREATE INDEX IF NOT EXISTS runs_claimable_idx ON runs(tenant_id, status, available_at);
CREATE INDEX IF NOT EXISTS runs_task_history_idx ON runs(task_id, created_at DESC);

CREATE TABLE IF NOT EXISTS attempts (
    id UUID PRIMARY KEY,
    run_id UUID NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    sequence INTEGER NOT NULL,
    worker_id TEXT NOT NULL REFERENCES workers(id),
    status TEXT NOT NULL DEFAULT 'leased',
    lease_until TIMESTAMPTZ NOT NULL,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    classification TEXT,
    detail TEXT NOT NULL DEFAULT '',
    result JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (run_id, sequence),
    CHECK (status IN ('leased', 'running', 'succeeded', 'failed', 'cancelled', 'lost'))
);
CREATE INDEX IF NOT EXISTS attempts_expiry_idx ON attempts(status, lease_until);

CREATE TABLE IF NOT EXISTS run_events (
    id UUID PRIMARY KEY,
    run_id UUID NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    sequence INTEGER NOT NULL,
    type TEXT NOT NULL,
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (run_id, sequence)
);
CREATE INDEX IF NOT EXISTS run_events_order_idx ON run_events(run_id, sequence);

CREATE TABLE IF NOT EXISTS run_logs (
    id UUID PRIMARY KEY,
    run_id UUID NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    attempt_id UUID NOT NULL REFERENCES attempts(id) ON DELETE CASCADE,
    sequence INTEGER NOT NULL,
    stream TEXT NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (attempt_id, sequence)
);

CREATE TABLE IF NOT EXISTS scheduler_shards (
    shard INTEGER PRIMARY KEY,
    owner_id TEXT,
    lease_until TIMESTAMPTZ,
    generation BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO scheduler_shards(shard) SELECT generate_series(0, 31) ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS idempotency_keys (
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    key TEXT NOT NULL,
    method TEXT NOT NULL,
    target TEXT NOT NULL,
    request_hash TEXT NOT NULL,
    status_code INTEGER,
    response_body JSONB,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, key)
);
CREATE INDEX IF NOT EXISTS idempotency_expiry_idx ON idempotency_keys(expires_at);

CREATE TABLE IF NOT EXISTS audit_events (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    actor TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id TEXT NOT NULL,
    request_id TEXT NOT NULL,
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
