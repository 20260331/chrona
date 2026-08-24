package handlers

import (
	"context"
	"net/http"
	"testing"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
)

func TestCancelledTasksAreTimeouts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name    string
		execute func(context.Context) Outcome
	}{
		{
			name: "http",
			execute: func(ctx context.Context) Outcome {
				return HTTP{Client: &http.Client{}}.Execute(ctx, repository.Claim{Task: domain.Task{
					Kind: "http", Payload: map[string]any{"url": "http://example.test"}, TimeoutSeconds: 30,
				}})
			},
		},
		{
			name: "command",
			execute: func(ctx context.Context) Outcome {
				return Command{Enabled: true}.Execute(ctx, repository.Claim{Task: domain.Task{
					Kind: "command", Payload: map[string]any{"command": []any{"sh", "-c", "sleep 1"}}, TimeoutSeconds: 30,
				}})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.execute(ctx).Classification; got != "timeout" {
				t.Fatalf("classification = %q, want timeout", got)
			}
		})
	}
}
