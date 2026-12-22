package assets

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
)

var png = "\x89PNG\r\n\x1a\n" + strings.Repeat("x", 100)

func TestWebSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/res/v1/images/search" || r.Header.Get("X-Subscription-Token") != "sekrit" || r.URL.Query().Get("safesearch") != "strict" {
			t.Errorf("request %s %v", r.URL, r.Header)
		}
		if r.URL.Query().Get("q") == "bad" {
			w.WriteHeader(422)
			w.Write([]byte("sekrit"))
			return
		}
		w.Write([]byte(`{"results":[{"title":"Go gopher","url":"https://blog.example/go","source":"blog.example","thumbnail":{"src":"https://imgs.search.brave.com/t"},"properties":{"url":"https://blog.example/g.png"}},{"title":"no file"}]}`))
	}))
	defer srv.Close()
	p := provider("web", srv.URL, "sekrit")
	rs, err := p.Search("gopher", "", 5)
	if err != nil || len(rs) != 1 || rs[0].PreviewURL == "" || rs[0].DownloadURL != "https://blog.example/g.png" {
		t.Fatalf("%+v %v", rs, err)
	}
	if e := (Entry{}); true {
		e.License = rs[0].License
		if e.Verified() {
			t.Fatal("a picture from the web must count as unverified")
		}
	}
	if _, err := p.Search("bad", "", 5); err == nil || strings.Contains(err.Error(), "sekrit") {
		t.Fatalf("got %v", err)
	}
	if _, err := p.Search("x", "video", 5); err == nil {
		t.Fatal("only pictures")
	}
}

func TestWebPictureIsChecked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok": // no extension, and a wrong type in the header
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte(png))
		case "/page":
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte("<html><script>alert(1)</script></html>"))
		case "/big":
			w.Write([]byte(png + strings.Repeat("x", maxWebPicture)))
		default:
			w.WriteHeader(403)
		}
	}))
	defer srv.Close()
	if _, ext, err := webPicture(srv.Client(), srv.URL+"/ok"); err != nil || ext != ".png" {
		t.Fatalf("%q %v", ext, err)
	}
	for path, want := range map[string]string{"/page": "not a picture", "/big": "over 40 MB", "/no": "does not let"} {
		if _, _, err := webPicture(srv.Client(), srv.URL+path); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", path, err, want)
		}
	}
	if _, _, err := webPicture(srv.Client(), "file:///etc/passwd"); err == nil {
		t.Error("only http addresses")
	}

	// The real client never reaches this computer, and leaves nothing behind.
	l, _ := Open(t.TempDir())
	_, err := l.AddResult(Result{Provider: "web", ID: "a", Title: "a", DownloadURL: srv.URL + "/ok"}, AddOptions{})
	if err == nil || !strings.Contains(err.Error(), "public internet") {
		t.Fatalf("got %v", err)
	}
	if fs, _ := os.ReadDir(l.Dir + "/files"); len(fs) != 0 || len(l.Entries) != 0 {
		t.Fatal("a refused picture was kept")
	}
}

func TestPublicAddresses(t *testing.T) {
	for a, want := range map[string]bool{"1.1.1.1": true, "2606:4700::1111": true, "127.0.0.1": false, "10.0.0.8": false, "192.168.1.1": false,
		"169.254.169.254": false, "100.64.0.1": false, "::1": false, "fd00::1": false, "0.0.0.0": false} {
		if public(netip.MustParseAddr(a)) != want {
			t.Errorf("%s: public = %v", a, !want)
		}
	}
}
