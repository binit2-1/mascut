package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func init() {
	register("path", "<add|remove>  let every terminal find mascut (the installer does this)", cmdPath)
}

// cmdPath changes only Mascut's own folder in the user's PATH. An installer
// script would cut off a long PATH.
func cmdPath(args []string) error {
	if len(args) != 1 || args[0] != "add" && args[0] != "remove" {
		return errors.New("usage: mascut path <add|remove>")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	old, kind, err := k.GetStringValue("Path")
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	now := changePath(old, filepath.Dir(exe), args[0] == "add")
	if now == old {
		return nil
	}
	if kind == registry.SZ {
		err = k.SetStringValue("Path", now)
	} else {
		err = k.SetExpandStringValue("Path", now)
	}
	if err != nil {
		return err
	}
	// Tell the desktop, so terminals opened from now on know it.
	what, _ := windows.UTF16PtrFromString("Environment")
	const broadcast, settingChange, abortIfHung = 0xffff, 0x001a, 0x0002
	_, _, _ = windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW").Call(
		broadcast, settingChange, 0, uintptr(unsafe.Pointer(what)), abortIfHung, 2000, 0)
	return nil
}

func changePath(path, dir string, add bool) string {
	dirs := strings.Split(path, ";")
	has := slices.ContainsFunc(dirs, func(d string) bool { return strings.EqualFold(strings.TrimRight(d, `\`), dir) })
	switch {
	case add && has, !add && !has:
		return path
	case add && path == "":
		return dir
	case add:
		return strings.TrimRight(path, ";") + ";" + dir
	}
	return strings.Join(slices.DeleteFunc(dirs, func(d string) bool { return strings.EqualFold(strings.TrimRight(d, `\`), dir) }), ";")
}
