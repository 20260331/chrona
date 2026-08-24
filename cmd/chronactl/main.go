package main

import (
	"fmt"
	"github.com/chrona/chrona/internal/cli"
	"os"
)

func main() {
	root, args := cli.Parse()
	if len(args) == 0 {
		cli.Usage()
		os.Exit(2)
	}
	if args[0] == "config" {
		if err := cli.Config(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "chronactl:", err)
			os.Exit(cli.ExitCode(err))
		}
		return
	}
	if root.Key == "" {
		fmt.Fprintln(os.Stderr, "chronactl: --api-key or CHRONA_API_KEY is required")
		os.Exit(2)
	}
	c := cli.Client{Endpoint: root.Endpoint, Key: root.Key}
	var err error
	switch args[0] {
	case "task":
		err = cli.Task(c, args[1:])
	case "run":
		err = cli.Run(c, args[1:])
	case "worker":
		err = cli.Worker(c, args[1:])
	case "audit":
		err = cli.Audit(c, args[1:])
	default:
		cli.Usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "chronactl:", err)
		os.Exit(cli.ExitCode(err))
	}
}
