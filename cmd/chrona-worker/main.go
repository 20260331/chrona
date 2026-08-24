package main

import (
	"fmt"
	"github.com/chrona/chrona/internal/app"
	"github.com/chrona/chrona/internal/platform/config"
	"os"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] != "run" {
		fmt.Fprintln(os.Stderr, "usage: chrona-worker run")
		os.Exit(2)
	}
	if err := app.RunWorker(config.Load()); err != nil {
		fmt.Fprintln(os.Stderr, "chrona-worker:", err)
		os.Exit(1)
	}
}
