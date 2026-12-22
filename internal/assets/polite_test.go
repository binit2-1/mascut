package assets

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A source that asks for a longer wait is left alone at once, and says until when.
func TestPoliteStaysAway(t *testing.T) {
	asked := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer s.Close()
	old := lanes
	defer func() { lanes = old }()
	lanes = []*lane{newLane(1, time.Millisecond, "127.0.0.1")}
	c := &client{base: s.URL, http: s.Client()}
	for range 3 {
		var busy *Busy
		if err := c.getJSON("/", nil, nil, &struct{}{}); !errors.As(err, &busy) || time.Until(busy.Until) < 50*time.Second {
			t.Fatalf("got %v, want to be told to wait a minute", err)
		}
	}
	if asked != 1 {
		t.Fatalf("asked %d times, want 1", asked)
	}
}
