package pipeline

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFetchModelCarriesOn(t *testing.T) {
	model := bytes.Repeat([]byte("whisper "), 5000)
	sum := fmt.Sprintf("%x", sha256.Sum256(model))
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Header.Get("Range"))
		http.ServeContent(w, r, "m.bin", time.Time{}, bytes.NewReader(model))
	}))
	defer srv.Close()
	for _, have := range []int{0, 1234, len(model)} {
		file := filepath.Join(t.TempDir(), "models", "m.bin")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file+".part", model[:have], 0o644); err != nil {
			t.Fatal(err)
		}
		if err := fetchModel(srv.URL, file, sum); err != nil {
			t.Fatalf("with %d bytes here already: %v", have, err)
		}
		if got, _ := os.ReadFile(file); !bytes.Equal(got, model) {
			t.Errorf("with %d bytes here already the file is wrong", have)
		}
	}
	if asked[0] != "" || asked[1] != "bytes=1234-" {
		t.Errorf("asked for %q", asked)
	}
	file := filepath.Join(t.TempDir(), "m.bin")
	if fetchModel(srv.URL, file, "another sum") == nil || fileExists(file) || fileExists(file+".part") {
		t.Error("a wrong file is refused and thrown away")
	}
}
