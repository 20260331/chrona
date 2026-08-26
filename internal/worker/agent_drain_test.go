package worker

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/worker/handlers"
)

func TestWorkerHonorsDrainBeforeDispatchingClaim(t *testing.T) {
	startCalled := make(chan struct{}, 1)
	draining := new(atomic.Bool)
	stopServer := make(chan struct{})

	controlPlane := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/internal/v1/workers:register":
			_ = json.NewEncoder(w).Encode(map[string]any{})
		case strings.HasSuffix(r.URL.Path, ":heartbeat"):
			_ = json.NewEncoder(w).Encode(map[string]bool{"drain": true})
		case strings.HasSuffix(r.URL.Path, ":claim"):
			for !draining.Load() {
				select {
				case <-stopServer:
					return
				case <-r.Context().Done():
					return
				case <-time.After(time.Millisecond):
				}
			}
			claim := repository.Claim{
				Attempt: domain.Attempt{ID: "attempt-1"},
				Run:     domain.Run{ID: "run-1"},
				Task:    domain.Task{ID: "task-1", Kind: "unknown", TimeoutSeconds: 1},
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []repository.Claim{claim}})
		case strings.HasSuffix(r.URL.Path, ":start"):
			startCalled <- struct{}{}
			_ = json.NewEncoder(w).Encode(map[string]any{})
		case strings.HasSuffix(r.URL.Path, ":complete"):
			_ = json.NewEncoder(w).Encode(map[string]any{})
		default:
			http.NotFound(w, r)
		}
	}))
	defer controlPlane.Close()
	defer close(stopServer)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	agent := Agent{
		Client:       &Client{BaseURL: controlPlane.URL, WorkerID: "worker-1", HTTP: controlPlane.Client()},
		Handlers:     handlers.Registry{},
		Concurrency:  1,
		PollInterval: time.Millisecond,
		Log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		draining:     draining,
	}
	errCh := make(chan error, 1)
	go func() { errCh <- agent.Run(ctx) }()

	select {
	case <-startCalled:
		t.Fatal("worker started a claim after the control plane requested drain")
	case err := <-errCh:
		if err != nil {
			t.Fatalf("worker returned an error: %v", err)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("worker did not stop after the control plane requested drain")
	}
}
