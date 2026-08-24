package handlers

import "context"

// contextDone reports whether the execution context has been cancelled or its
// deadline exceeded. When this is true, a handler that observes a failure
// should classify the result as a timeout rather than as a retryable or
// permanent failure, so the run's retry policy takes the correct branch.
func contextDone(ctx context.Context) bool { return ctx.Err() != nil }
