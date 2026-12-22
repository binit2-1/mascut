package gui

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
)

// The web view on Linux (WebKitGTK) cannot stream <audio> and <video> from
// the app's own wails:// scheme, so narration and clips would not play in
// the preview. MediaBase serves the same preview bundle over plain HTTP on a
// loopback port instead, under a random path that only this app knows.
type mediaServer struct {
	once sync.Once
	base string
	err  error
}

// MediaBase returns the URL prefix ("http://127.0.0.1:PORT/TOKEN/studio/")
// the preview loads its media from. The server starts on first use.
func (s *Service) MediaBase() (string, error) {
	m := &s.media
	m.once.Do(func() {
		buf := make([]byte, 16)
		if _, err := rand.Read(buf); err != nil {
			m.err = err
			return
		}
		token := "/" + hex.EncodeToString(buf)
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			m.err = err
			return
		}
		studio := s.Handler()
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rest, ok := strings.CutPrefix(r.URL.Path, token)
			if !ok {
				http.NotFound(w, r)
				return
			}
			// Fonts load through FontFace, which needs CORS from another origin.
			w.Header().Set("Access-Control-Allow-Origin", "*")
			if name, ok := strings.CutPrefix(rest, "/voices/"); ok {
				http.ServeFile(w, r, filepath.Join(voiceSamples(), filepath.Base(name)))
				return
			}
			r2 := r.Clone(r.Context())
			r2.URL.Path = rest
			studio.ServeHTTP(w, r2)
		})
		go func() { _ = http.Serve(ln, h) }()
		m.base = "http://" + ln.Addr().String() + token + "/studio/"
	})
	return m.base, m.err
}
