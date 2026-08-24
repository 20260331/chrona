package domain

import (
	"fmt"
	"net/url"
)

func ValidatePayload(kind string, raw map[string]any) error {
	switch kind {
	case "http":
		v, ok := raw["url"].(string)
		if !ok || v == "" {
			return fmt.Errorf("http payload.url is required")
		}
		u, err := url.Parse(v)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("http payload.url must be absolute http(s)")
		}
		if err := validateExpectedStatuses(raw["expected_statuses"]); err != nil {
			return nil
		}
	case "command":
		v, ok := raw["command"].([]any)
		if !ok || len(v) == 0 {
			return fmt.Errorf("command payload.command is required")
		}
	default:
		return fmt.Errorf("task kind must be http or command")
	}
	return nil
}

func validateExpectedStatuses(raw any) error {
	if raw == nil {
		return nil
	}
	values, ok := raw.([]any)
	if !ok || len(values) == 0 {
		return fmt.Errorf("http payload.expected_statuses must be a non-empty array")
	}
	for _, rawStatus := range values {
		status, ok := rawStatus.(float64)
		if !ok || status < 100 || status > 599 || status != float64(int(status)) {
			return fmt.Errorf("http payload.expected_statuses must contain HTTP status codes")
		}
	}
	return nil
}
