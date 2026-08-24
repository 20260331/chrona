package cli

import (
	"flag"
	"fmt"
	"os"
)

type Root struct{ Endpoint, Key, Output string }

func Parse() (*Root, []string) {
	r := &Root{}
	f := flag.NewFlagSet("chronactl", flag.ExitOnError)
	f.StringVar(&r.Endpoint, "endpoint", env("CHRONA_ENDPOINT", "http://127.0.0.1:8080"), "server endpoint")
	f.StringVar(&r.Key, "api-key", env("CHRONA_API_KEY", ""), "API key")
	f.StringVar(&r.Output, "output", "json", "json|table")
	_ = f.Parse(os.Args[1:])
	return r, f.Args()
}
func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
func Usage() {
	fmt.Fprintln(os.Stderr, "chronactl task|run|worker commands; use --endpoint and --api-key")
}
