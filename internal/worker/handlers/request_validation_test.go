package handlers

import (
	"context"
	"strings"
	"testing"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
)

func TestHTTPTaskRejectsURLUserInfoAtCreateAndExecutionBoundaries(t *testing.T) {
	for _, rawURL := range []string{
		"https://operator:secret@example.test/hooks",
		"ftp://example.test/archive",
	} {
		t.Run(rawURL, func(t *testing.T) {
			payload := map[string]any{"url": rawURL}
			if err := domain.ValidatePayload("http", payload); err == nil {
				t.Fatal("ValidatePayload accepted an invalid HTTP URL")
			}

			_, err := BuildRequest(context.Background(), repository.Claim{Task: domain.Task{
				Kind:    "http",
				Payload: payload,
			}})
			if err == nil || !strings.Contains(err.Error(), "url") {
				t.Fatalf("BuildRequest error = %v, want an HTTP URL validation error", err)
			}
		})
	}
}
