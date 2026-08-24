package httpclient

import "testing"

func TestPolicyRejectsLoopbackLiteralAddresses(t *testing.T) {
	policy := DefaultPolicy()
	for _, raw := range []string{"http://127.0.0.1:8080/health", "https://[::1]/health"} {
		if err := policy.Validate(raw); err == nil {
			t.Fatalf("Validate(%q) accepted a loopback destination", raw)
		}
	}
	if err := policy.Validate("https://198.51.100.10/health"); err != nil {
		t.Fatalf("Validate(public address): %v", err)
	}
}
