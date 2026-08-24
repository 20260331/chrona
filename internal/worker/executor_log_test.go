package worker

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/worker/handlers"
)

func TestClientLogsAcceptsSuccessfulEmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	client := &Client{BaseURL: server.URL, HTTP: server.Client()}
	if err := client.Logs(context.Background(), "attempt-1", []repository.LogLine{{Sequence: 1, Stream: "system", Message: "done"}}); err != nil {
		t.Fatalf("Logs returned an error for an accepted empty response: %v", err)
	}
}

func TestExecuteCompletesAttemptWhenLogUploadFails(t *testing.T) {
	completed := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/internal/v1/attempts/attempt-1:start":
			_, _ = io.WriteString(w, "{}")
		case "/internal/v1/attempts/attempt-1:logs":
			http.Error(w, "log store unavailable", http.StatusServiceUnavailable)
		case "/internal/v1/attempts/attempt-1:complete":
			select {
			case completed <- struct{}{}:
			default:
			}
			_, _ = io.WriteString(w, "{}")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	agent := Agent{
		Client:   &Client{BaseURL: server.URL, HTTP: server.Client()},
		Handlers: handlers.New(false),
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	claim := repository.Claim{
		Attempt: domain.Attempt{ID: "attempt-1", Sequence: 1},
		Task: domain.Task{
			Kind:           "command",
			TimeoutSeconds: 0,
			Retry:          domain.DefaultRetryPolicy(),
		},
	}

	agent.execute(context.Background(), claim)

	select {
	case <-completed:
	default:
		t.Fatal("attempt completion was skipped after log upload failed")
	}
}
