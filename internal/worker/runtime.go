package worker

import (
	"sync"
	"time"
)

// RuntimeState is a concurrency-safe snapshot used by future local status
// endpoints and by the worker's own log statements.
type RuntimeState struct {
	mu            sync.RWMutex
	workerID      string
	startedAt     time.Time
	lastHeartbeat time.Time
	lastClaim     time.Time
	draining      bool
	inflight      map[string]time.Time
	completed     uint64
	failed        uint64
}

type RuntimeSnapshot struct {
	WorkerID      string        `json:"worker_id"`
	StartedAt     time.Time     `json:"started_at"`
	LastHeartbeat time.Time     `json:"last_heartbeat_at"`
	LastClaim     time.Time     `json:"last_claim_at"`
	Draining      bool          `json:"draining"`
	Inflight      int           `json:"inflight"`
	Completed     uint64        `json:"completed"`
	Failed        uint64        `json:"failed"`
	Uptime        time.Duration `json:"uptime"`
}

func NewRuntimeState(workerID string) *RuntimeState {
	return &RuntimeState{workerID: workerID, startedAt: time.Now().UTC(), inflight: map[string]time.Time{}}
}

func (s *RuntimeState) SetDraining(value bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.draining = value
}

func (s *RuntimeState) Heartbeat(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastHeartbeat = now.UTC()
}

func (s *RuntimeState) Claimed(attemptID string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastClaim = now.UTC()
	s.inflight[attemptID] = now.UTC()
}

func (s *RuntimeState) Completed(attemptID string, success bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.inflight, attemptID)
	if success {
		s.completed++
	} else {
		s.failed++
	}
}

func (s *RuntimeState) InflightAge(attemptID string, now time.Time) (time.Duration, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	started, ok := s.inflight[attemptID]
	if !ok {
		return 0, false
	}
	return now.Sub(started), true
}

func (s *RuntimeState) Snapshot(now time.Time) RuntimeSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return RuntimeSnapshot{WorkerID: s.workerID, StartedAt: s.startedAt, LastHeartbeat: s.lastHeartbeat, LastClaim: s.lastClaim, Draining: s.draining, Inflight: len(s.inflight), Completed: s.completed, Failed: s.failed, Uptime: now.Sub(s.startedAt)}
}
