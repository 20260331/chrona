package httpapi

import "net/http"

func (s Server) metrics(w http.ResponseWriter, r *http.Request) { s.Metrics.Handler().ServeHTTP(w, r) }
