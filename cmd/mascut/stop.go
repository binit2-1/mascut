package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// stoppable is a context that ends when Mascut is asked to stop: Ctrl+C, a
// stop from another program, or a closed terminal. The work then closes its
// Chromes and removes its half-made files, which nobody else would do. A
// second request ends Mascut at once.
func stoppable() (context.Context, context.CancelFunc) {
	signals := []os.Signal{os.Interrupt, syscall.SIGTERM}
	if !signal.Ignored(syscall.SIGHUP) { // nohup asks to go on
		signals = append(signals, syscall.SIGHUP)
	}
	ctx, stop := signal.NotifyContext(context.Background(), signals...)
	context.AfterFunc(ctx, stop)
	return ctx, stop
}
