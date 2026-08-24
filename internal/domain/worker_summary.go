package domain

import (
	"sort"
	"time"
)

type WorkerSummary struct {
	Total, Active, Draining, Offline int            `json:"-"`
	Capabilities                     map[string]int `json:"capabilities"`
	OldestHeartbeat                  time.Time      `json:"oldest_heartbeat"`
}

func SummarizeWorkers(workers []Worker) WorkerSummary {
	out := WorkerSummary{Total: len(workers), Capabilities: map[string]int{}}
	for _, worker := range workers {
		switch worker.Status {
		case "active":
			out.Active++
		case "draining":
			out.Draining++
		default:
			out.Offline++
		}
		if out.OldestHeartbeat.IsZero() || worker.LastHeartbeatAt.Before(out.OldestHeartbeat) {
			out.OldestHeartbeat = worker.LastHeartbeatAt
		}
		for _, capability := range worker.Capabilities {
			out.Capabilities[capability]++
		}
	}
	return out
}
func SortWorkersByHeartbeat(workers []Worker) {
	sort.SliceStable(workers, func(i, j int) bool { return workers[i].LastHeartbeatAt.After(workers[j].LastHeartbeatAt) })
}
func WorkerStale(worker Worker, now time.Time, threshold time.Duration) bool {
	return worker.LastHeartbeatAt.Before(now.Add(-threshold))
}
func WorkerCanClaim(worker Worker) bool {
	return worker.Status == "active" && worker.MaxConcurrency > 0
}
func WorkerLoad(worker Worker, claims int) float64 {
	if worker.MaxConcurrency <= 0 {
		return 1
	}
	return float64(claims) / float64(worker.MaxConcurrency)
}
