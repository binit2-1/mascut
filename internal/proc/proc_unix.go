//go:build unix

package proc

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func quiet(*exec.Cmd) {}

// Family makes cmd the head of its own group, so StopFamily ends the
// programs it starts too.
func Family(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// StopFamily ends a program started with Family and everything it started.
func StopFamily(p *os.Process) { _ = syscall.Kill(-p.Pid, syscall.SIGKILL) }

// Alive reports whether a process is still running.
func Alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// TryLock locks f for this process. busy means that another one holds it.
func TryLock(f *os.File) (busy bool, err error) {
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	return errors.Is(err, syscall.EWOULDBLOCK), err
}
