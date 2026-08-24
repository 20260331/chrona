package cli

import (
	"encoding/json"
	"fmt"
	"github.com/chrona/chrona/internal/domain"
	"os"
)

func Task(c Client, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("task command required")
	}
	switch args[0] {
	case "list":
		var out any
		err := c.Do("GET", "/api/v1/tasks", nil, &out)
		if err == nil {
			err = Print(out)
		}
		return err
	case "get":
		if len(args) < 2 {
			return fmt.Errorf("task get ID")
		}
		var out any
		err := c.Do("GET", "/api/v1/tasks/"+args[1], nil, &out)
		if err == nil {
			err = Print(out)
		}
		return err
	case "create":
		if len(args) < 2 {
			return fmt.Errorf("task create FILE")
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var task domain.Task
		if err = json.Unmarshal(raw, &task); err != nil {
			return err
		}
		var out any
		err = c.Do("POST", "/api/v1/tasks", task, &out)
		if err == nil {
			err = Print(out)
		}
		return err
	case "update":
		if len(args) < 4 {
			return fmt.Errorf("task update ID FILE VERSION")
		}
		var version int64
		if _, err := fmt.Sscan(args[3], &version); err != nil {
			return fmt.Errorf("invalid version: %w", err)
		}
		return UpdateTask(c, args[1], args[2], version)
	case "delete":
		if len(args) < 2 {
			return fmt.Errorf("task delete ID")
		}
		return DeleteTask(c, args[1], len(args) > 2 && args[2] == "--cancel-pending")
	case "enable", "disable":
		if len(args) < 2 {
			return fmt.Errorf("task %s ID", args[0])
		}
		var out any
		err := c.Do("POST", "/api/v1/tasks/"+args[1]+":"+args[0], nil, &out)
		if err == nil {
			err = Print(out)
		}
		return err
	case "trigger":
		if len(args) < 2 {
			return fmt.Errorf("task trigger ID")
		}
		var out any
		path := "/api/v1/tasks/" + args[1] + ":trigger"
		if len(args) > 2 && args[2] == "--force" {
			path += "?force=true"
		}
		err := c.Do("POST", path, nil, &out)
		if err == nil {
			err = Print(out)
		}
		return err
	}
	return fmt.Errorf("unknown task command")
}
