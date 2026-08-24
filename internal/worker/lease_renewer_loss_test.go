package worker

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLeaseRenewalFailureCancelsExecution(t *testing.T) {
	controlPlane := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/v1/attempts/attempt-1:renew" {
			t.Fatalf("renew path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"renewed":false}`))
	}))
	defer controlPlane.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := Agent{
		Client:        &Client{BaseURL: controlPlane.URL, HTTP: controlPlane.Client()},
		RenewInterval: time.Millisecond,
		Log:           slog.New(slog.NewTextHandler(testWriter{t}, nil)),
	}
	done := make(chan struct{})
	go a.renew(ctx, "attempt-1", done, cancel)

	select {
	case <-ctx.Done():
	case <-time.After(250 * time.Millisecond):
		t.Fatal("lease renewal failure left the execution context active")
	}
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(string(p))
	return len(p), nil
}
