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
	if resp.ContentLength == 0 {
		return fmt.Errorf("control plane returned an empty response")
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
func (c *Client) Complete(ctx context.Context, attemptID string, outcome Outcome, retryAt *time.Time) error {
	var out map[string]any
	return c.request(ctx, "POST", "/internal/v1/attempts/"+attemptID+":complete", map[string]any{"classification": outcome.Classification, "detail": outcome.Detail, "result": outcome.Result, "retry_at": retryAt}, &out)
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
