package news

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLatestMergesNewestFirst(t *testing.T) {
	now := time.Now().UTC()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hn" {
			fmt.Fprintf(w, `{"hits":[{"title":"Chip maker cut to AA","url":"https://www.reuters.com/x","created_at_i":%d},{"title":"Ask HN","url":""}]}`, now.Add(-2*time.Hour).Unix())
			return
		}
		if q := r.URL.Query().Get("query"); q != "nvidia rating sourcelang:english" {
			t.Errorf("query %q", q)
		}
		fmt.Fprintf(w, `{"articles":[{"url":"https://a.com/1","title":"Stocks end 4 - day streak , again","domain":"a.com","seendate":%q},{"url":"https://b.com/1","title":"Stocks end 4-day streak, again","domain":"b.com","seendate":%q}]}`,
			now.Add(-3*time.Hour).Format("20060102T150405Z"), now.Add(-4*time.Hour).Format("20060102T150405Z"))
	}))
	defer s.Close()
	g, h := gdelt, hackerNews
	gdelt, hackerNews = s.URL+"/gdelt", s.URL+"/hn"
	defer func() { gdelt, hackerNews = g, h }()
	got, err := Latest(context.Background(), `"nvidia" (rating)`, 24)
	if err != nil || len(got) != 2 {
		t.Fatalf("%v %+v", err, got)
	}
	if got[0].Outlet != "reuters.com" || got[0].Age(now) != "2 hours ago" || got[1].Title != "Stocks end 4-day streak, again" {
		t.Fatalf("%+v", got)
	}
}

func TestSameHeadline(t *testing.T) {
	real := "S&P downgrades Nvidia by one notch amid governance concerns, export scrutiny"
	for text, want := range map[string]bool{
		"S&P downgrades Nvidia by one notch amid governance concerns": true,
		real + " | Reuters":                 true,
		"Nvidia CEO resigns amid scandal":   false,
		"Nvidia":                            false,
		"S&P upgrades Intel after chip win": false,
	} {
		if Same(text, real) != want {
			t.Errorf("%q: want %v", text, want)
		}
	}
}
