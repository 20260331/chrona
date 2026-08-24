package domain

import (
	"sort"
	"time"
)

type RunSummary struct {
	Total           int        `json:"total"`
	Pending         int        `json:"pending"`
	Running         int        `json:"running"`
	Succeeded       int        `json:"succeeded"`
	Failed          int        `json:"failed"`
	Cancelled       int        `json:"cancelled"`
	DeadLettered    int        `json:"dead_lettered"`
	OldestPendingAt *time.Time `json:"oldest_pending_at,omitempty"`
}

func SummarizeRuns(runs []Run) RunSummary {
	summary := RunSummary{Total: len(runs)}
	for _, run := range runs {
		switch run.Status {
		case RunPending, RunRetryWait:
			summary.Pending++
			if summary.OldestPendingAt == nil || run.AvailableAt.Before(*summary.OldestPendingAt) {
				value := run.AvailableAt
				summary.OldestPendingAt = &value
			}
		case RunLeased, RunRunning, RunCancelling:
			summary.Running++
		case RunSucceeded:
			summary.Succeeded++
		case RunFailed:
			summary.Failed++
		case RunCancelled:
			summary.Cancelled++
		case RunDeadLettered:
			summary.DeadLettered++
		}
	}
	return summary
}
func SortRunsByAvailable(runs []Run) {
	sort.SliceStable(runs, func(i, j int) bool { return runs[i].AvailableAt.Before(runs[j].AvailableAt) })
}
func ActiveRuns(runs []Run) []Run {
	out := make([]Run, 0, len(runs))
	for _, run := range runs {
		if !run.Terminal() {
			out = append(out, run)
		}
	}
	return out
}
func TerminalRuns(runs []Run) []Run {
	out := make([]Run, 0, len(runs))
	for _, run := range runs {
		if run.Terminal() {
			out = append(out, run)
		}
	}
	return out
}
func RunAge(run Run, now time.Time) time.Duration { return now.Sub(run.CreatedAt) }
func RunLatency(run Run) time.Duration {
	if run.StartedAt == nil {
		return 0
	}
	return run.StartedAt.Sub(run.CreatedAt)
}
func RunDuration(run Run) time.Duration {
	if run.StartedAt == nil || run.FinishedAt == nil {
		return 0
	}
	return run.FinishedAt.Sub(*run.StartedAt)
}
