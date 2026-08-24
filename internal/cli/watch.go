package cli

import (
	"fmt"
	"time"
)

// WatchRun polls until the run reaches a terminal state. It is intentionally
// transport-agnostic so a future event stream can replace the polling loop.
func WatchRun(client Client, id string, interval time.Duration) error {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	for {
		var run struct {
			ID     string `json:"id"`
			Status string `json:"status"`
			Reason string `json:"reason"`
		}
		if err := client.Do("GET", "/api/v1/runs/"+id, nil, &run); err != nil {
			return err
		}
		if err := Print(run); err != nil {
			return err
		}
		switch run.Status {
		case "succeeded", "cancelled":
			return nil
		case "failed", "dead_lettered":
			return fmt.Errorf("run %s ended as %s: %s", id, run.Status, run.Reason)
		}
		time.Sleep(interval)
	}
}
func FollowLogs(client Client, id string, interval time.Duration) error {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	seen := map[int]bool{}
	for {
		var response struct {
			Items []struct {
				Sequence int    `json:"sequence"`
				Stream   string `json:"stream"`
				Message  string `json:"message"`
			} `json:"items"`
		}
		if err := client.Do("GET", "/api/v1/runs/"+id+"/logs", nil, &response); err != nil {
			return err
		}
		for _, line := range response.Items {
			if !seen[line.Sequence] {
				seen[line.Sequence] = true
				fmt.Printf("[%s] %s\n", line.Stream, line.Message)
			}
		}
		var run struct {
			Status string `json:"status"`
		}
		if err := client.Do("GET", "/api/v1/runs/"+id, nil, &run); err != nil {
			return err
		}
		if run.Status == "succeeded" || run.Status == "failed" || run.Status == "cancelled" || run.Status == "dead_lettered" {
			return nil
		}
		time.Sleep(interval)
	}
}
