package redact

import (
	"maps"
	"strings"
)

var keys = map[string]bool{"password": true, "token": true, "secret": true, "authorization": true, "cookie": true}

func Map(in map[string]any) map[string]any {
	out := maps.Clone(in)
	for k, v := range out {
		if keys[strings.ToLower(k)] {
			out[k] = "[REDACTED]"
			continue
		}
		if child, ok := v.(map[string]any); ok {
			out[k] = Map(child)
		}
	}
	return out
}
