package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/worker/handlers"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestExecuteReportsTimeoutWhenTaskContextHasExpired(t *testing.T) {
	var mu sync.Mutex
	classification := ""
	control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/internal/v1/attempts/attempt-1:start", "/internal/v1/attempts/attempt-1:logs":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{}`)
		case "/internal/v1/attempts/attempt-1:complete":
			var body struct {
				Classification string `json:"classification"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode completion: %v", err)
			}
			mu.Lock()
			classification = body.Classification
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{}`)
		default:
			t.Fatalf("unexpected control request: %s", r.URL.Path)
		}
	}))
	defer control.Close()

	httpHandler := handlers.HTTP{Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		select {
		case <-r.Context().Done():
			return nil, r.Context().Err()
		default:
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(bytes.NewBufferString(`ok`)),
		}, nil
	})}}
	agent := Agent{
		Client:   &Client{BaseURL: control.URL, WorkerID: "worker-1", HTTP: control.Client()},
		Handlers: handlers.Registry{HTTP: httpHandler},
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	claim := repository.Claim{
		Attempt: domain.Attempt{ID: "attempt-1", Sequence: 1},
		Run:     domain.Run{ID: "run-1"},
		Task: domain.Task{
			Kind:           "http",
			TimeoutSeconds: 0,
			Payload:        map[string]any{"url": "https://example.test"},
			Retry:          domain.DefaultRetryPolicy(),
		},
	}

	agent.execute(context.Background(), claim)

	mu.Lock()
	defer mu.Unlock()
	if classification != "timeout" {
		t.Fatalf("completion classification = %q, want timeout", classification)
	}
}
