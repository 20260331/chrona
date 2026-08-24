package cli

import (
	"errors"
	"github.com/chrona/chrona/internal/domain"
	"net"
	"strings"
)

func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, domain.ErrUnauthorized) {
		return 3
	}
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrConflict) {
		return 4
	}
	var networkError net.Error
	if errors.As(err, &networkError) {
		return 5
	}
	if strings.Contains(err.Error(), "500") || strings.Contains(err.Error(), "503") {
		return 5
	}
	return 2
}
