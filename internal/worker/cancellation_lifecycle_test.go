package worker

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
	"github.com/chrona/chrona/internal/worker/handlers"
)

func TestExecuteCancelsHandlerAtAttemptDeadline(t *testing.T) {
	completed := make(chan Outcome, 1)
	client := &Client{BaseURL: "http://control.invalid", HTTP: &http.Client{Transport: controlPlaneTransport{complete: completed}}}
	agent := Agent{
		Client:   client,
		Handlers: handlers.Registry{HTTP: handlers.HTTP{Client: &http.Client{Transport: delayedTransport{delay: 1100 * time.Millisecond}}}},
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	claim := repository.Claim{
		Attempt: domain.Attempt{ID: "attempt-1"},
		Run:     domain.Run{ID: "run-1"},
		Task: domain.Task{
			Kind:           "http",
			TimeoutSeconds: 1,
			Payload:        map[string]any{"url": "http://target.invalid"},
		},
	}

	agent.execute(context.Background(), claim)
	select {
	case outcome := <-completed:
		if outcome.Classification != domain.OutcomeTimeout {
			t.Fatalf("completion classification = %q, want %q", outcome.Classification, domain.OutcomeTimeout)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not complete the timed-out attempt")
	}
}

func TestRenewDoesNotOutliveAttemptContext(t *testing.T) {
	previousInterval := leaseRenewInterval
	leaseRenewInterval = 5 * time.Millisecond
	t.Cleanup(func() { leaseRenewInterval = previousInterval })

	var calls int
	var mu sync.Mutex
	client := &Client{BaseURL: "http://control.invalid", HTTP: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		return jsonResponse(`{"renewed":true}`), nil
	})}}
	agent := Agent{Client: client, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go agent.renew(ctx, "attempt-1", done, func() {})
	time.Sleep(30 * time.Millisecond)
	close(done)

	mu.Lock()
	defer mu.Unlock()
	if calls != 0 {
		t.Fatalf("renewal requests after attempt cancellation = %d, want 0", calls)
	}
}

type delayedTransport struct{ delay time.Duration }

func (t delayedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	select {
	case <-req.Context().Done():
		return nil, req.Context().Err()
	case <-time.After(t.delay):
		return jsonResponse(`{}`), nil
	}
}

type controlPlaneTransport struct{ complete chan<- Outcome }

func (t controlPlaneTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Path == "/internal/v1/attempts/attempt-1:complete" {
		t.complete <- Outcome{Classification: requestClassification(req.Body)}
	}
	return jsonResponse(`{}`), nil
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func jsonResponse(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}
}

func requestClassification(body io.ReadCloser) string {
	defer body.Close()
	var payload struct {
		Classification string `json:"classification"`
	}
	if err := json.NewDecoder(body).Decode(&payload); err != nil {
		return ""
	}
	return payload.Classification
}
