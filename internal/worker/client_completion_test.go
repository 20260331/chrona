package worker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCompleteUsesReportingContextAfterCancellation(t *testing.T) {
	received := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(received)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := Client{BaseURL: server.URL, HTTP: server.Client(), WorkerID: "worker-1"}
	if err := client.Complete(ctx, "attempt-1", Outcome{Classification: "timeout"}, nil); err != nil {
		t.Fatalf("complete cancelled attempt: %v", err)
	}
	select {
	case <-received:
	case <-time.After(time.Second):
		t.Fatal("control plane did not receive completion")
	}
}
