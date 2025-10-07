package internal

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func SetupSignalHandler(parentCtx context.Context) context.Context {
	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()
	signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)

	go func() {
		select {
		case <-parentCtx.Done():
		case <-ctx.Done():
			cancel()
		}
	}()

	return ctx
}
