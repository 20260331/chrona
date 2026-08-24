package domain

import (
	"fmt"
)

func ValidatePayload(kind string, raw map[string]any) error {
	switch kind {
	case "http":
		v, ok := raw["url"].(string)
		if !ok || v == "" {
			return fmt.Errorf("http payload.url is required")
		}
		if err := ValidateHTTPURL(v); err != nil {
			return err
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
