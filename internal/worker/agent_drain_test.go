package worker

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrona/chrona/internal/worker/handlers"
)

func TestAgentStopsClaimingWhenHeartbeatRequestsDrain(t *testing.T) {
	t.Helper()
	drainSeen := make(chan struct{})
	var claims atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/internal/v1/workers:register":
			writeJSON(w, map[string]any{})
		case "/internal/v1/workers/worker-1:heartbeat":
			select {
			case <-drainSeen:
			default:
				close(drainSeen)
			}
			writeJSON(w, map[string]any{"drain": true})
		case "/internal/v1/workers/worker-1:claim":
			select {
			case <-drainSeen:
			case <-r.Context().Done():
				return
			}
			timer := time.NewTimer(25 * time.Millisecond)
			defer timer.Stop()
			select {
			case <-r.Context().Done():
				return
			case <-timer.C:
				claims.Add(1)
				writeJSON(w, map[string]any{"items": []any{}})
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	agent := Agent{
		Client:       &Client{BaseURL: server.URL, WorkerID: "worker-1", HTTP: server.Client()},
		Handlers:     handlers.New(false),
		Concurrency:  1,
		PollInterval: time.Hour,
		Log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	if err := agent.Run(ctx); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}
	if got := claims.Load(); got != 0 {
		t.Fatalf("claim requests after drain = %d, want 0", got)
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		panic(err)
	}
}
