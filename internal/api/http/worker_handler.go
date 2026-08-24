package httpapi

import (
	"net/http"
	"strings"
)

func (s Server) workers(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		respond(w, 405, nil)
		return
	}
	items, err := s.Services.Workers.List(r.Context(), defaultTenant)
	if err != nil {
		respondError(w, r, err)
		return
	}
	respond(w, 200, map[string]any{"items": items})
}
func (s Server) worker(w http.ResponseWriter, r *http.Request) {
	raw := pathID(r.URL.Path, "/api/v1/workers/")
	id, action, _ := strings.Cut(raw, ":")
	if r.Method != "POST" {
		respond(w, 405, nil)
		return
	}
	state := "active"
	if action == "drain" {
		state = "draining"
	}
	if action != "drain" && action != "resume" {
		respond(w, 404, nil)
		return
	}
	if err := s.Services.Workers.SetStatus(r.Context(), defaultTenant, id, state); err != nil {
		respondError(w, r, err)
		return
	}
	respond(w, 202, map[string]string{"status": state})
}
