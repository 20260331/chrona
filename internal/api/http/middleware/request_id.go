package middleware

import (
	"context"
	"github.com/chrona/chrona/internal/platform/id"
	"net/http"
)

type key struct{}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Header.Get("X-Request-ID")
		if rid == "" {
			rid = id.New()
		}
		w.Header().Set("X-Request-ID", rid)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key{}, rid)))
	})
}
func ID(r *http.Request) string {
	if v, ok := r.Context().Value(key{}).(string); ok {
		return v
	}
	return ""
}
