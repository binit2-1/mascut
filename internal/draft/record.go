package draft

import (
	"context"
	"fmt"
	"os"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/capture"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
)

// film records a public website the storyboard wants to show in use.
func (d *job) film(ctx context.Context, n *need) error {
	steps, err := capture.Parse(n.Do)
	if err != nil {
		d.logf("%s: %v", n.Key, err)
		steps = nil // a look down the page is better than nothing
	}
	if d.pages != nil {
		d.pages.Lock()
		defer d.pages.Unlock()
	}
	work, err := os.MkdirTemp("", "mascut-film-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	d.step("Filming %s", n.URL)
	f, err := capture.Web{URL: n.URL, Width: d.spec.Width, Height: d.spec.Height, Steps: steps, Soft: true,
		On: func(s string) { d.logf("%s: %s", n.Key, s) }}.Film(ctx, work)
	if err != nil {
		return err
	}
	e, err := d.lib.AddFile(f.Clip, assets.AddOptions{ID: d.id(n)})
	if err != nil {
		return err
	}
	_, _, e.Duration, _ = run.Probe(f.Clip)
	e.Spots = f.Spots
	e.Title, e.Source, e.SourceURL, e.License = f.Title, "screenshot", n.URL, "recording of a public page (unverified)"
	d.lib.Entries[e.ID] = e
	if err := d.lib.Save(); err != nil {
		return fmt.Errorf("the recording: %w", err)
	}
	n.got = e.ID
	return nil
}

// fitFilm shows the end of a recording when the shot is shorter: that is
// where the click has done something.
func (d *job) fitFilm(v *plan.Visual, n *need, length float64) {
	v.Type, v.Trim = "footage", nil
	if e, ok := d.lib.Get(n.Asset); ok && e.Duration > length+0.2 {
		v.Trim = []float64{round(e.Duration - length), round(e.Duration)}
	}
}
