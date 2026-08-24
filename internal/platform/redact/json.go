package redact

import (
	"encoding/json"
	"strings"
)

func JSON(raw []byte) []byte {
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return []byte("[REDACTED INVALID JSON]")
	}
	return Marshal(value)
}
func Marshal(value any) []byte { clean := Value(value); raw, _ := json.Marshal(clean); return raw }
func Value(value any) any {
	switch item := value.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, v := range item {
			if sensitive(k) {
				out[k] = "[REDACTED]"
			} else {
				out[k] = Value(v)
			}
		}
		return out
	case []any:
		out := make([]any, len(item))
		for i, v := range item {
			out[i] = Value(v)
		}
		return out
	default:
		return value
	}
}
func Text(value string) string {
	for _, key := range []string{"authorization=", "token=", "password=", "secret="} {
		index := strings.Index(strings.ToLower(value), key)
		if index >= 0 {
			end := strings.Index(value[index:], "&")
			if end < 0 {
				return value[:index] + key + "[REDACTED]"
			}
			return value[:index] + key + "[REDACTED]" + value[index+end:]
		}
	}
	return value
}
func sensitive(key string) bool {
	key = strings.ToLower(key)
	return key == "password" || key == "token" || key == "secret" || key == "authorization" || key == "cookie" || strings.HasSuffix(key, "_token") || strings.HasSuffix(key, "_secret")
}
