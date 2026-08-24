package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
)

// BuildRequest translates an immutable task version into the outbound HTTP
// request. Keeping this here makes handler policy explicit and reusable.
func BuildRequest(ctx context.Context, claim repository.Claim) (*http.Request, error) {
	payload := claim.Task.Payload
	rawURL, ok := payload["url"].(string)
	if !ok {
		return nil, fmt.Errorf("http payload.url is required")
	}
	if err := domain.ValidateHTTPURL(rawURL); err != nil {
		return nil, err
	}
	method, _ := payload["method"].(string)
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		method = http.MethodPost
	}
	if !validMethod(method) {
		return nil, fmt.Errorf("HTTP method %q is not allowed", method)
	}
	body, err := requestBody(payload["body"])
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(context.Background(), method, rawURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Chrona-Run-ID", claim.Run.ID)
	req.Header.Set("X-Chrona-Attempt-ID", claim.Attempt.ID)
	req.Header.Set("Idempotency-Key", claim.Run.ID)
	if err := copyHeaders(req.Header, payload["headers"]); err != nil {
		return nil, err
	}
	return req, nil
}

func requestBody(value any) (io.Reader, error) {
	if value == nil {
		return nil, nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode HTTP task body: %w", err)
	}
	if len(raw) > 1<<20 {
		return nil, fmt.Errorf("HTTP task body exceeds 1 MiB")
	}
	return bytes.NewReader(raw), nil
}

func copyHeaders(target http.Header, value any) error {
	headers, ok := value.(map[string]any)
	if value == nil {
		return nil
	}
	if !ok {
		return fmt.Errorf("http payload.headers must be an object")
	}
	for key, raw := range headers {
		if !domain.HeaderAllowed(key) {
			return fmt.Errorf("HTTP header %q is controlled by Chrona", key)
		}
		text, ok := raw.(string)
		if !ok {
			return fmt.Errorf("HTTP header %q must have a string value", key)
		}
		if strings.ContainsAny(text, "\r\n") {
			return fmt.Errorf("HTTP header %q has an invalid value", key)
		}
		target.Set(key, text)
	}
	return nil
}

func validMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead:
		return true
	default:
		return false
	}
}

func ExpectedStatuses(payload map[string]any) map[int]bool {
	values, ok := payload["expected_statuses"].([]any)
	if !ok || len(values) == 0 {
		return nil
	}
	out := map[int]bool{}
	for _, value := range values {
		switch code := value.(type) {
		case float64:
			if code >= 100 && code <= 599 && code == float64(int(code)) {
				out[int(code)] = true
			}
		case int:
			if code >= 100 && code <= 599 {
				out[code] = true
			}
		}
	}
	return out
}

func SuccessfulStatus(status int, expected map[int]bool) bool {
	if len(expected) > 0 {
		return expected[status]
	}
	return status >= 200 && status < 300
}
