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

func TestExecuteReportsTimeoutAfterExecutionContextExpires(t *testing.T) {
	completed := make(chan struct{}, 1)
	controlPlane := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/internal/v1/attempts/attempt-1:complete" {
			select {
			case completed <- struct{}{}:
			default:
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, "{}")
	}))
	defer controlPlane.Close()

	agent := Agent{
		Client:   &Client{BaseURL: controlPlane.URL, HTTP: controlPlane.Client()},
		Handlers: handlers.New(false),
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	claim := repository.Claim{
		Attempt: domain.Attempt{ID: "attempt-1", Sequence: 1},
		Task: domain.Task{
			Kind:           "http",
			Payload:        map[string]any{"url": "http://example.invalid"},
			TimeoutSeconds: 0,
			Retry:          domain.DefaultRetryPolicy(),
		},
	}

	agent.execute(context.Background(), claim)

	select {
	case <-completed:
	case <-context.Background().Done():
		t.Fatal("unreachable")
	default:
		t.Fatal("timed-out execution did not report its terminal outcome")
	}
}
