package worker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/worker/handlers"
)

func TestExecuteReportsOutcomeAfterWorkerShutdown(t *testing.T) {
	targetStarted := make(chan struct{})
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(targetStarted)
		<-r.Context().Done()
	}))
	defer target.Close()

	completed := make(chan struct{})
	control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/internal/v1/attempts/attempt-1:start":
			_, _ = w.Write([]byte(`{}`))
		case "/internal/v1/attempts/attempt-1:complete":
			var body struct {
				Classification string `json:"classification"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode completion: %v", err)
			}
			if body.Classification != "timeout" {
				t.Errorf("completion classification = %q, want timeout", body.Classification)
			}
			close(completed)
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected control path %q", r.URL.Path)
			http.Error(w, "unexpected path", http.StatusNotFound)
		}
	}))
	defer control.Close()

	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	agent := Agent{
		Client:   &Client{BaseURL: control.URL, HTTP: control.Client(), WorkerID: "worker-1"},
		Handlers: handlers.Registry{HTTP: handlers.HTTP{Client: target.Client()}},
	}
	claim := repository.Claim{
		Attempt: domain.Attempt{ID: "attempt-1", Sequence: 1},
		Run:     domain.Run{ID: "run-1"},
		Task: domain.Task{
			Kind:           "http",
			TimeoutSeconds: 60,
			Payload:        map[string]any{"method": "GET", "url": target.URL},
			Retry:          domain.DefaultRetryPolicy(),
		},
	}

	executed := make(chan struct{})
	go func() {
		agent.execute(parent, claim)
		close(executed)
	}()
	select {
	case <-targetStarted:
	case <-time.After(time.Second):
		t.Fatal("task handler did not start")
	}
	cancel()

	select {
	case <-completed:
	case <-time.After(time.Second):
		t.Fatal("worker did not report the cancelled attempt")
	}
	select {
	case <-executed:
	case <-time.After(time.Second):
		t.Fatal("worker did not finish execution")
	}
}
