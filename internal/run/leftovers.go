package run

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/wrenlyte/mascut/internal/proc"
)

// inUse is a file in the folder of every hidden Chrome. Mascut keeps it locked
// as long as it needs that Chrome. The system ends the lock with the process,
// so a free one means that Mascut was killed and could not clean up.
const inUse = "mascut.lock"

// chromeDir makes the folder of a new Chrome and locks it.
func chromeDir() (dir string, lock *os.File, err error) {
	if dir, err = os.MkdirTemp("", "mascut-chrome-"); err != nil {
		return "", nil, err
	}
	file := filepath.Join(dir, inUse)
	if lock, err = os.OpenFile(file, os.O_CREATE|os.O_RDWR, 0o600); err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	for range 50 {
		busy, err := proc.TryLock(lock)
		if err == nil {
			return dir, lock, nil
		}
		if !busy {
			break
		}
		time.Sleep(10 * time.Millisecond) // another Mascut is just looking at it
	}
	// A disk without locks is no reason not to work. Without the file nobody
	// takes this Chrome for a leftover.
	lock.Close()
	os.Remove(file)
	return dir, nil, nil
}

// closeLeftovers ends the Chromes of a Mascut that was killed, for example
// because the memory was full, and removes their folders.
func closeLeftovers() {
	tmp := os.TempDir()
	all, _ := os.ReadDir(tmp)
	var wg sync.WaitGroup
	for _, e := range all {
		if e.IsDir() && strings.HasPrefix(e.Name(), "mascut-chrome-") {
			wg.Go(func() { closeLeftover(filepath.Join(tmp, e.Name())) })
		}
	}
	wg.Wait()
}

func closeLeftover(dir string) {
	lock, err := os.OpenFile(filepath.Join(dir, inUse), os.O_RDWR, 0)
	if err != nil {
		return
	}
	defer lock.Close()
	if _, err := proc.TryLock(lock); err != nil {
		return // somebody works with it
	}
	address, err := os.ReadFile(filepath.Join(dir, "DevToolsActivePort"))
	if err != nil {
		// Chrome writes its address soon after the start. Give it that time.
		if st, err := lock.Stat(); err != nil || time.Since(st.ModTime()) < time.Minute {
			return
		}
	} else if !endBrowser(string(address)) {
		return
	}
	lock.Close() // Windows removes no open file
	// Its last processes save their files after it hung up, and make the folder
	// again for that. It is done when the folder stays away.
	for away, end := 0, time.Now().Add(5*time.Second); away < 8 && time.Now().Before(end); away++ {
		if _, err := os.Lstat(dir); err == nil {
			_ = os.RemoveAll(dir)
			away = 0
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// endBrowser asks the Chrome at an address from DevToolsActivePort (a port and
// a path with a random name) to end, and reports whether it is gone. The name
// is why this can never reach another program that has the port by now.
func endBrowser(address string) (gone bool) {
	port, path, _ := strings.Cut(strings.TrimSpace(address), "\n")
	n, err := strconv.Atoi(strings.TrimSpace(port))
	if err != nil {
		return true
	}
	slow := func(err error) bool {
		var e net.Error
		return errors.As(err, &e) && e.Timeout()
	}
	d := websocket.Dialer{HandshakeTimeout: 2 * time.Second}
	conn, _, err := d.Dial(fmt.Sprintf("ws://127.0.0.1:%d%s", n, strings.TrimSpace(path)), nil)
	if err != nil {
		return !slow(err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	_ = conn.WriteJSON(map[string]any{"id": 1, "method": "Browser.close"})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return !slow(err)
		}
	}
}

// removeDir removes the folder of a Chrome, which may still write to it for a
// moment.
func removeDir(dir string) {
	for range 20 {
		if os.RemoveAll(dir) == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}
