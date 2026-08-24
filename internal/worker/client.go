package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/chrona/chrona/internal/repository"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL, Token, WorkerID string
	Capabilities             []string
	HTTP                     *http.Client
}

func (c *Client) request(ctx context.Context, method, path string, body any, out any) error {
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(c.BaseURL, "/")+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Chrona-Worker-Token", c.Token)
	req.Header.Set("X-Chrona-Worker-ID", c.WorkerID)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("control plane returned %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
func (c *Client) Register(ctx context.Context, concurrency int) error {
	var out map[string]any
	return c.request(ctx, "POST", "/internal/v1/workers:register", map[string]any{"id": c.WorkerID, "capabilities": c.Capabilities, "concurrency": concurrency}, &out)
}
func (c *Client) Claim(ctx context.Context, capacity int) ([]repository.Claim, error) {
	var out struct {
		Items []repository.Claim `json:"items"`
	}
	err := c.request(ctx, "POST", "/internal/v1/workers/"+c.WorkerID+":claim", map[string]any{"capacity": capacity, "capabilities": c.Capabilities}, &out)
	return out.Items, err
}
func (c *Client) Start(ctx context.Context, attemptID string) error {
	var out map[string]any
	return c.request(ctx, "POST", "/internal/v1/attempts/"+attemptID+":start", nil, &out)
}
func (c *Client) Renew(ctx context.Context, attemptID string) (bool, error) {
	var out struct {
		Renewed bool `json:"renewed"`
	}
	err := c.request(ctx, "POST", "/internal/v1/attempts/"+attemptID+":renew", nil, &out)
	return out.Renewed, err
}
// reportTimeout bounds the final completion report so a cancelled execution
// context cannot starve the worker shutdown path. It must be short enough to
// satisfy the bounded final-report window while leaving room for the network
// round-trip to the control plane.
const reportTimeout = 10 * time.Second

// Complete reports the final attempt outcome to the control plane. The caller's
// ctx is the execution context, which is cancelled when a stop signal (or a
// lost lease) interrupts the running task. The report must still reach the
// control plane in that case, otherwise the attempt stays "running" until its
// lease expires and the run is needlessly re-dispatched. Complete therefore
// reports on a fresh, bounded context that is decoupled from ctx's
// cancellation. The control plane's CompleteAttempt guards on the attempt
// status, so a second report for an already-terminal attempt is a no-op and
// produces no duplicate completion.
func (c *Client) Complete(ctx context.Context, attemptID string, outcome Outcome, retryAt *time.Time) error {
	reportCtx, cancel := reportContext(ctx)
	defer cancel()
	var out map[string]any
	return c.request(reportCtx, "POST", "/internal/v1/attempts/"+attemptID+":complete", map[string]any{"classification": outcome.Classification, "detail": outcome.Detail, "result": outcome.Result, "retry_at": retryAt}, &out)
}

// reportContext returns a context decoupled from ctx's cancellation so that a
// final report is never skipped just because the execution context was
// cancelled. If ctx is still alive we honour its deadline (clamped to
// reportTimeout) so a long-running task cannot stall shutdown.
func reportContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining > 0 && remaining < reportTimeout {
			return context.WithTimeout(context.Background(), remaining)
		}
	}
	return context.WithTimeout(context.Background(), reportTimeout)
}
func (c *Client) Logs(ctx context.Context, attemptID string, lines []repository.LogLine) error {
	var out map[string]any
	return c.request(ctx, "POST", "/internal/v1/attempts/"+attemptID+":logs", map[string]any{"lines": lines}, &out)
}
func (c *Client) Heartbeat(ctx context.Context) (bool, error) {
	var out struct {
		Drain bool `json:"drain"`
	}
	err := c.request(ctx, "POST", "/internal/v1/workers/"+c.WorkerID+":heartbeat", nil, &out)
	return out.Drain, err
}
