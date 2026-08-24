package handlers

import (
	"context"
	"fmt"
	"github.com/chrona/chrona/internal/repository"
	"io"
	"net/http"
	"time"
)

type HTTP struct{ Client *http.Client }

func (h HTTP) Execute(ctx context.Context, claim repository.Claim) Outcome {
	req, err := BuildRequest(ctx, claim)
	if err != nil {
		return Outcome{Classification: "permanent_failure", Detail: err.Error()}
	}
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: time.Duration(claim.Task.TimeoutSeconds) * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return Outcome{Classification: "timeout", Detail: ctx.Err().Error()}
		}
		return Outcome{Classification: "retryable_failure", Detail: err.Error()}
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	result := map[string]any{"status_code": resp.StatusCode, "body": string(raw)}
	if SuccessfulStatus(resp.StatusCode, ExpectedStatuses(claim.Task.Payload)) {
		return Outcome{Classification: "success", Detail: fmt.Sprintf("HTTP %d", resp.StatusCode), Result: result}
	}
	if resp.StatusCode == 408 || resp.StatusCode == 425 || resp.StatusCode == 429 || resp.StatusCode >= 500 {
		return Outcome{Classification: "retryable_failure", Detail: fmt.Sprintf("HTTP %d", resp.StatusCode), Result: result}
	}
	return Outcome{Classification: "permanent_failure", Detail: fmt.Sprintf("HTTP %d", resp.StatusCode), Result: result}
}
