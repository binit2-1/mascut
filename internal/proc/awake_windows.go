package proc

import (
	"runtime"
	"sync"

	"golang.org/x/sys/windows"
)

// StayAwake keeps the computer from falling asleep by itself until release is
// called. The screen may still go dark, and closing the lid or choosing sleep
// still works.
func StayAwake(string) (release func()) {
	done := make(chan struct{})
	go func() {
		// Windows ties the wish to the thread that made it.
		runtime.LockOSThread()
		set := windows.NewLazySystemDLL("kernel32.dll").NewProc("SetThreadExecutionState")
		const continuous, system = 0x80000000, 0x00000001
		_, _, _ = set.Call(continuous | system)
		<-done
		_, _, _ = set.Call(continuous)
		runtime.UnlockOSThread()
	}()
	return sync.OnceFunc(func() { close(done) })
}
