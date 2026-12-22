package assets

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Free archives ask automated clients to go slowly: few requests at a time,
// with a pause between them, and to stay away for a while when told to wait.
// Ready-made pictures come from other machines than searches, so they have a
// lane of their own with two places.
type lane struct {
	hosts []string // the host itself or the end of its name
	slots chan struct{}
	gap   time.Duration

	mu   sync.Mutex
	next time.Time
	shut time.Time // stay away until then
}

func newLane(slots int, gap time.Duration, hosts ...string) *lane {
	return &lane{hosts: hosts, slots: make(chan struct{}, slots), gap: gap}
}

// The first lane that fits is used.
var lanes = []*lane{
	newLane(2, 250*time.Millisecond, "upload.wikimedia.org", "thumb.wikimedia.org"),
	newLane(1, time.Second, "wikimedia.org", "wikipedia.org"),
	newLane(1, time.Second, "openverse.org"),
}

func laneOf(host string) *lane {
	for _, l := range lanes {
		for _, h := range l.hosts {
			if host == h || strings.HasSuffix(host, "."+h) {
				return l
			}
		}
	}
	return nil
}

func (l *lane) closed() (time.Time, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.shut, time.Now().Before(l.shut)
}

func (l *lane) close(d time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if t := time.Now().Add(d); t.After(l.shut) {
		l.shut = t
	}
}

// turn waits for this request's place in the line.
func (l *lane) turn() {
	l.mu.Lock()
	at := l.next
	if now := time.Now(); at.Before(now) {
		at = now
	}
	l.next = at.Add(l.gap)
	l.mu.Unlock()
	time.Sleep(time.Until(at))
}

// Busy is a source asking to be left alone until a certain time.
type Busy struct {
	Host  string
	Until time.Time
}

func (b *Busy) Error() string {
	return fmt.Sprintf("%s asked us to wait until %s", b.Host, b.Until.Format("Jan 2 15:04:05"))
}

// polite sends a request the way its host asks for. A refusal is retried once
// after a short wait. After that the host is left alone for a while and
// callers go on with another source, instead of all waiting for this one.
func polite(c *http.Client, req *http.Request) (*http.Response, error) {
	l := laneOf(req.URL.Hostname())
	if l == nil {
		return c.Do(req)
	}
	l.slots <- struct{}{}
	defer func() { <-l.slots }()
	for try := 0; ; try++ {
		if until, shut := l.closed(); shut {
			return nil, &Busy{req.URL.Hostname(), until}
		}
		l.turn()
		resp, err := c.Do(req)
		if err != nil || resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable {
			return resp, err
		}
		wait := 4 * time.Second
		if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
			wait = time.Duration(s) * time.Second
		}
		if try > 0 || wait > 8*time.Second {
			resp.Body.Close()
			l.close(max(wait, 45*time.Second))
			until, _ := l.closed()
			return nil, &Busy{req.URL.Hostname(), until}
		}
		resp.Body.Close()
		time.Sleep(wait)
	}
}
