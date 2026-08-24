package worker

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/service"
	"time"
)

func (a Agent) execute(parent context.Context, claim repository.Claim) {
	if err := a.Client.Start(parent, claim.Attempt.ID); err != nil {
		a.Log.Error("start attempt", "attempt", claim.Attempt.ID, "error", err)
		return
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(claim.Task.TimeoutSeconds)*time.Second)
	defer cancel()
	done := make(chan struct{})
	go a.renew(ctx, claim.Attempt.ID, done, cancel)
	// The handler runs under the deadline-bearing attempt context so that a
	// task timeout cancels any in-flight outbound work (e.g. a slow HTTP
	// request) instead of letting it complete and be reported as success.
	out := a.Handlers.Execute(ctx, claim)
	if out.Detail != "" {
		_ = a.Client.Logs(parent, claim.Attempt.ID, []repository.LogLine{{Sequence: 1, Stream: "system", Message: out.Detail}})
	}
	close(done)
	var next *time.Time
	if out.Classification == "retryable_failure" || out.Classification == "timeout" {
		at := service.NextAttemptAt(claim.Task.Retry, claim.Attempt.Sequence, time.Now().UTC())
		next = &at
	}
	completed := Outcome{Classification: out.Classification, Detail: out.Detail, Result: out.Result}
	if err := a.Client.Complete(parent, claim.Attempt.ID, completed, next); err != nil {
		a.Log.Error("complete attempt", "attempt", claim.Attempt.ID, "error", err)
	}
}
