package draft

import (
	"slices"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
)

func mineJob() *job {
	d := &job{pl: &plan.Plan{Assets: map[string]plan.Asset{}}, board: &board{}, mine: media.List{
		{ID: "my-login", Name: "login.png", Kind: "image", Note: media.Note{Shows: "the sign-in page"}, Use: "when I say login", Must: true},
		{ID: "my-demo", Name: "demo.mp4", Kind: "video", Duration: 9, Note: media.Note{Moments: []media.Moment{{From: 3, To: 7, Shows: "a click"}}}},
		{ID: "my-cat", Name: "cat.png", Kind: "image", Clear: true},
		{ID: "my-office", Name: "office.jpg", Kind: "image", Hidden: true},
	}}
	for _, f := range d.mine {
		d.pl.Assets[f.ID] = plan.Asset{File: "media/files/" + f.Name, Kind: f.Kind, Source: "own"}
	}
	d.o.files = true
	d.lendMine()
	return d
}

func TestFitMine(t *testing.T) {
	d := mineJob()
	fit := func(v plan.Visual, length float64) plan.Visual {
		d.fitMine(&v, d.byAsset(v.Asset), length)
		return v
	}
	for name, c := range map[string]struct {
		v    plan.Visual
		want string
		trim []float64
	}{
		"a picture called footage":      {plan.Visual{Type: "footage", Asset: "my-login", Trim: []float64{0, 2}}, "image", nil},
		"a clip without a part":         {plan.Visual{Type: "image", Asset: "my-demo"}, "footage", []float64{3, 5}},
		"a clip's own part":             {plan.Visual{Type: "clip", Asset: "my-demo", Trim: []float64{1, 9}}, "clip", []float64{1, 3}},
		"a part that runs past the end": {plan.Visual{Type: "footage", Asset: "my-demo", Trim: []float64{8.5, 20}}, "footage", []float64{7, 9}},
		"a picture without background":  {plan.Visual{Type: "image", Asset: "my-cat"}, "cutout", nil},
	} {
		if got := fit(c.v, 2); got.Type != c.want || !slices.Equal(got.Trim, c.trim) {
			t.Errorf("%s: %s %v", name, got.Type, got.Trim)
		}
	}
	bad := 140.0
	if v := fit(plan.Visual{Type: "image", Asset: "my-login", FocusX: &bad, Closer: 20}, 2); v.FocusX != nil || v.Closer != 6 {
		t.Errorf("a focus outside the picture stayed: %+v", v)
	}
}

func TestMineIsUsed(t *testing.T) {
	d := mineJob()
	d.pl.Beats = []plan.Beat{{ID: "b01", End: 3, Visual: plan.Visual{Type: "footage", Asset: "my-demo"}}}
	if m := d.wantedMine(); len(m) != 1 || !strings.Contains(m[0], "when I say login") {
		t.Errorf("%v", m)
	}
	if u := d.unusedMine(); !slices.Equal(u, []string{"login.png", "cat.png", "office.jpg"}) {
		t.Errorf("%v", u)
	}
	// A cutout made from a file counts as that file.
	d.needs = append(d.needs, &need{Key: "me", How: "cutout", Of: "@my-login", Asset: "x-me"})
	d.pl.Beats[0].Overlays = []plan.Overlay{{Type: "image", Asset: "x-me"}}
	if m := d.wantedMine(); len(m) != 0 {
		t.Errorf("%v", m)
	}
	d.pl.Beats[0].Overlays[0].Asset = "my-office"
	if !d.hides(d.pl.Beats[0]) {
		t.Error("a private file would be shown to the AI in the finished frames")
	}
}

func TestMineWithoutInternet(t *testing.T) {
	d := mineJob()
	d.needs = append(d.needs, &need{Key: "meme", How: "meme"})
	d.o.OwnOnly = true
	d.drawnOnly()
	if len(d.needs) != 4 {
		t.Errorf("%d pictures stay, want the person's 4", len(d.needs))
	}
	b := &board{Media: []*need{{Key: "x", How: "photo"}, {Key: "me", How: "cutout", Of: "@my-login"}}}
	d.strip(b)
	if len(b.Media) != 1 || b.Media[0].Key != "me" {
		t.Errorf("%+v", b.Media)
	}
	if !strings.Contains(d.o.rules(), "own files are allowed") {
		t.Error("the rules still forbid pictures")
	}
	if have, all := d.count(); have != 0 || all != 0 {
		t.Errorf("own files are counted as found: %d of %d", have, all)
	}
}
