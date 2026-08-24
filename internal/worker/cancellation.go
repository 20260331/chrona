package worker

import "context"

func cancelled(ctx context.Context) bool { return ctx.Err() != nil }
