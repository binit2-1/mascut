//go:build !linux && !windows

package proc

// StayAwake does nothing here yet.
func StayAwake(string) (release func()) { return func() {} }
