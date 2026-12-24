//go:build unix

package main

import (
	"syscall"
	"testing"
	"time"
)

func TestAStopRequestEndsTheWork(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		ctx, stop := stoppable()
		if err := syscall.Kill(syscall.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
			t.Errorf("%v did not end the work", sig)
		}
		stop()
	}
}
