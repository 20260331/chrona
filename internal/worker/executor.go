package worker

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/service"
	"sync"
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
	leaseResult := make(chan leaseResult, 1)
	go a.renew(ctx, claim.Attempt.ID, done, cancel, leaseResult)
	out := a.Handlers.Execute(ctx, claim)
	// The lease renewer must stop touching the attempt as soon as the handler
	// returns; closing `done` also prevents it from racing the final report
	// and calling cancel() on a lease-loss path during shutdown.
	close(done)
	// Distinguish the two cancellation causes. A lost lease means the attempt
	// is already terminal server-side and recovery will mark it lost; the
	// final report is skipped to preserve lease-loss handling. A stop signal
	// (parent context cancelled while the lease is still valid) means the
	// attempt is still "running" server-side, so the worker must report the
	// final outcome — otherwise the attempt stays running until the lease
	// expires and the run is needlessly re-dispatched.
	lost := false
	select {
	case r := <-leaseResult:
		lost = r.leaseLost
	default:
	}
	if lost {
		return
	}
	if out.Detail != "" {
		_ = a.Client.Logs(ctx, claim.Attempt.ID, []repository.LogLine{{Sequence: 1, Stream: "system", Message: out.Detail}})
	}
	var next *time.Time
	if out.Classification == "retryable_failure" || out.Classification == "timeout" {
		at := service.NextAttemptAt(claim.Task.Retry, claim.Attempt.Sequence, time.Now().UTC())
		next = &at
	}
	completed := Outcome{Classification: out.Classification, Detail: out.Detail, Result: out.Result}
	// The final report is guarded so an already-reported attempt is never
	// completed twice, and it uses a context decoupled from the execution
	// context so a cancellation never causes it to be dropped.
	var reportOnce sync.Once
	var reportErr error
	reportOnce.Do(func() {
		reportErr = a.Client.Complete(ctx, claim.Attempt.ID, completed, next)
	})
	if reportErr != nil {
		a.Log.Error("complete attempt", "attempt", claim.Attempt.ID, "error", reportErr)
	}
}
