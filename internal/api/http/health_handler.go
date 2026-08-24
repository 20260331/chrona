package httpapi

import "net/http"

func (s Server) live(w http.ResponseWriter, _ *http.Request) {
	respond(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.Ready(); err != nil {
		respond(w, 503, map[string]string{"status": "not_ready"})
		return
	}
	respond(w, 200, map[string]string{"status": "ready"})
}
