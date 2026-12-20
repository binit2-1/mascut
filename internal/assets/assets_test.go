package assets

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

// fake serves canned API responses and a tiny file, so tests never hit the internet.
func fake(t *testing.T) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/images/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("license_type") != "commercial,modification" {
			t.Errorf("openverse search must ask for commercial,modification licenses")
		}
		w.Write([]byte(`{"results":[{"id":"abc","title":"Crab","url":"` + "http://" + r.Host + `/crab.jpg","creator":"Ana","license":"by","license_version":"4.0","foreign_landing_url":"https://flickr.com/x"}]}`))
	})
	mux.HandleFunc("/v1/gifs/search", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("api_key") != "k" {
			t.Errorf("giphy key not sent")
		}
		w.Write([]byte(`{"data":[{"id":"g1","title":"This is fine","url":"https://giphy.com/gifs/g1","username":"","images":{"original":{"mp4":"https://media.giphy.com/g1.mp4","url":"https://media.giphy.com/g1.gif"}}}]}`))
	})
	mux.HandleFunc("/crab.jpg", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("JPEGDATA")) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func provider(name, base, key string) *Provider {
	for _, p := range Providers {
		if p.Name == name {
			cp := *p
			cp.baseURL, cp.apiKey = base, key
			return &cp
		}
	}
	panic(name)
}

func TestOpenverseSearchAndAdd(t *testing.T) {
	srv := fake(t)
	res, err := provider("openverse", srv.URL, "").Search("crab", "", 3)
	if err != nil || len(res) != 1 {
		t.Fatalf("search: %v %v", res, err)
	}
	r := res[0]
	if r.Ref() != "openverse:abc" || r.License != "CC BY 4.0" || r.Author != "Ana" {
		t.Fatalf("bad result %+v", r)
	}
	lib, _ := Open(t.TempDir())
	e, err := lib.AddResult(r, AddOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if e.ID != "crab" || e.Source != "openverse" || e.Fetched == "" || !e.Verified() {
		t.Fatalf("bad entry %+v", e)
	}
	if b, _ := os.ReadFile(lib.Path(e)); string(b) != "JPEGDATA" {
		t.Fatal("file not cached locally")
	}
	// Manifest persists.
	again, _ := Open(lib.Dir)
	if _, ok := again.Get("crab"); !ok {
		t.Fatal("manifest not saved")
	}
}

func TestGiphyIsUnverifiedAndPrefersMP4(t *testing.T) {
	srv := fake(t)
	res, err := provider("giphy", srv.URL, "k").Search("fine", "", 1)
	if err != nil || len(res) != 1 {
		t.Fatalf("%v %v", res, err)
	}
	r := res[0]
	if r.Kind != "video" || !strings.HasSuffix(r.DownloadURL, ".mp4") || r.Author != "GIPHY" {
		t.Fatalf("bad giphy result %+v", r)
	}
	if (plan.Asset{License: r.License}).Verified() {
		t.Fatal("giphy content must count as unverified")
	}
}

func TestMissingKeyExplainsEnvVar(t *testing.T) {
	t.Setenv("PEXELS_API_KEY", "")
	if _, err := ProviderByName("pexels"); err == nil || !strings.Contains(err.Error(), "PEXELS_API_KEY") {
		t.Fatalf("want env var hint, got %v", err)
	}
}

func TestUserURLIsTaggedUnverified(t *testing.T) {
	srv := fake(t)
	lib, _ := Open(t.TempDir())
	e, err := lib.AddURL(srv.URL+"/crab.jpg", AddOptions{ID: "pasted"})
	if err != nil {
		t.Fatal(err)
	}
	if e.License != UserSuppliedLicense || e.Verified() || e.Source != "user-url" || e.Kind != "image" {
		t.Fatalf("bad entry %+v", e)
	}
	if _, err := lib.AddURL(srv.URL+"/crab.jpg", AddOptions{ID: "pasted"}); err == nil {
		t.Fatal("duplicate id should fail")
	}
}

func TestResolveFillsPlanProvenance(t *testing.T) {
	lib, _ := Open(t.TempDir())
	lib.Entries["logo"] = Entry{ID: "logo", Asset: plan.Asset{File: "files/logo.svg", Kind: "image", Source: "wikimedia", License: "CC BY 4.0"}}
	p := &plan.Plan{Beats: []plan.Beat{{Visual: plan.Visual{Type: "image", Asset: "logo"}}, {Visual: plan.Visual{Type: "clip", Asset: "nope"}}}}
	added, missing := lib.Resolve(p)
	if len(added) != 1 || len(missing) != 1 || missing[0] != "nope" {
		t.Fatalf("added %v missing %v", added, missing)
	}
	if got := p.Assets["logo"].File; got != filepath.Join(lib.Dir, "files/logo.svg") {
		t.Fatalf("file should be absolute, got %s", got)
	}
}

func TestMakeID(t *testing.T) {
	lib, _ := Open(t.TempDir())
	lib.Entries["this-is-fine"] = Entry{}
	if got := lib.MakeID("This is FINE!"); got != "this-is-fine-2" {
		t.Fatalf("got %s", got)
	}
}

func TestWikimediaSkipsNonVisualFiles(t *testing.T) {
	var r wmResponse
	json.Unmarshal([]byte(`{"query":{"pages":{"1":{"title":"File:a.pdf","imageinfo":[{"url":"u","mime":"application/pdf"}]},
		"2":{"title":"File:b.svg","imageinfo":[{"url":"u2","descriptionurl":"d","mime":"image/svg+xml","extmetadata":{"LicenseShortName":{"value":"CC BY 4.0"},"Artist":{"value":"<a>Ann</a>"}}}]}}}}`), &r)
	res, err := r.results()
	if err != nil || len(res) != 1 || res[0].ID != "File:b.svg" || res[0].Author != "Ann" || res[0].License != "CC BY 4.0" {
		t.Fatalf("got %+v %v", res, err)
	}
}
