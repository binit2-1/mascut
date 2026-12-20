package compile

import (
	"bytes"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

// Handler serves the output over HTTP without writing it to disk: generated
// files from memory and copies straight from their source paths. Range
// requests work (http.ServeContent), so <video> can seek. Only paths in the
// output are served; anything else is 404.
func (o *Output) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if rel == "" {
			rel = "index.html"
		}
		w.Header().Set("Cache-Control", "no-store")
		if data, ok := o.Files[rel]; ok {
			http.ServeContent(w, r, rel, time.Time{}, bytes.NewReader(data))
			return
		}
		src, ok := o.Copies[rel]
		if !ok {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(src)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeContent(w, r, rel, st.ModTime(), f)
	})
}
