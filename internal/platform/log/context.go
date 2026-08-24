package log

import (
	"context"
	"log/slog"
)

type contextKey struct{}

func With(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, contextKey{}, logger)
}
func From(ctx context.Context, fallback *slog.Logger) *slog.Logger {
	if logger, ok := ctx.Value(contextKey{}).(*slog.Logger); ok {
		return logger
	}
	return fallback
}
func Request(logger *slog.Logger, id, method, path string) *slog.Logger {
	return logger.With("request_id", id, "method", method, "path", path)
}
func Execution(logger *slog.Logger, task, run, attempt, worker string) *slog.Logger {
	return logger.With("task_id", task, "run_id", run, "attempt_id", attempt, "worker_id", worker)
}
