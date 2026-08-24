package redact

import (
	"encoding/json"
	"testing"
)

const redacted = "[REDACTED]"

func TestRedactionTraversesNestedStructuredValues(t *testing.T) {
	input := map[string]any{
		"request":   map[string]any{"token": "top-secret"},
		"operation": "deploy",
	}

	got := Map(input)
	request, ok := got["request"].(map[string]any)
	if !ok {
		t.Fatalf("nested request has type %T, want map[string]any", got["request"])
	}
	if got := request["token"]; got != redacted {
		t.Fatalf("nested token = %#v, want %q", got, redacted)
	}
	if input["request"].(map[string]any)["token"] != "top-secret" {
		t.Fatal("Map mutated the caller's nested data")
	}
}

func TestJSONRedactionTraversesNestedArrays(t *testing.T) {
	raw := []byte(`{"events":[{"authorization":"Bearer private"},{"result":"ok"}]}`)

	got := JSON(raw)
	var decoded map[string]any
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatalf("decode redacted JSON: %v", err)
	}
	events, ok := decoded["events"].([]any)
	if !ok || len(events) != 2 {
		t.Fatalf("events = %#v, want two array entries", decoded["events"])
	}
	first, ok := events[0].(map[string]any)
	if !ok {
		t.Fatalf("first event has type %T, want map[string]any", events[0])
	}
	if got := first["authorization"]; got != redacted {
		t.Fatalf("nested authorization = %#v, want %q", got, redacted)
	}
}
