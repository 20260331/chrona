CREATE INDEX IF NOT EXISTS task_schedule_due_idx ON task_schedules(next_run_at) WHERE next_run_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS workers_liveness_idx ON workers(tenant_id, status, last_heartbeat_at);
CREATE INDEX IF NOT EXISTS audit_events_tenant_idx ON audit_events(tenant_id, created_at DESC);
