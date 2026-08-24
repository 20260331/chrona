package httpapi

import (
	"errors"
	"github.com/chrona/chrona/internal/domain"
	"net/http"
)

func respondError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusBadRequest
	code := "validation_failed"
	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		code = "unauthorized"
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		code = "not_found"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInvalidState):
		status = http.StatusConflict
		code = "conflict"
	}
	respond(w, status, map[string]any{"error": map[string]any{"code": code, "message": err.Error(), "request_id": requestID(r)}})
}
