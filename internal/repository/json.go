package repository

import "encoding/json"

func marshal(v any) []byte { b, _ := json.Marshal(v); return b }
func decodeMap(raw []byte) map[string]any {
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]any{}
	}
	return out
}
func decodeLabels(raw []byte) map[string]string {
	var out map[string]string
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]string{}
	}
	return out
}
