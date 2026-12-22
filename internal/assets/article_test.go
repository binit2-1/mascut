package assets

import (
	"context"
	"errors"
	"testing"
)

func TestPageProblems(t *testing.T) {
	ok := pageInfo{Host: "a.com", Title: "S&P cuts chip maker", H1: "S&P cuts chip maker", Text: "Long story", Length: 5000, Status: 200}
	if err := ok.problem(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*pageInfo){
		"captcha": func(p *pageInfo) { p.Title = "Just a moment..." },
		"refused": func(p *pageInfo) { p.Status = 401 },
		"robot":   func(p *pageInfo) { p.Length, p.Text = 300, "Please verify you are human to go on" },
		"empty":   func(p *pageInfo) { p.Length = 10 },
	} {
		p := ok
		change(&p)
		if b := (*Blocked)(nil); !errors.As(p.problem(), &b) {
			t.Errorf("%s: %v", name, p.problem())
		}
	}
	gone := ok
	gone.Status = 404
	if b := (*Blocked)(nil); gone.problem() == nil || errors.As(gone.problem(), &b) {
		t.Errorf("a missing page is not a blocked one: %v", gone.problem())
	}
	// An article about captchas is still an article.
	about := ok
	about.Text = "The captcha turns 25"
	if about.problem() != nil {
		t.Error(about.problem())
	}
}

func TestHeadline(t *testing.T) {
	for want, p := range map[string]pageInfo{
		"Rust wins again":              {H1: "News", OG: "Rust wins again | The Site", Site: "The Site"},
		"A long real headline - today": {H1: "A long real headline - today", OG: "Short", Site: "The Site"},
	} {
		if got := p.headline(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestArticleStaysOnThePublicInternet(t *testing.T) {
	for _, u := range []string{"http://127.0.0.1:9222/json", "http://192.168.1.1/", "file:///etc/passwd", "http://[::1]/"} {
		if _, err := publicPage(context.Background(), u); err == nil {
			t.Errorf("%s was allowed", u)
		}
	}
}

func TestIsPost(t *testing.T) {
	if !IsPost("https://x.com/a/status/12") || IsPost("https://x.com/a") || IsPost("https://notx.com/a/status/12") {
		t.Error("wrong")
	}
}
