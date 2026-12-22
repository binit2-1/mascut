package main

import (
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// BenchMode reports whether the app was started by scripts/bench/run.sh.
//
// The window stays on top for the test: a covered window draws no frames.
func (a *App) BenchMode() bool {
	on := os.Getenv("MASCUT_BENCH") != ""
	if on {
		runtime.WindowShow(a.ctx)
		runtime.WindowSetAlwaysOnTop(a.ctx, true)
	}
	return on
}

// BenchReport saves the speed test's numbers and closes the app. It does
// nothing outside a speed test.
func (a *App) BenchReport(report string) error {
	path := os.Getenv("MASCUT_BENCH")
	if path == "" {
		return nil
	}
	err := os.WriteFile(path, []byte(report), 0o644)
	runtime.Quit(a.ctx)
	return err
}

// BenchStage prints the speed test's progress, so a stall is easy to place.
func (a *App) BenchStage(stage string) {
	if os.Getenv("MASCUT_BENCH") != "" {
		println("bench: " + stage)
	}
}
