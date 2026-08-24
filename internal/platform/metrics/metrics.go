package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Registry struct {
	Requests  atomic.Uint64
	Claims    atomic.Uint64
	Completed atomic.Uint64
	Failed    atomic.Uint64
}

func (r *Registry) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "chrona_http_requests_total %d\nchrona_worker_claims_total %d\nchrona_runs_completed_total %d\nchrona_runs_failed_total %d\n", r.Requests.Load(), r.Claims.Load(), r.Completed.Load(), r.Failed.Load())
	}
}
