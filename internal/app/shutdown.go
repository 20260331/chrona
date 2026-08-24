package app

import "context"

func Shutdown(ctx context.Context, close func() error) error { return close() }
