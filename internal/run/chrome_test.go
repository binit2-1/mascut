package run

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestChromeLeavesNothingBehind(t *testing.T) {
	c, err := StartChrome(320, 240)
	if err != nil {
		t.Skip("needs Chrome:", err)
	}
	dir := c.dir
	if err := c.Navigate("data:text/html,<h1>hi</h1>"); err != nil {
		t.Error(err)
	}
	time.Sleep(300 * time.Millisecond)
	c.Close()
	time.Sleep(500 * time.Millisecond)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("%s is still there", dir)
	}
	if out, err := exec.Command("pgrep", "-f", "user-data-dir="+dir).Output(); err == nil {
		t.Errorf("still running: %s", out)
	}
}
