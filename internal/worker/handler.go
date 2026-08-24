package worker

import (
	"context"
	"github.com/chrona/chrona/internal/repository"
)

type Outcome struct {
	Classification string
	Detail         string
	Result         map[string]any
}
type Handler interface {
	Execute(context.Context, repository.Claim) Outcome
}
