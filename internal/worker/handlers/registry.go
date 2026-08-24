package handlers

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
	"net/http"
)

type Registry struct {
	HTTP    HTTP
	Command Command
}
type Outcome struct {
	Classification string
	Detail         string
	Result         map[string]any
}

func (r Registry) Execute(ctx context.Context, c repository.Claim) Outcome {
	switch c.Task.Kind {
	case "http":
		return r.HTTP.Execute(ctx, c)
	case "command":
		return r.Command.Execute(ctx, c)
	default:
		return Outcome{Classification: "permanent_failure", Detail: "unknown task kind"}
	}
}
func New(command bool) Registry {
	return Registry{HTTP: HTTP{Client: &http.Client{}}, Command: Command{Enabled: command}}
}
