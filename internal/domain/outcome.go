package domain

const (
	OutcomeSuccess          = "success"
	OutcomeRetryableFailure = "retryable_failure"
	OutcomePermanentFailure = "permanent_failure"
	OutcomeTimeout          = "timeout"
	OutcomeCancelled        = "cancelled"
	OutcomeLost             = "lost"
)

func ValidOutcome(value string) bool {
	switch value {
	case OutcomeSuccess, OutcomeRetryableFailure, OutcomePermanentFailure, OutcomeTimeout, OutcomeCancelled, OutcomeLost:
		return true
	default:
		return false
	}
}

func RetryableOutcome(value string) bool {
	return value == OutcomeRetryableFailure || value == OutcomeTimeout || value == OutcomeLost
}
