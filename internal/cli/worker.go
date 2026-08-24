package cli

import "fmt"

func Worker(c Client, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("worker command required")
	}
	path := "/api/v1/workers"
	method := "GET"
	if args[0] != "list" {
		if len(args) < 2 {
			return fmt.Errorf("worker action ID")
		}
		method = "POST"
		path += "/" + args[1] + ":" + args[0]
	}
	var out any
	err := c.Do(method, path, nil, &out)
	if err == nil {
		err = Print(out)
	}
	return err
}
