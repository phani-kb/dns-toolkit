package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// runCtx is the context every command runs under
var runCtx = context.Background()

// interruptContext returns a context canceled by the first SIGINT or SIGTERM
func interruptContext() (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ctx.Done()
		stop()
	}()
	return ctx, stop
}
