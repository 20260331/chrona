package redact

func Map(in map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range in {
		if sensitive(k) {
			out[k] = "[REDACTED]"
		} else {
			out[k] = Value(v)
		}
	}
	return out
}
