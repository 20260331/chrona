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
