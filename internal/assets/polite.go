package assets

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Free archives ask automated clients to go slowly. One request at a time per
// archive, with a pause between them, and a longer one when told to wait.
type lane struct {
	mu   sync.Mutex
	last time.Time
	gap  time.Duration
	shut time.Time // told to stay away until then
}

var lanes = map[string]*lane{
	"wikimedia.org": {gap: 700 * time.Millisecond},
	"openverse.org": {gap: time.Second},
}

func laneOf(host string) *lane {
	for name, l := range lanes {
		if host == name || strings.HasSuffix(host, "."+name) {
			return l
		}
	}
	return nil
}

// polite sends a request the way its host asks for.
func polite(c *http.Client, req *http.Request) (*http.Response, error) {
	l := laneOf(req.URL.Hostname())
	if l == nil {
		return c.Do(req)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if time.Now().Before(l.shut) {
		return nil, fmt.Errorf("%s asked us to wait until %s", req.URL.Hostname(), l.shut.Format("15:04"))
	}
	for try := 0; ; try++ {
		time.Sleep(time.Until(l.last.Add(l.gap)))
		resp, err := c.Do(req)
		l.last = time.Now()
		if err != nil || try == 3 || (resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable) {
			return resp, err
		}
		wait := time.Duration(5*(try+1)) * time.Second
		if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
			wait = time.Duration(s) * time.Second
		}
		if wait > time.Minute {
			l.shut = time.Now().Add(wait)
			return resp, nil
		}
		resp.Body.Close()
		time.Sleep(wait)
	}
}
