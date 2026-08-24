package cli

import (
	"fmt"
	"time"
)

func Run(c Client, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("run command required")
	}
	var path string
	method := "GET"
	switch args[0] {
	case "list":
		path = "/api/v1/runs"
	case "get":
		if len(args) < 2 {
			return fmt.Errorf("run get ID")
		}
		path = "/api/v1/runs/" + args[1]
	case "events", "logs":
		if len(args) < 2 {
			return fmt.Errorf("run %s ID", args[0])
		}
		path = "/api/v1/runs/" + args[1] + "/" + args[0]
	case "watch":
		if len(args) < 2 {
			return fmt.Errorf("run watch ID")
		}
		return WatchRun(c, args[1], 2*time.Second)
	case "follow":
		if len(args) < 2 {
			return fmt.Errorf("run follow ID")
		}
		return FollowLogs(c, args[1], 2*time.Second)
	case "cancel", "retry", "requeue":
		if len(args) < 2 {
			return fmt.Errorf("run %s ID", args[0])
		}
		method = "POST"
		path = "/api/v1/runs/" + args[1] + ":" + args[0]
	default:
		return fmt.Errorf("unknown run command")
	}
	var out any
	err := c.Do(method, path, nil, &out)
	if err == nil {
		err = Print(out)
	}
	return err
}
