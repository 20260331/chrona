package middleware

import (
	"github.com/chrona/chrona/internal/platform/auth"
	"net/http"
	"strings"
)

func Public(key string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !auth.Equal(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), key) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func Worker(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !auth.Equal(r.Header.Get("X-Chrona-Worker-Token"), token) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
