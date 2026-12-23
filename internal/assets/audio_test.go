package assets

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenverseAudio(t *testing.T) {
	var asked string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.String()
		w.Write([]byte(`{"results":[{"id":"a1","title":"Boing","url":"https://x.org/a.mp3","creator":"Ann","license":"by","license_version":"4.0","foreign_landing_url":"https://x.org/a","duration":900,"category":"sound_effect"}]}`))
	}))
	defer s.Close()
	p := *Providers[0]
	p.baseURL = s.URL
	rs, err := p.Search("boing", "sound", 5)
	if err != nil || len(rs) != 1 {
		t.Fatal(rs, err)
	}
	r := rs[0]
	if r.Ref() != "openverse:audio/a1" || r.Kind != "audio" || r.Seconds != 0.9 || r.License != "CC BY 4.0" || !strings.Contains(asked, "/v1/audio/") || strings.Contains(asked, "sa") {
		t.Errorf("%+v from %s", r, asked)
	}
}

func TestLicencesForAnyVideo(t *testing.T) {
	for l, want := range map[string]bool{"CC0": true, "CC BY 3.0": true, "Public domain": true, "PDM": true, "CC-BY-4.0": true,
		"CC BY-SA 4.0": false, "CC BY-NC 4.0": false, "CC BY-ND 2.0": false, "": false, "Pixabay": false, "GFDL": false} {
		if AnyVideo(l) != want {
			t.Errorf("%q: %v", l, !want)
		}
	}
}
