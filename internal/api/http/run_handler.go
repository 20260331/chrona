package httpapi

import (
	"github.com/chrona/chrona/internal/domain"
	"net/http"
	"strings"
)

func (s Server) runs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		respond(w, 405, nil)
		return
	}
	items, next, err := s.Services.Runs.List(r.Context(), defaultTenant, r.URL.Query().Get("task_id"), r.URL.Query().Get("status"), queryInt(r, "limit", 50), r.URL.Query().Get("cursor"))
	if err != nil {
		respondError(w, r, err)
		return
	}
	respond(w, 200, map[string]any{"items": items, "next_cursor": next})
}
func (s Server) run(w http.ResponseWriter, r *http.Request) {
	raw := pathID(r.URL.Path, "/api/v1/runs/")
	if strings.Contains(raw, ":") {
		id, action, _ := strings.Cut(raw, ":")
		s.runAction(w, r, id, action)
		return
	}
	if strings.HasSuffix(raw, "/events") {
		id := strings.TrimSuffix(raw, "/events")
		events, err := s.Services.Tasks.Store.ListEvents(r.Context(), defaultTenant, id)
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 200, map[string]any{"items": events})
		return
	}
	if strings.HasSuffix(raw, "/logs") {
		id := strings.TrimSuffix(raw, "/logs")
		logs, err := s.Services.Tasks.Store.Logs(r.Context(), defaultTenant, id, queryInt(r, "limit", 200))
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 200, map[string]any{"items": logs})
		return
	}
	item, err := s.Services.Runs.Get(r.Context(), defaultTenant, raw)
	if err != nil {
		respondError(w, r, err)
		return
	}
	respond(w, 200, item)
}
func (s Server) runAction(w http.ResponseWriter, r *http.Request, id, action string) {
	if r.Method != "POST" {
		respond(w, 405, nil)
		return
	}
	switch action {
	case "cancel":
		run, err := s.Services.Runs.Cancel(r.Context(), defaultTenant, id)
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 202, run)
	case "retry", "requeue":
		run, err := s.Services.Runs.Requeue(r.Context(), defaultTenant, id, r.URL.Query().Get("reason"))
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 201, run)
	default:
		respondError(w, r, domain.ErrNotFound)
	}
}
