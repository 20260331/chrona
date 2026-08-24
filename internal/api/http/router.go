package httpapi

import (
	"github.com/chrona/chrona/internal/api/http/middleware"
	"net/http"
)

func newRouter(s Server) http.Handler {
	root := http.NewServeMux()
	public := http.NewServeMux()
	public.HandleFunc("/api/v1/tasks", s.tasks)
	public.HandleFunc("/api/v1/tasks/", s.task)
	public.HandleFunc("/api/v1/runs", s.runs)
	public.HandleFunc("/api/v1/runs/", s.run)
	public.HandleFunc("/api/v1/workers", s.workers)
	public.HandleFunc("/api/v1/workers/", s.worker)
	public.HandleFunc("/api/v1/audit-events", s.audit)
	root.HandleFunc("GET /health/live", s.live)
	root.HandleFunc("GET /health/ready", s.ready)
	root.HandleFunc("GET /metrics", s.metrics)
	root.Handle("/api/v1/", middleware.Public(s.Config.APIKey, public))
	root.Handle("/internal/v1/", middleware.Worker(s.Config.WorkerToken, http.HandlerFunc(s.internal)))
	root.Handle("/", s.ui())
	return middleware.Recovery(s.Log, middleware.Logging(s.Log, middleware.RequestID(middleware.RateLimit(root))))
}
