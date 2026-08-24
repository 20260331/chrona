package handlers

import (
	"context"
	"fmt"
	"github.com/chrona/chrona/internal/repository"
	"os/exec"
)

type Command struct{ Enabled bool }

func (h Command) Execute(ctx context.Context, claim repository.Claim) Outcome {
	if !h.Enabled {
		return Outcome{Classification: "permanent_failure", Detail: "command handler disabled"}
	}
	raw, ok := claim.Task.Payload["command"].([]any)
	if !ok || len(raw) == 0 {
		return Outcome{Classification: "permanent_failure", Detail: "invalid command payload"}
	}
	args := make([]string, len(raw))
	for i, v := range raw {
		args[i] = fmt.Sprint(v)
	}
	out, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return Outcome{Classification: "timeout", Detail: ctx.Err().Error(), Result: map[string]any{"output": string(out)}}
		}
		return Outcome{Classification: "permanent_failure", Detail: err.Error(), Result: map[string]any{"output": string(out)}}
	}
	return Outcome{Classification: "success", Result: map[string]any{"output": string(out)}}
}
