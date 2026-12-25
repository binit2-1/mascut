package run

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Not a test: the Mascut that TestKilledMascut kills.
func TestHelperChrome(t *testing.T) {
	if os.Getenv("MASCUT_TEST_HELPER") == "" {
		t.Skip("only for TestKilledMascut")
	}
	c, err := StartChrome(320, 240)
	if err != nil {
		os.Stdout.WriteString("\nnone " + err.Error() + "\n")
		os.Exit(0)
	}
	os.Stdout.WriteString("\ndir " + c.dir + "\n")
	time.Sleep(time.Minute)
}

func running(dir string) bool {
	return exec.Command("pgrep", "-f", "user-data-dir="+dir).Run() == nil
}

func TestKilledMascut(t *testing.T) {
	if _, err := exec.LookPath("pgrep"); err != nil {
		t.Skip("needs pgrep")
	}
	t.Setenv("TMPDIR", t.TempDir())
	helper := exec.Command(os.Args[0], "-test.run=^TestHelperChrome$")
	helper.Env = append(os.Environ(), "MASCUT_TEST_HELPER=1")
	out, err := helper.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	defer helper.Process.Kill()
	dir := ""
	for sc := bufio.NewScanner(out); dir == "" && sc.Scan(); {
		if why, ok := strings.CutPrefix(sc.Text(), "none "); ok {
			t.Skip("needs Chrome:", why)
		}
		dir, _ = strings.CutPrefix(sc.Text(), "dir ")
		if !strings.HasPrefix(sc.Text(), "dir ") {
			dir = ""
		}
	}
	defer exec.Command("pkill", "-9", "-f", "user-data-dir="+dir).Run()

	closeLeftovers()
	if !running(dir) {
		t.Fatal("a Chrome in use was ended")
	}

	helper.Process.Kill() // what the system does when the memory is full
	helper.Wait()
	if !running(dir) {
		t.Fatal("this Chrome should have stayed behind")
	}

	// The next Mascut cleans up before it starts its own.
	c, err := StartChrome(320, 240)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	time.Sleep(500 * time.Millisecond)
	if running(dir) {
		t.Error("the old Chrome still runs")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("its folder is still there")
	}
	if _, err := c.Eval("1+1"); err != nil {
		t.Error("the new Chrome:", err)
	}
}

func TestLeftoverFolders(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp) // its name on Windows
	past := time.Now().Add(-time.Hour)
	folder := func(name, address string, lock, old bool) {
		dir := filepath.Join(tmp, name)
		os.Mkdir(dir, 0o700)
		if lock {
			os.WriteFile(filepath.Join(dir, inUse), nil, 0o600)
			if old {
				os.Chtimes(filepath.Join(dir, inUse), past, past)
			}
		}
		if address != "" {
			os.WriteFile(filepath.Join(dir, "DevToolsActivePort"), []byte(address), 0o600)
		}
	}
	folder("mascut-chrome-ended", "1\n/devtools/browser/x", true, false) // nothing answers there
	folder("mascut-chrome-never-started", "", true, true)
	folder("mascut-chrome-starting", "", true, false)
	folder("mascut-chrome-older-version", "", false, false)
	folder("mascut-draft-1", "", true, true)
	closeLeftovers()
	var left []string
	all, _ := os.ReadDir(tmp)
	for _, e := range all {
		left = append(left, e.Name())
	}
	if got := strings.Join(left, " "); got != "mascut-chrome-older-version mascut-chrome-starting mascut-draft-1" {
		t.Error(got)
	}
}
