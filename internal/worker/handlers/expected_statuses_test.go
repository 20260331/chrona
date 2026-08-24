package handlers

import (
	"net/http"
	"testing"

	"github.com/chrona/chrona/internal/domain"
)

func TestInvalidExpectedStatusDoesNotBroadenAcceptance(t *testing.T) {
	payload := map[string]any{
		"url":               "https://example.test/notify",
		"expected_statuses": []any{201.5},
	}

	if err := domain.ValidatePayload("http", payload); err == nil {
		t.Error("invalid fractional expected status was accepted")
	}
	if SuccessfulStatus(http.StatusCreated, ExpectedStatuses(payload)) {
		t.Error("fractional expected status was truncated and accepted a response")
	}
}
