package proc

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSearchPath(t *testing.T) {
	sep := string(os.PathListSeparator)
	home := filepath.Join("home", "me")
	own := filepath.Join(home, ".local", "bin")
	if got := searchPath("a"+sep+"b", []string{"tools"}, home); got != strings.Join([]string{"tools", "a", "b", own}, sep) {
		t.Errorf("got %q", got)
	}
	if got := searchPath(own+sep+"a", nil, home); got != own+sep+"a" {
		t.Errorf("a folder that is there already is not added again: %q", got)
	}
}

// An app started from a menu has a short PATH, without what the installers of
// the agents wrote into the settings of the terminal.
func TestAgentDirs(t *testing.T) {
	home := t.TempDir()
	in := func(p ...string) string { return filepath.Join(append([]string{home}, p...)...) }
	oc, old, new := in(".opencode", "bin"), in(".nvm", "versions", "node", "v9.11.2", "bin"), in(".nvm", "versions", "node", "v22.19.0", "bin")
	for _, d := range []string{oc, old, new} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	sep := string(os.PathListSeparator)
	if got, want := searchPath("a", nil, home), strings.Join([]string{"a", in(".local", "bin"), oc, new, old}, sep); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestAliveAndLock(t *testing.T) {
	if !Alive(os.Getpid()) {
		t.Error("this process is running")
	}
	cmd := Command(os.Args[0], "-test.run=^$")
	Family(cmd)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if Alive(cmd.Process.Pid) {
		t.Error("a process that ended is not running")
	}
	file := filepath.Join(t.TempDir(), "lock")
	a, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := os.OpenFile(file, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if busy, err := TryLock(a); busy || err != nil {
		t.Fatal(busy, err)
	}
	if busy, err := TryLock(b); !busy || err == nil {
		t.Error("the second lock has to wait", busy, err)
	}
	a.Close()
	if busy, err := TryLock(b); busy || err != nil {
		t.Error("free again after the first is closed", busy, err)
	}
}

func TestFileURL(t *testing.T) {
	want := map[string]string{"/tmp/a b#1.html": "file:///tmp/a%20b%231.html"}
	if runtime.GOOS == "windows" {
		want = map[string]string{`C:\Users\a b\p.html`: "file:///C:/Users/a%20b/p.html"}
	}
	for in, out := range want {
		if got := FileURL(in); got != out {
			t.Errorf("%s: %s", in, got)
		}
	}
}
