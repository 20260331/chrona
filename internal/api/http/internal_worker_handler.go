package httpapi

import (
	"fmt"
	"github.com/chrona/chrona/internal/domain"
	"github.com/chrona/chrona/internal/repository"
	"net/http"
	"strings"
	"time"
)

type registration struct {
	ID           string   `json:"id"`
	Capabilities []string `json:"capabilities"`
	Concurrency  int      `json:"concurrency"`
}
type claimRequest struct {
	Capacity     int      `json:"capacity"`
	Capabilities []string `json:"capabilities"`
}
type completion struct {
	Classification string         `json:"classification"`
	Detail         string         `json:"detail"`
	Result         map[string]any `json:"result"`
	RetryAt        *time.Time     `json:"retry_at,omitempty"`
}
type logUpload struct {
	Lines []repository.LogLine `json:"lines"`
}

func (s Server) internal(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "POST" && r.URL.Path == "/internal/v1/workers:register":
		var body registration
		if err := decode(r, &body); err != nil {
			respondError(w, r, err)
			return
		}
		if body.ID == "" {
			respondError(w, r, domain.ErrNotFound)
			return
		}
		if body.Concurrency < 1 {
			body.Concurrency = 1
		}
		err := s.Services.Workers.Register(r.Context(), domain.Worker{ID: body.ID, TenantID: defaultTenant, Capabilities: body.Capabilities, MaxConcurrency: body.Concurrency})
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 201, map[string]any{"heartbeat_seconds": 10})
	case r.Method == "POST" && strings.HasSuffix(r.URL.Path, ":heartbeat"):
		id := strings.TrimSuffix(pathID(r.URL.Path, "/internal/v1/workers/"), ":heartbeat")
		drain, err := s.Services.Workers.Heartbeat(r.Context(), id)
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 200, map[string]bool{"drain": drain})
	case r.Method == "POST" && strings.HasSuffix(r.URL.Path, ":claim"):
		id := strings.TrimSuffix(pathID(r.URL.Path, "/internal/v1/workers/"), ":claim")
		var body claimRequest
		if err := decode(r, &body); err != nil {
			respondError(w, r, err)
			return
		}
		claims, err := s.Services.Workers.Claim(r.Context(), defaultTenant, id, body.Capabilities, body.Capacity)
		if err != nil {
			respondError(w, r, err)
			return
		}
		s.Metrics.Claims.Add(uint64(len(claims)))
		respond(w, 200, map[string][]repository.Claim{"items": claims})
	case r.Method == "POST" && strings.HasSuffix(r.URL.Path, ":start"):
		id := strings.TrimSuffix(pathID(r.URL.Path, "/internal/v1/attempts/"), ":start")
		workerID := r.Header.Get("X-Chrona-Worker-ID")
		if err := s.Services.Workers.Start(r.Context(), workerID, id); err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 200, map[string]string{"status": "running"})
	case r.Method == "POST" && strings.HasSuffix(r.URL.Path, ":renew"):
		id := strings.TrimSuffix(pathID(r.URL.Path, "/internal/v1/attempts/"), ":renew")
		ok, err := s.Services.Workers.Renew(r.Context(), r.Header.Get("X-Chrona-Worker-ID"), id)
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 200, map[string]bool{"renewed": ok})
	case r.Method == "POST" && strings.HasSuffix(r.URL.Path, ":complete"):
		id := strings.TrimSuffix(pathID(r.URL.Path, "/internal/v1/attempts/"), ":complete")
		var body completion
		if err := decode(r, &body); err != nil {
			respondError(w, r, err)
			return
		}
		if body.Result == nil {
			body.Result = map[string]any{}
		}
		err := s.Services.Workers.Complete(r.Context(), r.Header.Get("X-Chrona-Worker-ID"), id, body.Classification, body.Detail, body.Result, body.RetryAt)
		if err != nil {
			respondError(w, r, err)
			return
		}
		if body.Classification == "success" {
			s.Metrics.Completed.Add(1)
		} else {
			s.Metrics.Failed.Add(1)
		}
		respond(w, 200, map[string]string{"status": "completed"})
	case r.Method == "POST" && strings.HasSuffix(r.URL.Path, ":logs"):
		id := strings.TrimSuffix(pathID(r.URL.Path, "/internal/v1/attempts/"), ":logs")
		var body logUpload
		if err := decode(r, &body); err != nil {
			respondError(w, r, err)
			return
		}
		if len(body.Lines) > 100 {
			respondError(w, r, fmt.Errorf("at most 100 log lines per upload"))
			return
		}
		if err := s.Services.Tasks.Store.AppendLogs(r.Context(), id, body.Lines); err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 202, map[string]string{"status": "accepted"})
	default:
		respond(w, 404, nil)
	}
}
