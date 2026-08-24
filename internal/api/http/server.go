package httpapi

import (
	"github.com/chrona/chrona/internal/platform/config"
	"github.com/chrona/chrona/internal/platform/metrics"
	"github.com/chrona/chrona/internal/service"
	"log/slog"
	"net/http"
)

type Server struct {
	Config   config.Config
	Services service.Services
	Log      *slog.Logger
	Metrics  *metrics.Registry
	Ready    func() error
}

func (s Server) Handler() http.Handler {
	router := newRouter(s)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Metrics.Requests.Add(1)
		router.ServeHTTP(w, r)
	})
}
