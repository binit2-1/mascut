package assets

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// Sounds and songs from free sources. Only licences that suit any video are
// asked for: CC0, public domain and CC BY (with credit). ShareAlike,
// non-commercial and no-derivatives songs would limit the person's video.

type ovAudio struct {
	ovImage
	Duration float64 `json:"duration"` // milliseconds
	Category string  `json:"category"`
}

func (o ovAudio) audio() Result {
	r := o.result()
	r.ID = "audio/" + o.ID
	r.Kind, r.PreviewURL, r.Seconds = "audio", o.URL, o.Duration/1000
	return r
}

// openverseAudio searches Freesound, Jamendo and Wikimedia through Openverse.
// kind is "sound" or "music".
func openverseAudio(c *client, q, kind string, n int) ([]Result, error) {
	v := url.Values{"q": {q}, "page_size": {fmt.Sprint(min(n, 20))}, "license": {"cc0,pdm,by"}}
	if kind == "music" {
		v.Set("category", "music")
	} else {
		v.Set("length", "shortest,short")
	}
	var r struct{ Results []ovAudio }
	err := c.getJSON("/v1/audio/", v, nil, &r)
	var out []Result
	for _, o := range r.Results {
		out = append(out, o.audio())
	}
	return out, err
}

// SearchAudio asks the free sources one after the other for a sound effect
// ("sound") or a song ("music"). It returns what it found and which sources
// did not answer.
func SearchAudio(q, kind string, n int) (out []Result, failed []error) {
	for _, name := range []string{"openverse", "wikimedia"} {
		p, err := ProviderByName(name)
		if err != nil {
			continue
		}
		rs, err := p.Search(q, kind, 20)
		if err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", name, err))
			continue
		}
		for _, r := range rs {
			long := r.Seconds > 45
			if r.Kind != "audio" || !AnyVideo(r.License) || r.Seconds > 0 && (kind == "music") != long || r.Seconds > 900 {
				continue
			}
			out = append(out, r)
		}
	}
	return out[:min(n, len(out))], failed
}

// AnyVideo reports whether a licence allows a file in any video, also a
// monetised one, at most with a credit line.
func AnyVideo(license string) bool {
	l := " " + strings.NewReplacer("-", " ", "_", " ").Replace(strings.ToUpper(license)) + " "
	for _, no := range []string{" NC ", " ND ", " SA ", " NONCOMMERCIAL ", " NODERIVATIVES ", " SHAREALIKE "} {
		if strings.Contains(l, no) {
			return false
		}
	}
	return strings.HasPrefix(l, " CC0") || strings.HasPrefix(l, " CC BY") || strings.Contains(l, "PUBLIC DOMAIN") || strings.HasPrefix(l, " PDM")
}

// Fetch downloads a result into a temporary file, for the caller to remove.
func Fetch(r Result) (string, error) {
	f, err := os.CreateTemp("", "mascut-*"+extFromURL(r.DownloadURL, r.Kind))
	if err != nil {
		return "", err
	}
	f.Close()
	if err := download(r.DownloadURL, f.Name()); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
