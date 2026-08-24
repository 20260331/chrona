package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrona/chrona/internal/worker/handlers"
)

func TestWorkerDoesNotClaimAboveConfiguredConcurrency(t *testing.T) {
	var claims, starts int32
	ctx, cancel := context.WithCancel(context.Background())
	stop := time.AfterFunc(200*time.Millisecond, cancel)
	defer stop.Stop()
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/internal/v1/workers:register":
			_, _ = w.Write([]byte(`{}`))
		case "/internal/v1/workers/w1:claim":
			n := atomic.AddInt32(&claims, 1)
			if n > 2 {
				_, _ = w.Write([]byte(`{"items":[]}`))
				return
			}
			body := map[string]any{"items": []any{map[string]any{
				"attempt": map[string]any{"id": fmt.Sprintf("a%d", n), "sequence": int(n), "worker_id": "w1"},
				"run":     map[string]any{"id": fmt.Sprintf("r%d", n)},
				"task":    map[string]any{"kind": "command", "timeout_seconds": 2, "payload": map[string]any{"command": []any{"/bin/sleep", "2"}}},
			}}}
			_ = json.NewEncoder(w).Encode(body)
		case "/internal/v1/attempts/a1:start", "/internal/v1/attempts/a2:start":
			if atomic.AddInt32(&starts, 1) == 2 {
				cancel()
			}
			_, _ = w.Write([]byte(`{}`))
		case "/internal/v1/attempts/a1:complete", "/internal/v1/attempts/a2:complete":
			_, _ = w.Write([]byte(`{}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer server.Close()

	client := &Client{BaseURL: server.URL, WorkerID: "w1", HTTP: server.Client()}
	agent := Agent{Client: client, Handlers: handlers.New(true), Concurrency: 1, PollInterval: 10 * time.Millisecond, Log: slog.Default()}
	_ = agent.Run(ctx)
	if got := atomic.LoadInt32(&starts); got > 1 {
		t.Fatalf("worker started %d attempts with concurrency limit 1", got)
	}
}
