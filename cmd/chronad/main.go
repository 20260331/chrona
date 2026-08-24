package main

import (
	"fmt"
	"github.com/chrona/chrona/internal/app"
	"github.com/chrona/chrona/internal/platform/config"
	"os"
)

func main() {
	cfg := config.Load()
	var err error
	switch command() {
	case "serve":
		err = app.RunServer(cfg)
	case "migrate":
		err = app.Migrate(cfg)
	default:
		fmt.Fprintln(os.Stderr, "usage: chronad [serve|migrate]")
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "chronad:", err)
		os.Exit(1)
	}
}
func command() string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	return "serve"
}
