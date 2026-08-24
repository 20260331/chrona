package httpapi

import "net/http"

func (s Server) audit(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		respond(w, 405, nil)
		return
	}
	respond(w, 200, map[string]any{"items": []any{}})
}
