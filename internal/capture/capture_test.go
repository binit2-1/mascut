package capture

import (
	"context"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/run"
)

func TestParse(t *testing.T) {
	steps, err := Parse(`wait 1.5; click "Sign in; now"`, "type \"me@example.com\" into 'E-mail'\nscroll 600\nscroll to bottom", `point at #price`, `mark "It’s about time"`, "press Enter", "shot", `click at "30,40"`, `type "2+2"`)
	if err != nil {
		t.Fatal(err)
	}
	want := []Step{{Do: "wait", Num: 1.5}, {Do: "click", Target: "Sign in; now"}, {Do: "type", Text: "me@example.com", Target: "E-mail"}, {Do: "scroll", Num: 600},
		{Do: "scroll", Target: "bottom"}, {Do: "point", Target: "#price"}, {Do: "mark", Target: "It’s about time"}, {Do: "press", Text: "enter"}, {Do: "shot"}, {Do: "click", Target: "30,40"}, {Do: "type", Text: "2+2"}}
	if fmt.Sprint(steps) != fmt.Sprint(want) {
		t.Errorf("got  %v\nwant %v", steps, want)
	}
	for _, bad := range []string{"wait 900", "dance", "press F5", "click", "type hello"} {
		if s, err := Parse(bad); err == nil {
			t.Errorf("%q was read as %v", bad, s)
		}
	}
}

const site = `<!doctype html><title>Shop</title><body style="margin:0;font:22px sans-serif"><h1>My shop</h1>
<div id=box style="width:80px;height:80px;background:red;animation:m 1s linear infinite"></div><style>@keyframes m{to{transform:translateX(600px)}}</style>
<select id=size onchange="out.textContent='Size '+value"><option value=s>Small<option value=l>Large</select><label for=mail>E-mail</label><input id=mail><button onclick="out.textContent='Hello '+mail.value">Greet me</button><p id=out></p>
<div style="height:1800px"></div><h2>Pricing</h2><a href="/two" target=_blank>Next page</a><div style="height:900px"></div>`

func TestFilm(t *testing.T) {
	if _, err := run.FindChrome(); err != nil {
		t.Skip(err)
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/two" {
			fmt.Fprint(w, `<title>Second</title><h1>The second page</h1>`)
			return
		}
		fmt.Fprint(w, site)
	}))
	defer s.Close()
	steps, err := Parse(`type "Ana" into "E-mail"; click "Greet me"; wait 0.3; shot; click "Next page"`)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Web{URL: s.URL, Local: true, Width: 640, Height: 360, Steps: steps}.Film(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w, h, d, err := run.Probe(f.Clip)
	if err != nil || w != 960 || h != 540 || d < 2.5 || d > 12 {
		t.Errorf("%d×%d, %.1f s, %v", w, h, d, err)
	}
	// It is filmed finer because it has clicks, and the clicks are in the file.
	if got := media.Spots(f.Clip); len(got) != 3 || !slices.Equal(got, f.Spots) || !got[0].Click || got[0].Until <= got[0].At || got[2].At <= got[1].At || got[2].X <= 0 || got[2].X >= 100 {
		t.Errorf("clicks: %+v, in the file %+v", f.Spots, got)
	}
	if !strings.HasSuffix(f.URL, "/two") || len(f.Stills) != 1 || f.Title != "Shop" {
		t.Errorf("%+v", f)
	}
	if out := os.Getenv("MASCUT_T_FILM"); out != "" {
		data, _ := os.ReadFile(f.Clip)
		_ = os.WriteFile(out, data, 0o644)
	}

	// An address on this computer is only for the person's own project.
	if _, err := (Web{URL: s.URL}).Film(context.Background(), t.TempDir()); err == nil {
		t.Error("a private address was filmed")
	}
	steps, _ = Parse(`click "Buy a yacht"`)
	if _, err := (Web{URL: s.URL, Local: true, Width: 320, Height: 180, Steps: steps}).Film(context.Background(), t.TempDir()); err == nil || !strings.Contains(err.Error(), "yacht") {
		t.Errorf("got %v", err)
	}
}

// A list to choose from is drawn by the system, so the film draws its own.
func TestFilmingAList(t *testing.T) {
	if _, err := run.FindChrome(); err != nil {
		t.Skip(err)
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, site)
	}))
	defer s.Close()
	steps, err := Parse(`click "#size"; click "Large"; point at "Size l"`)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Web{URL: s.URL, Local: true, Width: 320, Height: 180, Steps: steps}.Film(context.Background(), t.TempDir())
	if err != nil { // "Size l" is only on the page when it was really chosen
		t.Fatal(err)
	}
	if len(f.Spots) != 3 || f.Spots[1].Y <= f.Spots[0].Y {
		t.Errorf("%+v", f.Spots)
	}
}

// The marker goes over words that run through several elements and lines, also
// with other quotes and spaces, and only over what is really on the page.
func TestMark(t *testing.T) {
	if _, err := run.FindChrome(); err != nil {
		t.Skip(err)
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<body style="margin:0;font:20px sans-serif"><div style="height:1500px"></div><p style="width:300px">Before. It’s <b>almost   always</b> someone giving the advice to only ever store UTC. After.</p><div style="height:900px"></div>`)
	}))
	defer s.Close()
	film := func(words string) (*Film, error) {
		return Web{URL: s.URL, Local: true, Width: 640, Height: 360, Still: true, Steps: []Step{{Do: "mark", Target: words}}}.Film(context.Background(), t.TempDir())
	}
	f, err := film("it's almost always someone giving the advice")
	if err != nil || len(f.Stills) != 1 {
		t.Fatal(f, err)
	}
	file, err := os.Open(f.Stills[0])
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	im, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	yellow, all := 0, im.Bounds().Dx()*im.Bounds().Dy()
	for y := range im.Bounds().Dy() {
		for x := range im.Bounds().Dx() {
			if r, g, b, _ := im.At(x, y).RGBA(); r>>8 > 240 && g>>8 > 200 && b>>8 < 60 {
				yellow++
			}
		}
	}
	if share := float64(yellow) / float64(all); share < 0.005 || share > 0.1 {
		t.Errorf("%.2f%% of the picture is marked", 100*share)
	}
	if _, err := film("never always"); err == nil {
		t.Error("marked words that are not there")
	}
}
