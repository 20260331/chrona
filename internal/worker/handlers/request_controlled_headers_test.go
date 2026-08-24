package handlers

import (
	"context"
	"strings"
	"testing"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
)

func TestBuildRequestRejectsControlledHeaders(t *testing.T) {
	for name := range map[string]string{
		"Host":              "forged.example.test",
		"Content-Length":    "100",
		"Connection":        "close",
		"Transfer-Encoding": "chunked",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := BuildRequest(context.Background(), repository.Claim{
				Run:     domain.Run{ID: "run-1"},
				Attempt: domain.Attempt{ID: "attempt-1"},
				Task: domain.Task{Payload: map[string]any{
					"url":     "https://example.test/callback",
					"headers": map[string]any{name: "forged"},
				}},
			})
			if err == nil {
				t.Fatal("BuildRequest accepted a transport-controlled header")
			}
			if !strings.Contains(err.Error(), "controlled by Chrona") {
				t.Fatalf("BuildRequest error = %q, want controlled-header error", err)
			}
		})
	}
}
