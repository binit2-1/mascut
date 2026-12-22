package gui

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/voice"
)

func TestFindMediaSaysWhatIsMissing(t *testing.T) {
	t.Setenv("GIPHY_API_KEY", "")
	t.Setenv("BRAVE_API_KEY", "")
	s := &Service{}
	f, err := s.FindMedia(context.Background(), "cat", "sticker", "")
	if err != nil || len(f.NoKey) != 1 || f.NoKey[0] != "Giphy" || len(f.Items) != 0 {
		t.Fatalf("%+v %v", f, err)
	}
	if f, err := s.FindMedia(context.Background(), "cat", "photo", "web"); err != nil || len(f.NoKey) != 1 {
		t.Fatalf("%+v %v", f, err)
	}
	for _, bad := range [][3]string{{" ", "photo", ""}, {"cat", "smell", ""}, {"cat", "video", "giphy"}, {"cat", "video", "web"}} {
		if _, err := s.FindMedia(context.Background(), bad[0], bad[1], bad[2]); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
	for kind, names := range findIn {
		for _, n := range names {
			if n == "web" {
				t.Errorf("%s searches the whole web without being asked", kind)
			}
		}
	}
}

func TestAddFoundPutsItOnTheVideo(t *testing.T) {
	var pic bytes.Buffer
	if err := png.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 64, 64))); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(pic.Bytes()) }))
	defer srv.Close()
	s, dir := setup(t)
	if err := s.SaveScript(dir, "First idea here. Second idea here."); err != nil { // gives the beats a time
		t.Fatal(err)
	}
	if _, err := s.AddFound(dir, srv.URL+"/a.png", 0, false); err == nil {
		t.Fatal("an address from the page must not be downloaded")
	}
	r := assets.Result{Provider: "test", ID: "1", Title: "Red crab", Kind: "image", DownloadURL: srv.URL + "/a.png", PageURL: "https://example.com/crab", Author: "Ana", License: "CC0"}
	s.found.items = map[string]assets.Result{r.Ref(): r}
	if s.FoundPage(r.Ref()) != r.PageURL || s.FoundPage("test:2") != "" {
		t.Fatal("wrong page")
	}
	if _, err := s.AddFound(dir, r.Ref(), 0.2, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFound(dir, r.Ref(), 0.3, true); err != nil {
		t.Fatal(err)
	}
	p, err := plan.Load(filepath.Join(dir, "plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	a, second := p.Assets["red-crab"], p.Assets["red-crab-2"]
	if a.Author != "Ana" || a.License != "CC0" || a.SourceURL != r.PageURL || second.File == a.File {
		t.Fatalf("assets %+v", p.Assets)
	}
	if _, err := os.Stat(filepath.Join(dir, a.File)); err != nil {
		t.Fatal(err)
	}
	shot, over := false, false
	for _, b := range p.Beats {
		for _, v := range b.Visuals() {
			shot = shot || v.Visual.Asset == "red-crab"
		}
		for _, o := range b.Overlays {
			over = over || o.Asset == "red-crab-2"
		}
	}
	if !shot || !over {
		t.Fatalf("not on the video: %+v", p.Beats)
	}
}

func TestVoiceIsRemembered(t *testing.T) {
	s := &Service{SettingsPath: filepath.Join(t.TempDir(), "gui.json")}
	c := voice.Choice{Engine: "sarvam", Voice: "ritu", Name: "Ritu", Language: "hi"}
	if err := s.SetVoice(c); err != nil || s.Settings().Voice != c {
		t.Fatalf("%+v %v", s.Settings().Voice, err)
	}
	if s.SetVoice(voice.Choice{Engine: "nobody"}) == nil {
		t.Fatal("unknown service")
	}
}
